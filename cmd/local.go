package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) newLocalCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "local [JDK version]",
		ValidArgsFunction: a.customVersionCompletion,
		Args:              cobra.MaximumNArgs(1),
		Short:             "Set or show the local application-specific JDK",
		Long: `This function sets the local application-specific JDK to the
provided version. You can also use an alias.

Example usage:
	jdk local 21`,
		Run: func(cmd *cobra.Command, args []string) {
			if err := a.versions.SetOrShowLocalVersion(args); err != nil {
				fmt.Println(err)
			}
		},
	}
}
