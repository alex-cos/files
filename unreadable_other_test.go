//go:build !windows

package files_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// makeUnreadable forbids reading the file or directory path until the end of the test.
func makeUnreadable(t *testing.T, path string) {
	t.Helper()

	assert.NoError(t, os.Chmod(path, 0))
	t.Cleanup(func() {
		assert.NoError(t, os.Chmod(path, 0o700)) //nolint:gosec // A directory needs the execute bit.
	})

	file, err := os.Open(path)
	if err == nil {
		assert.NoError(t, file.Close())
		t.Skip("the path can still be read")
	}
}
