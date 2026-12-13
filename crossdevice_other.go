//go:build !unix && !windows

package files

// isCrossDevice reports whether err is a rename refused between two devices.
// This system has no error which identifies that case.
func isCrossDevice(error) bool {
	return false
}
