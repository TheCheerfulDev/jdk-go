package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) newClearCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "clear",
		Short: "Clears the application-specific JDK, if one is set in the current directory",
		Long:  ``,
		Run: func(cmd *cobra.Command, args []string) {
			if err := a.versions.RemoveLocalVersion(); err != nil {
				fmt.Println("No application-specific JDK configuration found")
			}
		},
	}
}
