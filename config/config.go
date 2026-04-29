package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Config holds the on-disk paths jdk uses to manage installed JDKs.
type Config struct {
	Dir             string
	CandidatesDir   string
	JenvDir         string
	JenvVersionsDir string
}

// Default returns a Config rooted at the user's home directory.
func Default() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("could not resolve user home directory: %w", err)
	}
	return Config{
		Dir:             filepath.Join(homeDir, ".config", "jdk-go"),
		CandidatesDir:   filepath.Join(homeDir, ".config", "jdk-go", "candidates"),
		JenvDir:         filepath.Join(homeDir, ".jenv"),
		JenvVersionsDir: filepath.Join(homeDir, ".jenv", "versions"),
	}, nil
}

// EnsureDirs creates the Dir and CandidatesDir if they do not already exist.
func EnsureDirs(c Config) error {
	for _, dir := range []string{c.Dir, c.CandidatesDir} {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return fmt.Errorf("could not create %s: %w", dir, err)
		}
	}
	return nil
}
