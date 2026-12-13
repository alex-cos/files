//go:build windows

package files

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func getCreatedDate(info os.FileInfo) time.Time {
	created := info.ModTime()
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if ok {
		created = time.Unix(0, data.CreationTime.Nanoseconds())
	}
	return created
}

func isExecutableFile(path string) bool {
	// fileDescriptions is indexed by extension without the leading dot.
	// An unknown extension gives the zero value, which is not executable.
	return fileDescriptions[cleanExtension(filepath.Ext(path))].IsExecutable
}
