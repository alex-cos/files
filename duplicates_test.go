package files_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

// relativeGroups returns the paths of the groups, relative to dir.
func relativeGroups(t *testing.T, dir string, groups [][]*files.FileInfo) [][]string {
	t.Helper()

	result := [][]string{}
	for _, group := range groups {
		names := []string{}
		for _, file := range group {
			name, err := filepath.Rel(dir, file.Path)
			assert.NoError(t, err)
			names = append(names, filepath.ToSlash(name))
		}
		result = append(result, names)
	}

	return result
}

func TestFindDuplicates(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for name, content := range map[string]string{
		"a.txt":       "hello",
		"b.txt":       "world", // same size, other content
		"sub/c.txt":   "hello",
		"d.txt":       "world",
		"e.txt":       "a longer content",
		"sub/f.txt":   "a longer content",
		"sub/g.txt":   "a longer content",
		"alone.txt":   "no other file has this size",
		"empty1":      "",
		"sub/empty2":  "",
		"other/h.txt": "hallo",
	} {
		writeFile(t, filepath.Join(dir, name), content)
	}

	groups, err := files.FindDuplicates(dir, nil)

	assert.NoError(t, err)
	assert.Equal(t, [][]string{
		{"e.txt", "sub/f.txt", "sub/g.txt"},
		{"a.txt", "sub/c.txt"},
		{"b.txt", "d.txt"},
		{"empty1", "sub/empty2"},
	}, relativeGroups(t, dir, groups))

	groups, err = files.FindDuplicates(dir, files.FilterFileAnd(
		files.FilterFileBySizeGreater(0),
		files.FilterFileBySizeLower(10),
	))

	assert.NoError(t, err)
	assert.Equal(t, [][]string{{"a.txt", "sub/c.txt"}, {"b.txt", "d.txt"}}, relativeGroups(t, dir, groups))
}

func TestFindDuplicatesNone(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), "A")
	writeFile(t, filepath.Join(dir, "b.txt"), "B")

	groups, err := files.FindDuplicates(dir, nil)

	assert.NoError(t, err)
	assert.Empty(t, groups)

	_, err = files.FindDuplicates(filepath.Join(dir, "missing"), nil)
	assert.ErrorIs(t, err, files.ErrDirNotFound)
}

func TestFindDuplicatesIgnoresLinks(t *testing.T) {
	t.Parallel()

	if !symlinksAvailable(t) {
		t.Skip("symbolic links are not available")
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), "A")
	assert.NoError(t, os.Symlink("a.txt", filepath.Join(dir, "link1")))
	assert.NoError(t, os.Symlink("a.txt", filepath.Join(dir, "link2")))

	groups, err := files.FindDuplicates(dir, nil)

	assert.NoError(t, err)
	assert.Empty(t, groups)
}

func TestFindDuplicatesSkipsWhatCannotBeRead(t *testing.T) {
	t.Parallel()

	for name, locked := range map[string]string{"file": "locked/c.txt", "directory": "locked"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			for _, file := range []string{"a.txt", "b.txt", "locked/c.txt"} {
				writeFile(t, filepath.Join(dir, file), "same")
			}
			makeUnreadable(t, filepath.Join(dir, locked))

			groups, err := files.FindDuplicates(dir, nil)

			assertIncomplete(t, err)
			assert.Equal(t, [][]string{{"a.txt", "b.txt"}}, relativeGroups(t, dir, groups))
		})
	}
}
