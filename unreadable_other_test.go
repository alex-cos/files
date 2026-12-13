//go:build !windows

package files_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// makeUnreadable forbids reading the directory dir until the end of the test.
func makeUnreadable(t *testing.T, dir string) {
	t.Helper()

	assert.NoError(t, os.Chmod(dir, 0))
	t.Cleanup(func() {
		assert.NoError(t, os.Chmod(dir, 0o700)) //nolint:gosec // A directory needs the execute bit.
	})

	_, err := os.ReadDir(dir)
	if err == nil {
		t.Skip("the directory can still be read")
	}
}
