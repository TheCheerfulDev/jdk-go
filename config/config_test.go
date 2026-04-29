package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefault(t *testing.T) {
	homeDir, _ := os.UserHomeDir()
	cfg, err := Default()
	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(homeDir, ".config", "jdk-go"), cfg.Dir)
	assert.Equal(t, filepath.Join(homeDir, ".config", "jdk-go", "candidates"), cfg.CandidatesDir)
	assert.Equal(t, filepath.Join(homeDir, ".jenv"), cfg.JenvDir)
	assert.Equal(t, filepath.Join(homeDir, ".jenv", "versions"), cfg.JenvVersionsDir)
}

func TestEnsureDirs(t *testing.T) {
	tempDir := t.TempDir()
	c := Config{
		Dir:             filepath.Join(tempDir, ".config", "jdk-go"),
		CandidatesDir:   filepath.Join(tempDir, ".config", "jdk-go", "candidates"),
		JenvDir:         filepath.Join(tempDir, ".jenv"),
		JenvVersionsDir: filepath.Join(tempDir, ".jenv", "versions"),
	}
	assert.NoError(t, EnsureDirs(c))

	_, err := os.Stat(c.Dir)
	assert.NoError(t, err)
	_, err = os.Stat(c.CandidatesDir)
	assert.NoError(t, err)
}
