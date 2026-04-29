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

func TestUnTarJdkRejectsCorruptGzipAndRemovesArchive(t *testing.T) {
	destination := t.TempDir()
	archivePath := filepath.Join(t.TempDir(), "jdk.tar.gz")
	require.NoError(t, os.WriteFile(archivePath, []byte("this is not a gzip stream"), 0644))

	err := unTarJdk(archivePath, destination)

	assert.ErrorContains(t, err, "could not read JDK tarball")
	assert.NoFileExists(t, archivePath)
}

func TestUnTarJdkRejectsTruncatedTarAndCleansUp(t *testing.T) {
	destination := t.TempDir()
	archivePath := filepath.Join(t.TempDir(), "jdk.tar.gz")
	writeTruncatedTarGz(t, archivePath)

	err := unTarJdk(archivePath, destination)

	assert.ErrorContains(t, err, "could not write")
	assert.NoFileExists(t, archivePath)
	_, statErr := os.Stat(destination)
	assert.Error(t, statErr)
}

func TestUnTarJdkOpenFailsWhenArchiveMissing(t *testing.T) {
	destination := t.TempDir()
	archivePath := filepath.Join(t.TempDir(), "missing.tar.gz")

	err := unTarJdk(archivePath, destination)

	assert.ErrorContains(t, err, "could not open tarball")
}

func writeTruncatedTarGz(t *testing.T, archivePath string) {
	t.Helper()

	archiveFile, err := os.Create(archivePath)
	require.NoError(t, err)
	gzipWriter := gzip.NewWriter(archiveFile)
	tarWriter := tar.NewWriter(gzipWriter)

	require.NoError(t, tarWriter.WriteHeader(&tar.Header{
		Name:     "jdk-21/bin/java",
		Mode:     0644,
		Size:     1024,
		Typeflag: tar.TypeReg,
	}))
	_, err = tarWriter.Write([]byte("only-a-few-bytes"))
	require.NoError(t, err)

	require.NoError(t, gzipWriter.Close())
	require.NoError(t, archiveFile.Close())
}
