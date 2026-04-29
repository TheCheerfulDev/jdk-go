package versions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TheCheerfulDev/jdk/config"
)

const versionFile = ".java-version"

// Manager performs JDK version operations against a given Config.
type Manager struct {
	cfg config.Config
}

func New(cfg config.Config) *Manager {
	return &Manager{cfg: cfg}
}

func (m *Manager) RemoveLocalVersion() error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("could not determine current directory: %w", err)
	}
	return os.Remove(filepath.Join(dir, versionFile))
}

func (m *Manager) ShowGlobal() (string, error) {
	fileContent, err := os.ReadFile(filepath.Join(m.cfg.JenvDir, "version"))
	if err != nil {
		return "", errors.New("No global JDK version defined")
	}
	return strings.TrimSpace(string(fileContent)), nil
}

func (m *Manager) SetGlobal(version string) error {
	if !m.versionExists(version) {
		return fmt.Errorf("JDK version %v does not exist", version)
	}
	target := filepath.Join(m.cfg.JenvDir, "version")
	if err := os.WriteFile(target, []byte(version), os.ModePerm); err != nil {
		return fmt.Errorf("could not write %s: %w", target, err)
	}
	return nil
}

func (m *Manager) SetOrShowGlobalVersion(args []string) error {
	if len(args) == 0 {
		v, err := m.ShowGlobal()
		if err != nil {
			return err
		}
		fmt.Println(v)
		return nil
	}
	return m.SetGlobal(args[0])
}

func (m *Manager) ShowLocal() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("could not determine current directory: %w", err)
	}
	fileContent, err := os.ReadFile(filepath.Join(dir, versionFile))
	if err != nil {
		return "", errors.New("No local JDK version defined in this directory")
	}
	return string(fileContent), nil
}

func (m *Manager) SetLocal(version string) error {
	if !m.versionExists(version) {
		return fmt.Errorf("JDK version %v does not exist", version)
	}
	if err := os.WriteFile(versionFile, []byte(version), os.ModePerm); err != nil {
		return fmt.Errorf("could not write %s: %w", versionFile, err)
	}
	return nil
}

func (m *Manager) SetOrShowLocalVersion(args []string) error {
	if len(args) == 0 {
		v, err := m.ShowLocal()
		if err != nil {
			return err
		}
		fmt.Println(v)
		return nil
	}
	return m.SetLocal(args[0])
}

// Active walks up from the current directory looking for a .java-version
// file. If none is found, falls back to the global jenv version file.
func (m *Manager) Active() (version, versionFilePath string, err error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", "", fmt.Errorf("could not determine current directory: %w", err)
	}

	for {
		candidate := filepath.Join(dir, versionFile)
		if _, statErr := os.Stat(candidate); statErr == nil {
			v, readErr := extractActiveVersionFromFile(candidate)
			return v, candidate, readErr
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			global := filepath.Join(m.cfg.JenvDir, "version")
			v, readErr := extractActiveVersionFromFile(global)
			return v, global, readErr
		}
		dir = parent
	}
}

// Remove deletes a JDK version, its alias (if any), and its candidate
// directory. Returns the alias name and whether one existed.
func (m *Manager) Remove(version string) (alias string, hasAlias bool, err error) {
	if !m.versionExists(version) {
		return "", false, fmt.Errorf("JDK version %v does not exist", version)
	}

	alias, hasAlias = m.aliasForVersion(version)

	paths := []string{
		filepath.Join(m.cfg.JenvVersionsDir, version),
		filepath.Join(m.cfg.Dir, version),
	}
	if hasAlias {
		paths = append(paths,
			filepath.Join(m.cfg.JenvVersionsDir, alias),
			filepath.Join(m.cfg.Dir, alias),
		)
	}

	var errs []error
	for _, p := range paths {
		if rmErr := os.Remove(p); rmErr != nil && !os.IsNotExist(rmErr) {
			errs = append(errs, rmErr)
		}
	}
	candidate := filepath.Join(m.cfg.CandidatesDir, version)
	if rmErr := os.RemoveAll(candidate); rmErr != nil {
		errs = append(errs, rmErr)
	}

	if len(errs) > 0 {
		return alias, hasAlias, fmt.Errorf("could not fully remove version %v: %w", version, errors.Join(errs...))
	}
	return alias, hasAlias, nil
}

func (m *Manager) versionExists(version string) bool {
	_, err := os.Stat(filepath.Join(m.cfg.Dir, version))
	return err == nil
}

func (m *Manager) aliasForVersion(version string) (alias string, ok bool) {
	files, err := os.ReadDir(m.cfg.Dir)
	if err != nil {
		return "", false
	}

	for _, file := range files {
		if !IsVersionFile(file) {
			continue
		}

		fileContent, readErr := os.ReadFile(filepath.Join(m.cfg.Dir, file.Name()))
		if readErr != nil {
			continue
		}
		if string(fileContent) == version {
			return file.Name(), true
		}
	}

	return "", false
}

func IsVersionFile(file os.DirEntry) bool {
	return !file.IsDir() && !strings.HasPrefix(file.Name(), ".")
}

func extractActiveVersionFromFile(filePath string) (string, error) {
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(fileContent)), nil
}
