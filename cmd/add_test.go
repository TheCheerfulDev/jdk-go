package cmd

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/TheCheerfulDev/jdk/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDoesFileAlreadyExist(t *testing.T) {
	a, c := initAddTest(t)

	assert.False(t, a.doesFileAlreadyExist(""))
	assert.False(t, a.doesFileAlreadyExist("21"))

	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21"), []byte(""), 0644))

	assert.True(t, a.doesFileAlreadyExist("21"))
}

func TestAddVersionAndAlias(t *testing.T) {
	a, c := initAddTest(t)

	require.NoError(t, a.addVersion("21-tem"))
	require.NoError(t, a.addAlias("21-tem", "21"))
	require.NoError(t, a.addAlias("21-tem", ""))

	assert.FileExists(t, filepath.Join(c.Dir, "21-tem"))
	aliasContent, err := os.ReadFile(filepath.Join(c.Dir, "21"))
	require.NoError(t, err)
	assert.Equal(t, "21-tem", string(aliasContent))
}

func TestAddJdkToJenvCreatesVersionAndAliasSymlinks(t *testing.T) {
	a, c := initAddTest(t)
	require.NoError(t, os.MkdirAll(filepath.Join(c.CandidatesDir, "21-tem"), 0755))

	require.NoError(t, a.addJdkToJenv("21-tem", "21"))

	versionTarget, err := os.Readlink(filepath.Join(c.JenvVersionsDir, "21-tem"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(c.CandidatesDir, "21-tem"), versionTarget)

	aliasTarget, err := os.Readlink(filepath.Join(c.JenvVersionsDir, "21"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(c.CandidatesDir, "21-tem"), aliasTarget)
}

func TestAddJdkExtractsArchiveAndRegistersVersion(t *testing.T) {
	a, c := initAddTest(t)
	archivePath := filepath.Join(c.CandidatesDir, "21-tem.tar.gz")
	writeTarGz(t, archivePath, map[string]string{
		"jdk-21/Contents/Home/bin/java": "java executable",
	})

	require.NoError(t, a.addJdk("21-tem", "21"))

	assert.NoFileExists(t, archivePath)
	assert.FileExists(t, filepath.Join(c.Dir, "21-tem"))

	aliasContent, err := os.ReadFile(filepath.Join(c.Dir, "21"))
	require.NoError(t, err)
	assert.Equal(t, "21-tem", string(aliasContent))

	javaContent, err := os.ReadFile(filepath.Join(c.CandidatesDir, "21-tem", "jdk-21", "Contents", "Home", "bin", "java"))
	require.NoError(t, err)
	assert.Equal(t, "java executable", string(javaContent))

	binTarget, err := os.Readlink(filepath.Join(c.CandidatesDir, "21-tem", "bin"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(c.CandidatesDir, "21-tem", "jdk-21", "Contents", "Home", "bin"), binTarget)

	jenvTarget, err := os.Readlink(filepath.Join(c.JenvVersionsDir, "21-tem"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(c.CandidatesDir, "21-tem"), jenvTarget)

	jenvAliasTarget, err := os.Readlink(filepath.Join(c.JenvVersionsDir, "21"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(c.CandidatesDir, "21-tem"), jenvAliasTarget)
}

func TestCreateSimLinksPromotesNestedJdkDirectories(t *testing.T) {
	a, c := initAddTest(t)
	jdkHome := filepath.Join(c.CandidatesDir, "21-tem", "jdk-21", "Contents", "Home")
	require.NoError(t, os.MkdirAll(filepath.Join(jdkHome, "bin"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(jdkHome, "lib"), 0755))

	a.createSimLinks("21-tem")

	binTarget, err := os.Readlink(filepath.Join(c.CandidatesDir, "21-tem", "bin"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(jdkHome, "bin"), binTarget)

	libTarget, err := os.Readlink(filepath.Join(c.CandidatesDir, "21-tem", "lib"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(jdkHome, "lib"), libTarget)
}

func TestUnTarJdkExtractsFilesAndRemovesArchive(t *testing.T) {
	destination := t.TempDir()
	archivePath := filepath.Join(t.TempDir(), "jdk.tar.gz")
	writeTarGz(t, archivePath, map[string]string{
		"jdk-21/Contents/Home/bin/java": "java executable",
	})

	require.NoError(t, unTarJdk(archivePath, destination))

	assert.NoFileExists(t, archivePath)
	content, err := os.ReadFile(filepath.Join(destination, "jdk-21", "Contents", "Home", "bin", "java"))
	require.NoError(t, err)
	assert.Equal(t, "java executable", string(content))
}

func TestSafeTarTargetAllowsNestedPath(t *testing.T) {
	destination := t.TempDir()

	target, err := safeTarTarget(destination, "jdk-21/Contents/Home/bin/java")

	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(destination, "jdk-21", "Contents", "Home", "bin", "java"), target)
}

func TestSafeTarTargetRejectsPathsOutsideDestination(t *testing.T) {
	destination := t.TempDir()

	unsafePaths := []string{
		"../java",
		"jdk/../../java",
		filepath.Join(destination, "java"),
		"/tmp/java",
	}

	for _, unsafePath := range unsafePaths {
		t.Run(unsafePath, func(t *testing.T) {
			target, err := safeTarTarget(destination, unsafePath)

			assert.Error(t, err)
			assert.Empty(t, target)
		})
	}
}

func TestCustomVersionCompletion(t *testing.T) {
	a, c := initAddTest(t)
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21-tem"), []byte(""), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21"), []byte("21-tem"), 0644))
	require.NoError(t, os.Mkdir(filepath.Join(c.Dir, "not-a-version"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, ".hidden"), []byte(""), 0644))

	completions, directive := a.customVersionCompletion(nil, []string{}, "")

	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
	assert.Contains(t, completions, "21-tem")
	assert.Contains(t, completions, "21")
	assert.NotContains(t, completions, "not-a-version")
	assert.NotContains(t, completions, ".hidden")

	completions, directive = a.customVersionCompletion(nil, []string{"already-provided"}, "")

	assert.Nil(t, completions)
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func initAddTest(t *testing.T) (*App, config.Config) {
	t.Helper()
	tempDir := t.TempDir()

	c := config.Config{
		Dir:             filepath.Join(tempDir, ".config", "jdk-go"),
		CandidatesDir:   filepath.Join(tempDir, ".config", "jdk-go", "candidates"),
		JenvDir:         filepath.Join(tempDir, ".jenv"),
		JenvVersionsDir: filepath.Join(tempDir, ".jenv", "versions"),
	}
	config.EnsureDirs(c)
	require.NoError(t, os.MkdirAll(c.JenvVersionsDir, 0755))
	return NewApp(c), c
}

func writeTarGz(t *testing.T, archivePath string, files map[string]string) {
	t.Helper()

	archiveFile, err := os.Create(archivePath)
	require.NoError(t, err)
	defer archiveFile.Close()

	gzipWriter := gzip.NewWriter(archiveFile)
	defer gzipWriter.Close()

	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	for name, content := range files {
		writeTarDirectories(t, tarWriter, filepath.Dir(name))
		require.NoError(t, tarWriter.WriteHeader(&tar.Header{
			Name: name,
			Mode: 0644,
			Size: int64(len(content)),
		}))
		_, err := io.WriteString(tarWriter, content)
		require.NoError(t, err)
	}
}

func writeTarDirectories(t *testing.T, tarWriter *tar.Writer, dir string) {
	t.Helper()
	if dir == "." {
		return
	}

	parent := filepath.Dir(dir)
	if parent != "." {
		writeTarDirectories(t, tarWriter, parent)
	}

	require.NoError(t, tarWriter.WriteHeader(&tar.Header{
		Name:     dir,
		Mode:     0755,
		Typeflag: tar.TypeDir,
	}))
}
