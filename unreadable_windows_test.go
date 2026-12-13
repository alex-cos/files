package files_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

// everyone is the identifier of the "Everyone" group, whatever its local name.
const everyone = "*S-1-1-0"

// makeUnreadable forbids reading the file or directory path until the end of the test.
// Permissions set by os.Chmod do not do that on Windows.
func makeUnreadable(t *testing.T, path string) {
	t.Helper()

	assert.NoError(t, exec.Command("icacls", path, "/deny", everyone+":(RD)").Run()) //nolint:gosec
	t.Cleanup(func() {
		assert.NoError(t, exec.Command("icacls", path, "/remove:d", everyone).Run()) //nolint:gosec
	})

	file, err := os.Open(path)
	if err == nil {
		assert.NoError(t, file.Close())
		t.Skip("the path can still be read")
	}
}
