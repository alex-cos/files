package files_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

// otherDevice returns a directory located on another device than t.TempDir(),
// or skips the test when the source tree is on the same one.
func otherDevice(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp(".", "move-test-*") //nolint:usetesting // It must be on the device of the sources.
	if err != nil {
		t.Skipf("the source tree is not writable: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })

	probe := filepath.Join(dir, "probe")
	writeFile(t, probe, "x")
	if os.Rename(probe, filepath.Join(t.TempDir(), "probe")) == nil {
		t.Skip("a single device is available")
	}

	return dir
}

func TestMoveFileAcrossDevices(t *testing.T) {
	t.Parallel()

	source := filepath.Join(otherDevice(t), "a.txt")
	writeFile(t, source, "A")
	dest := t.TempDir()

	assert.NoError(t, files.MoveFile(source, dest))

	assert.NoFileExists(t, source)
	assert.Equal(t, "A", readFile(t, filepath.Join(dest, "a.txt")))
}

func TestMoveByCopyKeepsFileAttributes(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	source := filepath.Join(base, "a.txt")
	writeFile(t, source, "A")
	date := time.Date(2020, 5, 17, 10, 20, 30, 0, time.UTC)
	assert.NoError(t, os.Chtimes(source, date, date))
	// A read-only file must be movable and stay read-only.
	assert.NoError(t, os.Chmod(source, 0o400))
	expected, err := os.Stat(source)
	assert.NoError(t, err)
	dest := filepath.Join(base, "dest")
	assert.NoError(t, os.Mkdir(dest, 0o750))
	destination := filepath.Join(dest, "b.txt")

	assert.NoError(t, files.MoveByCopy(source, destination))

	assert.NoFileExists(t, source)
	assert.Equal(t, "A", readFile(t, destination))
	info, err := os.Stat(destination)
	if assert.NoError(t, err) {
		assert.Equal(t, date.Unix(), info.ModTime().Unix())
		assert.Equal(t, expected.Mode(), info.Mode())
	}
	entries, err := os.ReadDir(dest)
	assert.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary file must remain")
}

func TestMoveByCopyKeepsSourceOnFailure(t *testing.T) {
	t.Parallel()

	destinations := map[string]string{
		"missing directory":      filepath.Join("missing", "a.txt"),
		"destination not a file": "directory",
	}
	for name, destination := range destinations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			source := filepath.Join(base, "a.txt")
			writeFile(t, source, "A")
			writeFile(t, filepath.Join(base, "directory", "kept.txt"), "K")

			assert.Error(t, files.MoveByCopy(source, filepath.Join(base, destination)))

			assert.Equal(t, "A", readFile(t, source))
			found, err := files.WalkFiles(base, nil)
			assert.NoError(t, err)
			assert.Len(t, found, 2, "no temporary file must remain")
		})
	}
}

func TestMoveByCopyMovesTheLink(t *testing.T) {
	t.Parallel()

	if !symlinksAvailable(t) {
		t.Skip("symbolic links are not available")
	}
	base := t.TempDir()
	target := filepath.Join(base, "target.txt")
	writeFile(t, target, "T")
	source := filepath.Join(base, "link")
	assert.NoError(t, os.Symlink(target, source))
	destination := filepath.Join(base, "moved")

	assert.NoError(t, files.MoveByCopy(source, destination))

	_, err := os.Lstat(source)
	assert.ErrorIs(t, err, os.ErrNotExist)
	linked, err := os.Readlink(destination)
	assert.NoError(t, err)
	assert.Equal(t, target, linked)
	assert.Equal(t, "T", readFile(t, target))
}

func TestMoveDirAcrossDevices(t *testing.T) {
	t.Parallel()

	source := filepath.Join(otherDevice(t), "src")
	writeFile(t, filepath.Join(source, "sub", "b.txt"), "B")
	dest := t.TempDir()

	assert.NoError(t, files.MoveDir(source, dest))

	assert.NoDirExists(t, source)
	assert.Equal(t, "B", readFile(t, filepath.Join(dest, "src", "sub", "b.txt")))
}

