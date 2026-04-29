package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) newGlobalCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "global [JDK version]",
		ValidArgsFunction: a.customVersionCompletion,
		Args:              cobra.MaximumNArgs(1),
		Short:             "Set or show the global JDK",
		Long: `This function sets the global JDK to the
provided version. You can also use an alias.

Example usage:
	jdk global 21`,
		Run: func(cmd *cobra.Command, args []string) {
			if err := a.versions.SetOrShowGlobalVersion(args); err != nil {
				fmt.Println(err)
			}
		},
	}
}
