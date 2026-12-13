package files_test

import (
	"archive/tar"
	"os"
	"path/filepath"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

// tarEntry is a symbolic link when link is set, and a regular file otherwise.
type tarEntry struct {
	name    string
	content string
	link    string
}

func writeTarEntries(t *testing.T, path string, entries ...tarEntry) {
	t.Helper()

	file, err := os.Create(path)
	assert.NoError(t, err)
	defer file.Close()

	writer := tar.NewWriter(file)
	for _, entry := range entries {
		header := &tar.Header{Name: entry.name, Mode: 0o600, Size: int64(len(entry.content))}
		if entry.link != "" {
			header.Typeflag = tar.TypeSymlink
			header.Linkname = entry.link
		}
		assert.NoError(t, writer.WriteHeader(header))
		_, err = writer.Write([]byte(entry.content))
		assert.NoError(t, err)
	}
	assert.NoError(t, writer.Close())
}

// Creating a symbolic link requires a privilege on Windows.
func symlinksAvailable(t *testing.T) bool {
	t.Helper()

	return os.Symlink("target", filepath.Join(t.TempDir(), "probe")) == nil
}

func TestUnTarRestoresSymlinks(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	archive := filepath.Join(base, "links.tar")
	writeTarEntries(t, archive,
		tarEntry{name: "sub/target.txt", content: "T"},
		tarEntry{name: "link", link: "sub/target.txt"},
		tarEntry{name: "other/up", link: "../sub/target.txt"},
		tarEntry{name: "directory", link: "sub"},
		tarEntry{name: "dangling", link: "sub/absent"},
	)
	dest := filepath.Join(base, "out")

	if !symlinksAvailable(t) {
		// An error is expected, never an empty file in place of the link.
		assert.Error(t, files.UnTar(archive, dest))
		assert.NoFileExists(t, filepath.Join(dest, "link"))

		return
	}

	// The second extraction replaces the links left by the first one.
	for range 2 {
		assert.NoError(t, files.UnTar(archive, dest))
	}
	for _, name := range []string{"link", "other/up", "directory/target.txt"} {
		assert.Equal(t, "T", readFile(t, filepath.Join(dest, name)), name)
	}
	for _, name := range []string{"link", "other/up", "directory", "dangling"} {
		info, err := os.Lstat(filepath.Join(dest, name))
		if assert.NoError(t, err) {
			assert.NotZero(t, info.Mode()&os.ModeSymlink, "%s must be a symbolic link", name)
		}
	}
}

func TestUnTarRejectsUnsafeSymlinks(t *testing.T) {
	t.Parallel()

	links := map[string]tarEntry{
		"parent":             {name: "link", link: "../outside"},
		"too many parents":   {name: "sub/link", link: "../../outside"},
		"absolute":           {name: "link", link: "/etc/passwd"},
		"parent after name":  {name: "link", link: "sub/../.."},
		"parent after name2": {name: "sub/link", link: "other/../file"},
	}
	for caseName, link := range links {
		t.Run(caseName, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			archive := filepath.Join(base, "links.tar")
			writeTarEntries(t, archive, link)
			dest := filepath.Join(base, "out")

			err := files.UnTar(archive, dest)

			assert.ErrorIs(t, err, files.ErrPathIsTainted)
			_, err = os.Lstat(filepath.Join(dest, link.name))
			assert.ErrorIs(t, err, os.ErrNotExist)
		})
	}
}

// "x/link" is really "link", from where "../y" leads outside.
func TestUnTarRejectsSymlinkBelowSymlink(t *testing.T) {
	t.Parallel()

	if !symlinksAvailable(t) {
		t.Skip("symbolic links are not available")
	}
	base := t.TempDir()
	archive := filepath.Join(base, "links.tar")
	writeTarEntries(t, archive,
		tarEntry{name: "x", link: "."},
		tarEntry{name: "x/link", link: "../y"},
	)
	dest := filepath.Join(base, "out")

	err := files.UnTar(archive, dest)

	assert.ErrorIs(t, err, files.ErrPathIsTainted)
	_, err = os.Lstat(filepath.Join(dest, "link"))
	assert.ErrorIs(t, err, os.ErrNotExist)
}
