//go:build unix

package files_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

func TestMoveByCopyRemovesPartialCopy(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("the superuser can read every file")
	}
	base := t.TempDir()
	source := filepath.Join(base, "src")
	writeFile(t, filepath.Join(source, "a.txt"), "A")
	writeFile(t, filepath.Join(source, "z.txt"), "Z")
	assert.NoError(t, os.Chmod(filepath.Join(source, "z.txt"), 0))

	err := files.MoveByCopy(source, filepath.Join(base, "moved"))

	assert.ErrorIs(t, err, os.ErrPermission)
	assert.FileExists(t, filepath.Join(source, "a.txt"))
	assert.FileExists(t, filepath.Join(source, "z.txt"))
	entries, err := os.ReadDir(base)
	assert.NoError(t, err)
	assert.Len(t, entries, 1, "no partial copy must remain")
}

func TestMoveByCopyKeepsCopyWhenSourceCannotBeRemoved(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("the superuser can remove every file")
	}
	base := t.TempDir()
	source := filepath.Join(base, "src")
	destination := filepath.Join(base, "moved")
	writeFile(t, filepath.Join(source, "locked", "a.txt"), "A")
	assert.NoError(t, os.Chmod(filepath.Join(source, "locked"), 0o500))
	// Both directories must be writable again to be cleaned up.
	t.Cleanup(func() {
		os.Chmod(filepath.Join(source, "locked"), 0o700)
		os.Chmod(filepath.Join(destination, "locked"), 0o700)
	})

	err := files.MoveByCopy(source, destination)

	assert.ErrorIs(t, err, os.ErrPermission)
	assert.Equal(t, "A", readFile(t, filepath.Join(destination, "locked", "a.txt")))
}
