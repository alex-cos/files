package files

import (
	"errors"
	"syscall"
)

// errNotSameDevice is ERROR_NOT_SAME_DEVICE, which syscall does not define.
const errNotSameDevice = syscall.Errno(17)

// isCrossDevice reports whether err is a rename refused between two devices.
func isCrossDevice(err error) bool {
	return errors.Is(err, errNotSameDevice)
}
