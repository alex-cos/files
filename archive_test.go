package files_test

import (
	"path/filepath"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

// Both ZIP and TAR require "/" as the separator of entry names, on every system.
func TestArchiveEntryNamesUseSlashes(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	source := filepath.Join(base, "src")
	writeFile(t, filepath.Join(source, "a.txt"), "A")
	writeFile(t, filepath.Join(source, "sub", "b.txt"), "B")
	writeFile(t, filepath.Join(source, "sub", "deep", "c.txt"), "C")

	zipFile := filepath.Join(base, "archive.zip")
	assert.NoError(t, files.ZipAll(source, zipFile))
	names, err := files.ZipList(zipFile)
	assert.NoError(t, err)
	assert.Equal(t, []string{"a.txt", "sub/", "sub/b.txt", "sub/deep/", "sub/deep/c.txt"}, names)

	tarFile := filepath.Join(base, "archive.tar")
	assert.NoError(t, files.TarAll(source, tarFile))
	names, err = files.TarList(tarFile)
	assert.NoError(t, err)
	assert.Equal(t, []string{"a.txt", "sub/b.txt", "sub/deep/c.txt"}, names)
}
