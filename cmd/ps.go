package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) newPsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ps",
		Args:  cobra.NoArgs,
		Short: "Show the currently active JDK and its jenv origin.",
		Long:  "This is the long stuff",
		Run: func(cmd *cobra.Command, args []string) {
			if err := a.handlePs(); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		},
	}
}

func (a *App) handlePs() error {
	activeVersion, path, err := a.versions.Active()
	if err != nil {
		return errors.New("Could not read the active version")
	}

	file, err := os.ReadFile(filepath.Join(a.cfg.Dir, activeVersion))

	if err != nil {
		return fmt.Errorf("Active JDK version %v does not exist", activeVersion)
	}

	fmt.Println("Active JDK:")
	fileContent := strings.TrimSpace(string(file))

	if fileContent != "" {
		fmt.Printf("  %v (set by %v) -> %v\n", activeVersion, path, fileContent)
		return nil
	}

	fmt.Printf("  %v (set by %v)\n", activeVersion, path)
	return nil
}
