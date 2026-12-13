package files_test

import (
	"archive/tar"
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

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
	assert.Equal(t, []string{"a.txt", "sub/", "sub/b.txt", "sub/deep/", "sub/deep/c.txt"}, names)
}

var archivers = []struct {
	name    string
	create  func(source, archive string) error
	list    func(archive string) ([]string, error)
	extract func(archive, dest string) error
	dates   func(t *testing.T, archive string) map[string]int64
}{
	{name: "zip", create: files.ZipAll, list: files.ZipList, extract: files.UnZip, dates: zipDates},
	{name: "tar", create: files.TarAll, list: files.TarList, extract: files.UnTar, dates: tarDates},
}

// zipDates returns the modification date of every entry of a ZIP archive.
func zipDates(t *testing.T, archive string) map[string]int64 {
	t.Helper()

	reader, err := zip.OpenReader(archive)
	assert.NoError(t, err)
	defer reader.Close()

	dates := map[string]int64{}
	for _, file := range reader.File {
		dates[file.Name] = file.Modified.Unix()
	}

	return dates
}

// tarDates returns the modification date of every entry of a TAR archive.
func tarDates(t *testing.T, archive string) map[string]int64 {
	t.Helper()

	file, err := os.Open(archive)
	assert.NoError(t, err)
	defer file.Close()

	dates := map[string]int64{}
	reader := tar.NewReader(file)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return dates
		}
		if !assert.NoError(t, err) {
			return dates
		}
		dates[header.Name] = header.ModTime.Unix()
	}
}

func TestArchiveKeepsModificationDates(t *testing.T) {
	t.Parallel()

	for _, archiver := range archivers {
		t.Run(archiver.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			source := filepath.Join(base, "src")
			writeFile(t, filepath.Join(source, "sub", "b.txt"), "B")
			date := time.Date(2020, 5, 17, 10, 20, 30, 0, time.UTC)
			assert.NoError(t, os.Chtimes(filepath.Join(source, "sub", "b.txt"), date, date))
			assert.NoError(t, os.Chtimes(filepath.Join(source, "sub"), date, date))
			archive := filepath.Join(base, "archive."+archiver.name)

			assert.NoError(t, archiver.create(source, archive))

			expected := map[string]int64{"sub/": date.Unix(), "sub/b.txt": date.Unix()}
			assert.Equal(t, expected, archiver.dates(t, archive))
		})
	}
}

func TestArchiveKeepsEmptyDirectories(t *testing.T) {
	t.Parallel()

	for _, archiver := range archivers {
		t.Run(archiver.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			source := filepath.Join(base, "src")
			assert.NoError(t, os.MkdirAll(filepath.Join(source, "empty", "nested"), 0o750))
			archive := filepath.Join(base, "archive."+archiver.name)
			dest := filepath.Join(base, "dest")

			assert.NoError(t, archiver.create(source, archive))
			assert.NoError(t, archiver.extract(archive, dest))

			assert.DirExists(t, filepath.Join(dest, "empty", "nested"))
		})
	}
}

func TestArchiveDoesNotContainItself(t *testing.T) {
	t.Parallel()

	for _, archiver := range archivers {
		t.Run(archiver.name, func(t *testing.T) {
			t.Parallel()

			source := t.TempDir()
			writeFile(t, filepath.Join(source, "sub", "b.txt"), "B")
			archive := filepath.Join(source, "sub", "archive."+archiver.name)

			// The second run overwrites the archive of the first one.
			for range 2 {
				assert.NoError(t, archiver.create(source, archive))

				names, err := archiver.list(archive)
				assert.NoError(t, err)
				assert.Equal(t, []string{"sub/", "sub/b.txt"}, names)
			}
		})
	}
}
