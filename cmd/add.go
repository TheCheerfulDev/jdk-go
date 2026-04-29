package cmd

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

const downloadTimeout = 30 * time.Minute

func (a *App) newAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "add [url of JDK tarball]",
		Aliases: []string{"install"},
		Short:   "Add a JDK from the provided URL",
		Args:    cobra.ExactArgs(1),
		Long: `This command adds a new JDK. For this to work you must provide an URL
pointing to a tarball (.tar.gz) of the JDK you want to add.

example:
	jdk add https://www.myjdk.com/21/jdk-21.tar.gz`,
		RunE: func(cmd *cobra.Command, args []string) error {
			url := args[0]

			if !strings.HasSuffix(url, ".tar.gz") {
				return errors.New("the provided URL does not seem to be valid")
			}

			var version string
			var alias string

			fmt.Print("Please provide the version of the JDK to add: ")
			fmt.Scanln(&version)
			version = strings.TrimSpace(version)

			if version == "" {
				return errors.New("JDK version can't be empty")
			}

			fmt.Printf("Please provide alias for JDK version %v (leave empty for none): ", version)
			fmt.Scanln(&alias)
			alias = strings.TrimSpace(alias)

			if a.doesFileAlreadyExist(version) {
				return fmt.Errorf("JDK version %v already exists", version)
			}

			if a.doesFileAlreadyExist(alias) {
				return fmt.Errorf("JDK alias %v already exists", alias)
			}

			if err := a.downloadJdkFromUrl(url, version); err != nil {
				return err
			}
			if err := a.addJdk(version, alias); err != nil {
				return err
			}
			printSuccessMessage(version, alias)
			return nil
		},
	}

	cmd.SetUsageTemplate(`
Usage: 
  jdk-go add [url of JDK tarball]

Aliases:
  add, install

Resources for downloading JDKs:
  Amazon Corretto: https://aws.amazon.com/corretto/
  Azul Zulu:       https://www.azul.com/downloads/
  OpenJDK:         https://jdk.java.net/
  Oracle JDK:      https://www.oracle.com/java/technologies/downloads/
  Temurin:         https://adoptium.net/temurin/releases/
`)
	return cmd
}

func (a *App) doesFileAlreadyExist(fileName string) bool {
	if fileName == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(a.cfg.Dir, fileName))
	return !os.IsNotExist(err)
}

func printSuccessMessage(version, alias string) {
	if alias == "" {
		fmt.Printf("Successfully installed JDK version %v\n", version)
		return
	}
	fmt.Printf("Successfully installed JDK version %v with alias %v\n", version, alias)
}

func (a *App) addJdk(version, alias string) error {
	fileName := filepath.Join(a.cfg.CandidatesDir, version+".tar.gz")
	destination := filepath.Join(a.cfg.CandidatesDir, version)

	if err := unTarJdk(fileName, destination); err != nil {
		return err
	}
	if err := a.addVersion(version); err != nil {
		return err
	}
	if err := a.addAlias(version, alias); err != nil {
		return err
	}
	a.createSimLinks(version)
	return a.addJdkToJenv(version, alias)
}

func (a *App) addJdkToJenv(version, alias string) error {
	target := filepath.Join(a.cfg.CandidatesDir, version)
	versionLink := filepath.Join(a.cfg.JenvVersionsDir, version)
	if err := os.Symlink(target, versionLink); err != nil {
		return fmt.Errorf("could not create jenv symlink for %s: %w", version, err)
	}
	if alias != "" {
		aliasLink := filepath.Join(a.cfg.JenvVersionsDir, alias)
		if err := os.Symlink(target, aliasLink); err != nil {
			_ = os.Remove(versionLink)
			return fmt.Errorf("could not create jenv alias symlink for %s: %w", alias, err)
		}
	}
	return nil
}

func (a *App) createSimLinks(version string) {
	directories := []string{"conf", "include", "jmods", "legal", "lib", "bin", "man"}

	for _, directory := range directories {
		root := filepath.Join(a.cfg.CandidatesDir, version)
		var target string

		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.Name() == directory {
				target = path
			}
			return nil
		})

		if target != "" {
			_ = os.Symlink(target, filepath.Join(a.cfg.CandidatesDir, version, directory))
		}
	}
}

func (a *App) addVersion(version string) error {
	f, err := os.Create(filepath.Join(a.cfg.Dir, version))
	if err != nil {
		return fmt.Errorf("could not create version file %s: %w", version, err)
	}
	return f.Close()
}

