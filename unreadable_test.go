package files_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

// unreadableTree creates a tree whose "locked" directory, which sorts between
// the others, cannot be read.
func unreadableTree(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), "A")
	writeFile(t, filepath.Join(dir, "locked", "secret.txt"), "secret")
	writeFile(t, filepath.Join(dir, "sub", "b.txt"), "B")
	makeUnreadable(t, filepath.Join(dir, "locked"))

	return dir
}

// assertIncomplete checks that err reports partial results, and why.
func assertIncomplete(t *testing.T, err error) {
	t.Helper()

	assert.ErrorIs(t, err, files.ErrIncomplete)
	assert.ErrorIs(t, err, os.ErrPermission)
	if err != nil {
		assert.Contains(t, err.Error(), "locked")
	}
}

func TestWalkFilesSkipsUnreadableDir(t *testing.T) {
	t.Parallel()

	dir := unreadableTree(t)

	found, err := files.WalkFiles(dir, nil)

	assertIncomplete(t, err)
	names := []string{}
	for _, file := range found {
		names = append(names, file.Name)
	}
	assert.Equal(t, []string{"a.txt", "b.txt"}, names)
}

func TestListDirsSkipsUnreadableDir(t *testing.T) {
	t.Parallel()

	dir := unreadableTree(t)

	found, err := files.ListDirs(dir, nil)

	assertIncomplete(t, err)
	if assert.Len(t, found, 2) {
		assert.Equal(t, "sub", found[0].Name)
		assert.Equal(t, dir, found[1].Path)
		// The unreadable directory is still counted by its parent.
		assert.Equal(t, int64(2), found[1].NbDirs)
	}
}

func TestGetDirStatsSkipsUnreadableDir(t *testing.T) {
	t.Parallel()

	dir := unreadableTree(t)

	stats, err := files.GetDirStats(dir)

	assertIncomplete(t, err)
	if assert.NotNil(t, stats) {
		assert.Equal(t, int64(2), stats.TotalFiles)
		assert.Equal(t, int64(3), stats.TotalDirs)
		assert.Equal(t, int64(2), stats.TotalSize)
		assert.Equal(t, int64(1), stats.AverageSize)
	}
}

func TestUnreadableRootDirFails(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "locked")
	assert.NoError(t, os.Mkdir(dir, 0o750))
	makeUnreadable(t, dir)

	_, err := files.WalkFiles(dir, nil)
	assert.ErrorIs(t, err, os.ErrPermission)
	assert.NotErrorIs(t, err, files.ErrIncomplete)

	_, err = files.ListDirs(dir, nil)
	assert.ErrorIs(t, err, os.ErrPermission)
	assert.NotErrorIs(t, err, files.ErrIncomplete)

	stats, err := files.GetDirStats(dir)
	assert.ErrorIs(t, err, os.ErrPermission)
	assert.NotErrorIs(t, err, files.ErrIncomplete)
	assert.Nil(t, stats)
}

// A copy or an archive which would silently miss files must fail.
func TestCopiesFailOnUnreadableDir(t *testing.T) {
	t.Parallel()

	dir := unreadableTree(t)
	out := t.TempDir()

	assert.ErrorIs(t, files.CopyDir(dir, filepath.Join(out, "copy")), os.ErrPermission)
	assert.ErrorIs(t, files.ZipAll(dir, filepath.Join(out, "a.zip")), os.ErrPermission)
	assert.ErrorIs(t, files.TarAll(dir, filepath.Join(out, "a.tar")), os.ErrPermission)
	assert.ErrorIs(t, files.MoveByCopy(dir, filepath.Join(out, "moved")), os.ErrPermission)
	assert.FileExists(t, filepath.Join(dir, "a.txt"))
}
