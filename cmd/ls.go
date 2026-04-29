package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/TheCheerfulDev/jdk/versions"
	"github.com/spf13/cobra"
)

func (a *App) newLsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List all installed JDK versions",
		Long: `As the naming convention implies, this command lists all installed JDK versions.

If a version is an alias, it will be displayed after ->.
The currently active version will be preceded by an asterisk (*).`,
		Run: func(cmd *cobra.Command, args []string) {
			if err := a.handleLs(); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		},
	}
}

func (a *App) handleLs() error {
	activeVersion, _, err := a.versions.Active()
	if err != nil {
		return errors.New("Could not read the active version")
	}

	files, _ := os.ReadDir(a.cfg.Dir)

	fmt.Println("Installed JDKs:")

	for _, file := range files {
		if versions.IsVersionFile(file) {
			a.printVersionInformation(file, activeVersion)
		}
	}
	return nil
}

func (a *App) printVersionInformation(file os.DirEntry, activeVersion string) {
	fileInfo, _ := file.Info()
	readFile, _ := os.ReadFile(filepath.Join(a.cfg.Dir, file.Name()))
	prefixText := getPrefixText(file.Name(), activeVersion)

	if fileInfo.Size() > 0 {
		fmt.Printf("%s %-15s -> %s\n", prefixText, file.Name(), strings.ReplaceAll(string(readFile), "\n", ""))
		return
	}

	fmt.Println(prefixText, file.Name())
}

func getPrefixText(version, activeVersion string) string {
	if version == activeVersion {
		return "*"
	}
	return " "
}
