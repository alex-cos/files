package files_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

// everyone is the identifier of the "Everyone" group, whatever its local name.
const everyone = "*S-1-1-0"

// makeUnreadable forbids reading the directory dir until the end of the test.
// Permissions set by os.Chmod do not do that on Windows.
func makeUnreadable(t *testing.T, dir string) {
	t.Helper()

	assert.NoError(t, exec.Command("icacls", dir, "/deny", everyone+":(RD)").Run()) //nolint:gosec
	t.Cleanup(func() {
		assert.NoError(t, exec.Command("icacls", dir, "/remove:d", everyone).Run()) //nolint:gosec
	})

	_, err := os.ReadDir(dir)
	if err == nil {
		t.Skip("the directory can still be read")
	}
}
