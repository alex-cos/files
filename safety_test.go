package files_test

import (
	"archive/tar"
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

// Entry names which lead outside of a destination directory named "out".
var escapingNames = []string{
	"../out-evil/pwned.txt",
	"../outside.txt",
	"sub/../../outside.txt",
	"../../pwned.txt",
	"/absolute.txt",
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	assert.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	assert.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	assert.NoError(t, err)

	return string(content)
}

func writeZip(t *testing.T, path, name, content string) {
	t.Helper()

	file, err := os.Create(path)
	assert.NoError(t, err)
	defer file.Close()

	writer := zip.NewWriter(file)
	entry, err := writer.Create(name)
	assert.NoError(t, err)
	_, err = entry.Write([]byte(content))
	assert.NoError(t, err)
	assert.NoError(t, writer.Close())
}

func writeTar(t *testing.T, path, name, content string) {
	t.Helper()

	file, err := os.Create(path)
	assert.NoError(t, err)
	defer file.Close()

	writer := tar.NewWriter(file)
	assert.NoError(t, writer.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(content))}))
	_, err = writer.Write([]byte(content))
	assert.NoError(t, err)
	assert.NoError(t, writer.Close())
}

var extractors = []struct {
	name    string
	write   func(t *testing.T, path, name, content string)
	extract func(archive, dest string) error
}{
	{name: "zip", write: writeZip, extract: files.UnZip},
	{name: "tar", write: writeTar, extract: files.UnTar},
}

func TestExtractRejectsEscapingEntries(t *testing.T) {
	t.Parallel()

	for _, extractor := range extractors {
		for _, name := range escapingNames {
			t.Run(extractor.name+" "+name, func(t *testing.T) {
				t.Parallel()

				base := t.TempDir()
				work := filepath.Join(base, "work")
				assert.NoError(t, os.Mkdir(work, 0o750))
				archive := filepath.Join(base, "evil."+extractor.name)
				extractor.write(t, archive, name, "PWNED")

				err := extractor.extract(archive, filepath.Join(work, "out"))

				assert.ErrorIs(t, err, files.ErrPathIsTainted)
				found, err := files.WalkFiles(base, nil)
				assert.NoError(t, err)
				assert.Len(t, found, 1, "only the archive itself must exist")
			})
		}
	}
}

func TestExtractDoesNotFollowSymlinkOutside(t *testing.T) {
	t.Parallel()

	for _, extractor := range extractors {
		t.Run(extractor.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			dest := filepath.Join(base, "out")
			outside := filepath.Join(base, "outside")
			assert.NoError(t, os.Mkdir(dest, 0o750))
			assert.NoError(t, os.Mkdir(outside, 0o750))
			if err := os.Symlink(outside, filepath.Join(dest, "link")); err != nil {
				t.Skipf("symbolic links are not available: %v", err)
			}
			archive := filepath.Join(base, "evil."+extractor.name)
			extractor.write(t, archive, "link/pwned.txt", "PWNED")

			err := extractor.extract(archive, dest)

			assert.Error(t, err)
			assert.NoFileExists(t, filepath.Join(outside, "pwned.txt"))
		})
	}
}

func TestExtractContent(t *testing.T) {
	t.Parallel()

	for _, extractor := range extractors {
		t.Run(extractor.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			archive := filepath.Join(base, "archive."+extractor.name)
			extractor.write(t, archive, "./sub/dir/file.txt", "content")
			dest := filepath.Join(base, "out")

			assert.NoError(t, extractor.extract(archive, dest))

			assert.Equal(t, "content", readFile(t, filepath.Join(dest, "sub", "dir", "file.txt")))
		})
	}
}

//nolint:paralleltest // t.Chdir cannot be used in a parallel test.
func TestRelativePaths(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "a.txt", "A")

	assert.NoError(t, files.CopyFile("a.txt", "b.txt"))
	assert.NoError(t, files.MoveFile("b.txt", "c.txt"))
	assert.NoError(t, files.ConcatFiles([]string{"a.txt", "c.txt"}, "d.txt", 0o600))
	assert.Equal(t, "AA", readFile(t, "d.txt"))

	writeZip(t, "archive.zip", "f.txt", "F")
	assert.NoError(t, files.UnZip("archive.zip", "."))
	assert.Equal(t, "F", readFile(t, "f.txt"))
}

//nolint:paralleltest // t.Chdir cannot be used in a parallel test.
func TestConcatDirSkipsItsOwnOutput(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "a.txt", "A")
	writeFile(t, filepath.Join("sub", "b.txt"), "B")

	assert.NoError(t, files.ConcatDir(".", "z.txt", nil, 0o600))

	assert.Equal(t, "AB", readFile(t, "z.txt"))
}

func TestConcatFilesKeepsSourceUsedAsDestination(t *testing.T) {
	t.Parallel()

	source := filepath.Join(t.TempDir(), "a.txt")
	writeFile(t, source, "KEEP")

	err := files.ConcatFiles([]string{source}, source, 0o600)

	assert.ErrorIs(t, err, files.ErrSameFile)
	assert.Equal(t, "KEEP", readFile(t, source))
}

func TestCopyAndMoveNeverOverwrite(t *testing.T) {
	t.Parallel()

	operations := map[string]func(src, dst string) error{
		"copy": files.CopyFile,
		"move": files.MoveFile,
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			source := filepath.Join(base, "a.txt")
			existing := filepath.Join(base, "dst", "a.txt")
			writeFile(t, source, "NEW")
			writeFile(t, existing, "OLD")

			// Into a directory holding a file of the same name.
			assert.ErrorIs(t, operation(source, filepath.Dir(existing)), files.ErrFileAlreadyExist)
			assert.Equal(t, "OLD", readFile(t, existing))

			// Into the directory of the source itself.
			assert.ErrorIs(t, operation(source, base), files.ErrFileAlreadyExist)
			assert.Equal(t, "NEW", readFile(t, source))
		})
	}
}

func TestCopyDirRejectsDestinationInSource(t *testing.T) {
	t.Parallel()

	destinations := map[string]string{
		"itself":           "src",
		"existing subdir":  filepath.Join("src", "sub"),
		"new subdir":       filepath.Join("src", "new"),
		"new nested path":  filepath.Join("src", "sub", "new", "deeper"),
		"through a parent": filepath.Join("src", "sub", "..", "new"),
	}
	for name, destination := range destinations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			source := filepath.Join(base, "src")
			writeFile(t, filepath.Join(source, "a.txt"), "A")
			writeFile(t, filepath.Join(source, "sub", "b.txt"), "B")

			err := files.CopyDir(source, filepath.Join(base, destination))

			assert.ErrorIs(t, err, files.ErrDestInSource)
			stats, err := files.GetDirStats(source)
			assert.NoError(t, err)
			assert.Equal(t, int64(2), stats.TotalFiles, "nothing must be written")
			assert.Equal(t, int64(2), stats.TotalDirs, "nothing must be created")
		})
	}
}

//nolint:paralleltest // t.Chdir cannot be used in a parallel test.
func TestCopyDirRelativePaths(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, filepath.Join("src", "sub", "b.txt"), "B")

	assert.ErrorIs(t, files.CopyDir(".", "backup"), files.ErrDestInSource)
	assert.ErrorIs(t, files.CopyDir("src", filepath.Join("src", "backup")), files.ErrDestInSource)

	// A sibling whose name starts like the source is not inside it.
	assert.NoError(t, files.CopyDir("src", "src-copy"))
	assert.Equal(t, "B", readFile(t, filepath.Join("src-copy", "sub", "b.txt")))
}
