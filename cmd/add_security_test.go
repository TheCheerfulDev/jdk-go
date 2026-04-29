package cmd

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSafeSymlinkTargetAllowsNestedRelativeTarget(t *testing.T) {
	destination := t.TempDir()
	linkPath := filepath.Join(destination, "jdk-21", "bin", "java")

	resolved, err := safeSymlinkTarget(destination, linkPath, "../lib/jvm")

	assert.NoError(t, err)
	assert.Equal(t, filepath.Join(destination, "jdk-21", "lib", "jvm"), resolved)
}

func TestSafeSymlinkTargetRejectsEmptyTarget(t *testing.T) {
	destination := t.TempDir()
	linkPath := filepath.Join(destination, "link")

	_, err := safeSymlinkTarget(destination, linkPath, "")

	assert.ErrorContains(t, err, "empty target")
}

func TestSafeSymlinkTargetRejectsAbsoluteTarget(t *testing.T) {
	destination := t.TempDir()
	linkPath := filepath.Join(destination, "link")

	_, err := safeSymlinkTarget(destination, linkPath, "/etc/passwd")

	assert.ErrorContains(t, err, "absolute path")
}

func TestSafeSymlinkTargetRejectsEscape(t *testing.T) {
	destination := t.TempDir()

	cases := map[string]string{
		"parent escape":             filepath.Join(destination, "link"),
		"deep escape via traversal": filepath.Join(destination, "a", "b", "link"),
	}
	linknames := map[string]string{
		"parent escape":             "../../outside",
		"deep escape via traversal": "../../../outside",
	}

	for name, linkPath := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := safeSymlinkTarget(destination, linkPath, linknames[name])
			assert.ErrorContains(t, err, "escapes destination")
		})
	}
}

func TestUnTarJdkExtractsSymlink(t *testing.T) {
	destination := t.TempDir()
	archivePath := filepath.Join(t.TempDir(), "jdk.tar.gz")
	writeTarGzWithSymlink(t, archivePath,
		map[string]string{"jdk-21/lib/jvm": "jvm content"},
		map[string]string{"jdk-21/bin/java": "../lib/jvm"},
	)

	require.NoError(t, unTarJdk(archivePath, destination))

	linkContent, err := os.Readlink(filepath.Join(destination, "jdk-21", "bin", "java"))
	require.NoError(t, err)
	assert.Equal(t, "../lib/jvm", linkContent)

	resolved, err := os.ReadFile(filepath.Join(destination, "jdk-21", "bin", "java"))
	require.NoError(t, err)
	assert.Equal(t, "jvm content", string(resolved))
}

func TestUnTarJdkRejectsAbsoluteSymlinkAndCleansUp(t *testing.T) {
	destination := t.TempDir()
	archivePath := filepath.Join(t.TempDir(), "jdk.tar.gz")
	writeTarGzWithSymlink(t, archivePath,
		map[string]string{"jdk-21/Contents/Home/bin/java": "java"},
		map[string]string{"jdk-21/evil": "/etc/passwd"},
	)

	err := unTarJdk(archivePath, destination)

	assert.ErrorContains(t, err, "absolute path")
	assert.NoFileExists(t, archivePath)
	assert.NoDirExists(t, filepath.Join(destination, "jdk-21"))
}

func TestUnTarJdkRejectsEscapingSymlinkAndCleansUp(t *testing.T) {
	destination := t.TempDir()
	archivePath := filepath.Join(t.TempDir(), "jdk.tar.gz")
	writeTarGzWithSymlink(t, archivePath,
		map[string]string{"jdk-21/file": "data"},
		map[string]string{"jdk-21/escape": "../../outside"},
	)

	err := unTarJdk(archivePath, destination)

	assert.ErrorContains(t, err, "escapes destination")
	assert.NoFileExists(t, archivePath)
	assert.NoDirExists(t, filepath.Join(destination, "jdk-21"))
}

func TestAddJdkToJenvRollsBackVersionLinkOnAliasFailure(t *testing.T) {
	a, c := initAddTest(t)
	require.NoError(t, os.MkdirAll(filepath.Join(c.CandidatesDir, "21-tem"), 0755))

	aliasLinkPath := filepath.Join(c.JenvVersionsDir, "21")
	require.NoError(t, os.WriteFile(aliasLinkPath, []byte("blocker"), 0644))

	err := a.addJdkToJenv("21-tem", "21")

	assert.Error(t, err)
	assert.NoFileExists(t, filepath.Join(c.JenvVersionsDir, "21-tem"))

	info, statErr := os.Lstat(aliasLinkPath)
	require.NoError(t, statErr)
	assert.Equal(t, os.FileMode(0), info.Mode()&os.ModeSymlink)
}

func writeTarGzWithSymlink(t *testing.T, archivePath string, files, symlinks map[string]string) {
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
			Name:     name,
			Mode:     0644,
			Size:     int64(len(content)),
			Typeflag: tar.TypeReg,
		}))
		_, err := tarWriter.Write([]byte(content))
		require.NoError(t, err)
	}

	for name, target := range symlinks {
		writeTarDirectories(t, tarWriter, filepath.Dir(name))
		require.NoError(t, tarWriter.WriteHeader(&tar.Header{
			Name:     name,
			Mode:     0777,
			Typeflag: tar.TypeSymlink,
			Linkname: target,
		}))
	}
}