func (a *App) addAlias(version, alias string) error {
	if alias == "" {
		return nil
	}
	if err := os.WriteFile(filepath.Join(a.cfg.Dir, alias), []byte(version), 0644); err != nil {
		return fmt.Errorf("could not write alias file %s: %w", alias, err)
	}
	return nil
}

func unTarJdk(fileName, destination string) error {
	cleanup := func() {
		_ = os.Remove(fileName)
		_ = os.RemoveAll(destination)
	}

	open, err := os.Open(fileName)
	if err != nil {
		_ = os.Remove(fileName)
		return fmt.Errorf("could not open tarball: %w", err)
	}
	defer open.Close()

	gzipReader, err := gzip.NewReader(open)
	if err != nil {
		_ = os.Remove(fileName)
		return fmt.Errorf("could not read JDK tarball: %w", err)
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			_ = os.Remove(fileName)
			return nil
		}
		if err != nil {
			cleanup()
			return fmt.Errorf("could not read tar entry: %w", err)
		}
		if header == nil {
			continue
		}

		target, err := safeTarTarget(destination, header.Name)
		if err != nil {
			cleanup()
			return err
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if _, err := os.Stat(target); err != nil {
				if err := os.MkdirAll(target, 0755); err != nil {
					cleanup()
					return fmt.Errorf("could not create directory %s: %w", target, err)
				}
			}

		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				cleanup()
				return fmt.Errorf("could not create parent directory for %s: %w", target, err)
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_RDWR|os.O_TRUNC, os.FileMode(header.Mode))
			if err != nil {
				cleanup()
				return fmt.Errorf("could not open %s: %w", target, err)
			}
			if _, err := io.Copy(f, tarReader); err != nil {
				f.Close()
				cleanup()
				return fmt.Errorf("could not write %s: %w", target, err)
			}
			f.Close()

		case tar.TypeSymlink:
			if _, err := safeSymlinkTarget(destination, target, header.Linkname); err != nil {
				cleanup()
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				cleanup()
				return fmt.Errorf("could not create parent directory for %s: %w", target, err)
			}
			if err := os.Symlink(header.Linkname, target); err != nil {
				cleanup()
				return fmt.Errorf("could not create symlink %s: %w", target, err)
			}
		}
	}
}

func safeTarTarget(destination, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("tar entry has an empty path")
	}

	cleanName := filepath.Clean(name)
	if filepath.IsAbs(cleanName) || cleanName == ".." || strings.HasPrefix(cleanName, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("tar entry path escapes destination: %s", name)
	}

	target := filepath.Join(destination, cleanName)
	absDestination, err := filepath.Abs(destination)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}

	relativeTarget, err := filepath.Rel(absDestination, absTarget)
	if err != nil {
		return "", err
	}
	if relativeTarget == ".." || strings.HasPrefix(relativeTarget, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("tar entry path escapes destination: %s", name)
	}
	return target, nil
}

func safeSymlinkTarget(destination, linkPath, linkname string) (string, error) {
	if linkname == "" {
		return "", fmt.Errorf("symlink %s has empty target", linkPath)
	}
	if filepath.IsAbs(linkname) {
		return "", fmt.Errorf("symlink %s points to absolute path %s", linkPath, linkname)
	}

	resolved := filepath.Join(filepath.Dir(linkPath), linkname)
	absDestination, err := filepath.Abs(destination)
	if err != nil {
		return "", err
	}
	absResolved, err := filepath.Abs(resolved)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDestination, absResolved)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("symlink %s escapes destination via %s", linkPath, linkname)
	}
	return resolved, nil
}

func (a *App) downloadJdkFromUrl(url, version string) error {
	fileName := filepath.Join(a.cfg.CandidatesDir, version+".tar.gz")

	client := &http.Client{Timeout: downloadTimeout}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download failed: HTTP %s", resp.Status)
	}

	bar := progressbar.DefaultBytes(
		resp.ContentLength,
		"Downloading JDK",
	)
	f, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("could not create %s: %w", fileName, err)
	}
	defer f.Close()

	if _, err := io.Copy(io.MultiWriter(f, bar), resp.Body); err != nil {
		_ = os.Remove(fileName)
		return fmt.Errorf("download failed: %w", err)
	}
	return nil
}
