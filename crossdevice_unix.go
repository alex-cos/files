//go:build unix

package files

import (
	"errors"
	"syscall"
)

// isCrossDevice reports whether err is a rename refused between two devices.
func isCrossDevice(err error) bool {
	return errors.Is(err, syscall.EXDEV)
}
