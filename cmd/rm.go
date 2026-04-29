package cmd

import (
	"fmt"
	"os"

	"github.com/TheCheerfulDev/jdk/versions"
	"github.com/spf13/cobra"
)

func (a *App) newRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm",
		Args:  cobra.ExactArgs(1),
		Short: "Remove a JDK version",
		Long: `This function removes the provided JDK, along with any alias it might have.

Example usage:
	jdk rm 21-tem`,
		ValidArgsFunction: a.customVersionCompletion,
		RunE: func(cmd *cobra.Command, args []string) error {
			versionToRemove := args[0]

			aliasToRemove, hasAlias, err := a.versions.Remove(versionToRemove)
			if err != nil {
				return err
			}

			printRemovalSuccessMessage(versionToRemove, aliasToRemove, hasAlias)
			return nil
		},
	}
}

func printRemovalSuccessMessage(versionToRemove string, aliasToRemove string, hasAlias bool) {
	if hasAlias {
		fmt.Printf("Successfully removed JDK version %v and alias %v\n", versionToRemove, aliasToRemove)
		return
	}
	fmt.Printf("Successfully removed JDK version %v\n", versionToRemove)
}

func (a *App) customVersionCompletion(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	dir, err := os.ReadDir(a.cfg.Dir)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	versionList := make([]string, 0, len(dir))
	for _, file := range dir {
		if versions.IsVersionFile(file) {
			versionList = append(versionList, file.Name())
		}
	}

	return versionList, cobra.ShellCompDirectiveNoFileComp
}
