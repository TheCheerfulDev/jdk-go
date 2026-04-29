package main

import (
	"fmt"
	"os"

	"github.com/TheCheerfulDev/jdk/cmd"
	"github.com/TheCheerfulDev/jdk/config"
)

func main() {
	c, err := config.Default()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := config.EnsureDirs(c); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cmd.NewApp(c).Execute()
}
