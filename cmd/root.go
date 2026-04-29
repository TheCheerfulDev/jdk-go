package cmd

import (
	"fmt"
	"os"

	"github.com/TheCheerfulDev/jdk/config"
	"github.com/TheCheerfulDev/jdk/versions"
	"github.com/spf13/cobra"
)

type App struct {
	cfg      config.Config
	versions *versions.Manager
	root     *cobra.Command
}

func NewApp(cfg config.Config) *App {
	a := &App{
		cfg:      cfg,
		versions: versions.New(cfg),
	}

	a.root = &cobra.Command{
		Use:     "jdk",
		Short:   "",
		Version: "0.1.4",
		Long: `This is a go implementation of the JDK wrapper.
This CLI app is used to manage your Java JDK installations.`,
	}
	a.root.SetVersionTemplate(fmt.Sprintf("jdk version %s - © Mark Hendriks <thecheerfuldev>\n", a.root.Version))

	a.root.AddCommand(a.newAddCmd())
	a.root.AddCommand(a.newClearCmd())
	a.root.AddCommand(a.newGlobalCmd())
	a.root.AddCommand(a.newLocalCmd())
	a.root.AddCommand(a.newLsCmd())
	a.root.AddCommand(a.newPsCmd())
	a.root.AddCommand(a.newRmCmd())

	return a
}

func (a *App) Execute() {
	if err := a.root.Execute(); err != nil {
		os.Exit(1)
	}
}
