package files_test

import (
	"path/filepath"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

func TestIsExecutableOnWindows(t *testing.T) {
	t.Parallel()

	expected := map[string]bool{
		"program.exe": true,
		"upper.EXE":   true,
		"script.bat":  true,
		"setup.msi":   true,
		"notes.txt":   false,
		"unknown.zzz": false,
		"noext":       false,
	}
	dir := t.TempDir()
	for name := range expected {
		writeFile(t, filepath.Join(dir, name), "x")
	}

	listers := map[string]func(string, files.FilterFile) ([]*files.FileInfo, error){
		"ListFiles": files.ListFiles,
		"WalkFiles": files.WalkFiles,
	}
	for listerName, list := range listers {
		items, err := list(dir, nil)
		assert.NoError(t, err)

		actual := map[string]bool{}
		for _, item := range items {
			actual[item.Name] = item.IsExecutable
		}
		assert.Equal(t, expected, actual, listerName)
	}
}
