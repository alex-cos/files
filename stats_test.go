package files_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

func TestGetDirStatsWithoutFiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	assert.NoError(t, os.Mkdir(filepath.Join(dir, "empty"), 0o750))

	stats, err := files.GetDirStats(dir)

	if assert.NoError(t, err) {
		assert.Zero(t, stats.TotalFiles)
		assert.True(t, stats.OldestFile.IsZero(), "oldest: %s", stats.OldestFile)
		assert.True(t, stats.NewestFile.IsZero(), "newest: %s", stats.NewestFile)
	}
}

func TestGetDirStatsDates(t *testing.T) {
	t.Parallel()

	// Dates before 1970 are valid too.
	oldest := time.Date(1960, 3, 1, 12, 0, 0, 0, time.UTC)
	newest := time.Date(1965, 3, 1, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	for name, date := range map[string]time.Time{"a.txt": newest, "b.txt": oldest} {
		path := filepath.Join(dir, name)
		writeFile(t, path, "x")
		assert.NoError(t, os.Chtimes(path, date, date))
	}

	stats, err := files.GetDirStats(dir)

	if assert.NoError(t, err) {
		assert.Equal(t, oldest.Unix(), stats.OldestFile.Unix())
		assert.Equal(t, newest.Unix(), stats.NewestFile.Unix())
	}
}
