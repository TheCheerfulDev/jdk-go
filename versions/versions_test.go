package versions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TheCheerfulDev/jdk/config"
	"github.com/stretchr/testify/assert"
)

func TestRemoveLocalVersion(t *testing.T) {
	m, _ := initVersionsTest(t)
	tempDir := t.TempDir()
	_ = os.Chdir(tempDir)

	err := m.RemoveLocalVersion()
	assert.Error(t, err)

	_, _ = os.Create(".java-version")
	err = m.RemoveLocalVersion()
	assert.NoError(t, err)

	assert.NoFileExists(t, ".java-version")
}

func TestSetOrShowLocalVersion(t *testing.T) {
	m, c := initVersionsTest(t)
	tempDir := t.TempDir()
	_ = os.Chdir(tempDir)

	err := m.SetOrShowLocalVersion([]string{})
	assert.ErrorContains(t, err, "No local JDK version defined in this directory")

	_, _ = os.Create(filepath.Join(c.Dir, "21"))
	err = m.SetOrShowLocalVersion([]string{"21"})
	assert.NoError(t, err)

	err = m.SetOrShowLocalVersion([]string{})
	assert.NoError(t, err)

	err = m.SetOrShowLocalVersion([]string{"22"})
	assert.ErrorContains(t, err, "JDK version 22 does not exist")
}

func TestSetOrShowGlobalVersion(t *testing.T) {
	m, c := initVersionsTest(t)

	err := m.SetOrShowGlobalVersion([]string{})
	assert.ErrorContains(t, err, "No global JDK version defined")

	_, _ = os.Create(filepath.Join(c.Dir, "21"))
	err = m.SetOrShowGlobalVersion([]string{"21"})
	assert.NoError(t, err)

	err = m.SetOrShowGlobalVersion([]string{})
	assert.NoError(t, err)

	err = m.SetOrShowGlobalVersion([]string{"22"})
	assert.ErrorContains(t, err, "JDK version 22 does not exist")
}

func TestActive(t *testing.T) {
	m, c := initVersionsTest(t)
	tempDir := t.TempDir()
	_ = os.Chdir(tempDir)

	_, _, err := m.Active()
	assert.ErrorContains(t, err, ".jenv/version: no such file or directory")

	expectedVersion := "21"
	_ = os.WriteFile(filepath.Join(c.JenvDir, "version"), []byte(expectedVersion), os.ModePerm)
	version, _, err := m.Active()
	assert.NoError(t, err)
	assert.Equal(t, expectedVersion, version)

	expectedVersion = "22"
	_ = os.WriteFile(".java-version", []byte(expectedVersion), os.ModePerm)
	version, _, err = m.Active()
	assert.NoError(t, err)
	assert.Equal(t, expectedVersion, version)
}

func TestIsVersionFile(t *testing.T) {
	tempDir := t.TempDir()
	_ = os.Chdir(tempDir)
	_, _ = os.Create(".not-a-version-file")
	os.Mkdir("this-is-a-directory", os.ModePerm)
	dir, _ := os.ReadDir(tempDir)
	for _, entry := range dir {
		assert.False(t, IsVersionFile(entry))
	}

	_ = os.Remove(".not-a-version-file")
	_ = os.Remove("this-is-a-directory")

	_, _ = os.Create("is-a-version-file")
	dir, _ = os.ReadDir(tempDir)
	for _, entry := range dir {
		assert.True(t, IsVersionFile(entry))
	}
}

func TestAliasForVersion(t *testing.T) {
	m, c := initVersionsTest(t)
	tempDir := t.TempDir()
	_ = os.Chdir(tempDir)

	_, exists := m.aliasForVersion("21")
	assert.False(t, exists)

	_ = os.WriteFile(filepath.Join(c.Dir, "21"), []byte("21-tem"), os.ModePerm)
	alias, exists := m.aliasForVersion("21-tem")
	assert.True(t, exists)
	assert.Equal(t, "21", alias)
}

func TestRemove(t *testing.T) {
	m, c := initVersionsTest(t)
	tempDir := t.TempDir()
	_ = os.Chdir(tempDir)

	versionToRemove := "21-tem"
	alias := "21"

	_, _, err := m.Remove(versionToRemove)
	assert.ErrorContains(t, err, "JDK version 21-tem does not exist")

	_ = os.WriteFile(filepath.Join(c.Dir, alias), []byte(versionToRemove), os.ModePerm)
	_ = os.WriteFile(filepath.Join(c.Dir, versionToRemove), []byte(""), os.ModePerm)
	removedAlias, hasAlias, err := m.Remove(versionToRemove)
	assert.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(c.Dir, versionToRemove))
	assert.NoFileExists(t, filepath.Join(c.Dir, alias))
	assert.Equal(t, alias, removedAlias)
	assert.True(t, hasAlias)
}

func initVersionsTest(t *testing.T) (*Manager, config.Config) {
	tempDir := t.TempDir()

	c := config.Config{
		Dir:             filepath.Join(tempDir, ".config", "jdk-go"),
		CandidatesDir:   filepath.Join(tempDir, ".config", "jdk-go", "candidates"),
		JenvDir:         filepath.Join(tempDir, ".jenv"),
		JenvVersionsDir: filepath.Join(tempDir, ".jenv", "versions"),
	}
	config.EnsureDirs(c)
	_ = os.MkdirAll(c.JenvVersionsDir, os.ModePerm)
	return New(c), c
}
