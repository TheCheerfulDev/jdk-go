package cmd

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/TheCheerfulDev/jdk/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomVersionCompletionListsVersionFiles(t *testing.T) {
	app, c := initCompletionTest(t)
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21"), []byte("21-tem"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21-tem"), []byte(""), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "17-tem"), []byte(""), 0644))

	results, directive := app.customVersionCompletion(&cobra.Command{}, []string{}, "")

	sort.Strings(results)
	assert.Equal(t, []string{"17-tem", "21", "21-tem"}, results)
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestCustomVersionCompletionSkipsDirectoriesAndDotFiles(t *testing.T) {
	app, c := initCompletionTest(t)
	require.NoError(t, os.MkdirAll(filepath.Join(c.Dir, "candidates"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, ".hidden"), []byte(""), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21-tem"), []byte(""), 0644))

	results, directive := app.customVersionCompletion(&cobra.Command{}, []string{}, "")

	assert.Equal(t, []string{"21-tem"}, results)
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestCustomVersionCompletionReturnsNothingWhenArgAlreadyProvided(t *testing.T) {
	app, c := initCompletionTest(t)
	require.NoError(t, os.WriteFile(filepath.Join(c.Dir, "21-tem"), []byte(""), 0644))

	results, directive := app.customVersionCompletion(&cobra.Command{}, []string{"21-tem"}, "")

	assert.Nil(t, results)
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestCustomVersionCompletionReturnsNothingWhenConfigDirMissing(t *testing.T) {
	app, c := initCompletionTest(t)
	require.NoError(t, os.RemoveAll(c.Dir))

	results, directive := app.customVersionCompletion(&cobra.Command{}, []string{}, "")

	assert.Nil(t, results)
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestCustomVersionCompletionReturnsEmptySliceWhenNoVersions(t *testing.T) {
	app, _ := initCompletionTest(t)

	results, directive := app.customVersionCompletion(&cobra.Command{}, []string{}, "")

	assert.Empty(t, results)
	assert.Equal(t, cobra.ShellCompDirectiveNoFileComp, directive)
}

func TestPrintSuccessMessageWithAlias(t *testing.T) {
	output := captureStdout(t, func() {
		printSuccessMessage("21-tem", "21")
	})

	assert.Equal(t, "Successfully installed JDK version 21-tem with alias 21\n", output)
}

func TestPrintSuccessMessageWithoutAlias(t *testing.T) {
	output := captureStdout(t, func() {
		printSuccessMessage("21-tem", "")
	})

	assert.Equal(t, "Successfully installed JDK version 21-tem\n", output)
	assert.NotContains(t, output, "alias")
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	original := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	fn()

	require.NoError(t, w.Close())
	os.Stdout = original
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

func initCompletionTest(t *testing.T) (*App, config.Config) {
	tempDir := t.TempDir()
	c := config.Config{
		Dir:             filepath.Join(tempDir, ".config", "jdk-go"),
		CandidatesDir:   filepath.Join(tempDir, ".config", "jdk-go", "candidates"),
		JenvDir:         filepath.Join(tempDir, ".jenv"),
		JenvVersionsDir: filepath.Join(tempDir, ".jenv", "versions"),
	}
	require.NoError(t, config.EnsureDirs(c))
	return NewApp(c), c
}