func TestMoveByCopyMovesTree(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	source := filepath.Join(base, "src")
	writeFile(t, filepath.Join(source, "sub", "deep", "b.txt"), "B")
	writeFile(t, filepath.Join(source, "readonly.txt"), "R")
	assert.NoError(t, os.Chmod(filepath.Join(source, "readonly.txt"), 0o400))
	assert.NoError(t, os.Mkdir(filepath.Join(source, "empty"), 0o750))
	date := time.Date(2020, 5, 17, 10, 20, 30, 0, time.UTC)
	for _, name := range []string{filepath.Join("sub", "deep", "b.txt"), filepath.Join("sub", "deep"), "sub", "."} {
		assert.NoError(t, os.Chtimes(filepath.Join(source, name), date, date))
	}
	dest := filepath.Join(base, "dest")
	assert.NoError(t, os.Mkdir(dest, 0o750))
	destination := filepath.Join(dest, "moved")

	assert.NoError(t, files.MoveByCopy(source, destination))

	assert.NoDirExists(t, source)
	assert.DirExists(t, filepath.Join(destination, "empty"))
	assert.Equal(t, "B", readFile(t, filepath.Join(destination, "sub", "deep", "b.txt")))
	assert.Equal(t, "R", readFile(t, filepath.Join(destination, "readonly.txt")))
	for _, name := range []string{filepath.Join("sub", "deep", "b.txt"), filepath.Join("sub", "deep"), "sub", "."} {
		info, err := os.Stat(filepath.Join(destination, name))
		if assert.NoError(t, err) {
			assert.Equal(t, date.Unix(), info.ModTime().Unix(), name)
		}
	}
	entries, err := os.ReadDir(dest)
	assert.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary directory must remain")
}

func TestMoveByCopyKeepsTreeOnFailure(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		destination string
		expected    error
	}{
		"existing destination":      {destination: "existing", expected: files.ErrFileAlreadyExist},
		"destination in the source": {destination: filepath.Join("src", "sub", "new"), expected: files.ErrDestInSource},
		"missing directory":         {destination: filepath.Join("missing", "new"), expected: os.ErrNotExist},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			source := filepath.Join(base, "src")
			writeFile(t, filepath.Join(source, "sub", "b.txt"), "B")
			assert.NoError(t, os.Mkdir(filepath.Join(base, "existing"), 0o750))

			err := files.MoveByCopy(source, filepath.Join(base, testCase.destination))

			assert.ErrorIs(t, err, testCase.expected)
			assert.Equal(t, "B", readFile(t, filepath.Join(source, "sub", "b.txt")))
			stats, err := files.GetDirStats(base)
			assert.NoError(t, err)
			assert.Equal(t, int64(1), stats.TotalFiles, "nothing must be written")
			assert.Equal(t, int64(4), stats.TotalDirs, "no directory must be left behind")
		})
	}
}

func TestMoveByCopyKeepsLinksInTree(t *testing.T) {
	t.Parallel()

	if !symlinksAvailable(t) {
		t.Skip("symbolic links are not available")
	}
	base := t.TempDir()
	outside := filepath.Join(base, "outside")
	writeFile(t, filepath.Join(outside, "kept.txt"), "K")
	source := filepath.Join(base, "src")
	writeFile(t, filepath.Join(source, "sub", "b.txt"), "B")
	// "a-link" sorts before its target.
	assert.NoError(t, os.Symlink("sub", filepath.Join(source, "a-link")))
	assert.NoError(t, os.Symlink(outside, filepath.Join(source, "external")))
	destination := filepath.Join(base, "moved")

	assert.NoError(t, files.MoveByCopy(source, destination))

	assert.NoDirExists(t, source)
	assert.Equal(t, "B", readFile(t, filepath.Join(destination, "a-link", "b.txt")))
	for name, target := range map[string]string{"a-link": "sub", "external": outside} {
		linked, err := os.Readlink(filepath.Join(destination, name))
		assert.NoError(t, err)
		assert.Equal(t, target, linked)
	}
	assert.Equal(t, "K", readFile(t, filepath.Join(outside, "kept.txt")))
}
