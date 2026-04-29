package versions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActiveWalksUpToParentDirectory(t *testing.T) {
	m, _ := initVersionsTest(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, ".java-version"), []byte("21\n"), 0644))

	nested := filepath.Join(root, "a", "b", "c")
	require.NoError(t, os.MkdirAll(nested, 0755))
	require.NoError(t, os.Chdir(nested))

	version, path, err := m.Active()

	assert.NoError(t, err)
	assert.Equal(t, "21", version)
	assert.Equal(t, filepath.Join(root, ".java-version"), path)
}

func TestActiveFallsBackToGlobalWhenNoLocalFound(t *testing.T) {
	m, c := initVersionsTest(t)
	require.NoError(t, os.WriteFile(filepath.Join(c.JenvDir, "version"), []byte("17\n"), 0644))

	isolated := t.TempDir()
	require.NoError(t, os.Chdir(isolated))

	version, path, err := m.Active()

	assert.NoError(t, err)
	assert.Equal(t, "17", version)
	assert.Equal(t, filepath.Join(c.JenvDir, "version"), path)
}

func TestActiveReturnsErrorWhenNoLocalAndNoGlobal(t *testing.T) {
	m, _ := initVersionsTest(t)
	isolated := t.TempDir()
	require.NoError(t, os.Chdir(isolated))

	_, _, err := m.Active()

	assert.ErrorContains(t, err, "no such file or directory")
}

func TestActiveLocalShadowsGlobalAtCurrentDir(t *testing.T) {
	m, c := initVersionsTest(t)
	require.NoError(t, os.WriteFile(filepath.Join(c.JenvDir, "version"), []byte("17"), 0644))

	cwd, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(cwd, ".java-version"), []byte("21"), 0644))
	require.NoError(t, os.Chdir(cwd))

	version, path, err := m.Active()

	assert.NoError(t, err)
	assert.Equal(t, "21", version)
	assert.Equal(t, filepath.Join(cwd, ".java-version"), path)
}

func TestRemoveIsIdempotentWhenCandidateDirAbsent(t *testing.T) {
	m, c := initVersionsTest(t)
	versionToRemove := "21-tem"
	alias := "21"

	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, alias), []byte(versionToRemove), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, versionToRemove), []byte(""), 0644))

	removedAlias, hasAlias, err := m.Remove(versionToRemove)

	assert.NoError(t, err)
	assert.True(t, hasAlias)
	assert.Equal(t, alias, removedAlias)
	assert.NoFileExists(t, filepath.Join(c.Dir, versionToRemove))
	assert.NoFileExists(t, filepath.Join(c.Dir, alias))
}

func TestRemoveTolratesMissingJenvSymlinks(t *testing.T) {
	m, c := initVersionsTest(t)
	versionToRemove := "21-tem"

	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, versionToRemove), []byte(""), 0644))
	require.NoError(t, os.MkdirAll(filepath.Join(c.CandidatesDir, versionToRemove), 0755))

	_, hasAlias, err := m.Remove(versionToRemove)

	assert.NoError(t, err)
	assert.False(t, hasAlias)
	assert.NoFileExists(t, filepath.Join(c.Dir, versionToRemove))
	assert.NoDirExists(t, filepath.Join(c.CandidatesDir, versionToRemove))
}

func TestAliasForVersionSkipsDirectoriesAndDotFiles(t *testing.T) {
	m, c := initVersionsTest(t)

	require.NoError(t, os.MkdirAll(filepath.Join(c.Dir, "subdir"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, ".hidden"), []byte("21-tem"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21"), []byte("21-tem"), 0644))

	alias, ok := m.aliasForVersion("21-tem")

	assert.True(t, ok)
	assert.Equal(t, "21", alias)
}

func TestAliasForVersionReturnsFalseWhenConfigDirMissing(t *testing.T) {
	m, c := initVersionsTest(t)
	require.NoError(t, os.RemoveAll(c.Dir))

	alias, ok := m.aliasForVersion("21-tem")

	assert.False(t, ok)
	assert.Empty(t, alias)
}
