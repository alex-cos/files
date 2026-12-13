package files

import "errors"

var (
	// ErrFileNotFound is returned when a file does not exist.
	ErrFileNotFound = errors.New("file not found")

	// ErrDirNotFound is returned when a directory does not exist.
	ErrDirNotFound = errors.New("directory not found")

	// ErrFileIsDir is returned when a file path points to a directory.
	ErrFileIsDir = errors.New("path is a directory")

	// ErrDirIsFile is returned when a directory path points to a file.
	ErrDirIsFile = errors.New("path is a file")

	// ErrFileAlreadyExist is returned when a file already exist.
	ErrFileAlreadyExist = errors.New("file already exist")

	// ErrSameFile is returned when the destination is also one of the sources.
	ErrSameFile = errors.New("source and destination are the same file")

	// ErrDestInSource is returned when a directory would be copied into itself.
	ErrDestInSource = errors.New("destination is inside the source directory")

	// ErrEmptySource is returned when no source files are provided.
	ErrEmptySource = errors.New("no source files provided")

	// ErrPermissionDenied is returned when file access is denied.
	ErrPermissionDenied = errors.New("permission denied")

	// ErrPathIsTainted is returned when a path is tainted.
	ErrPathIsTainted = errors.New("filepath is tainted")

	// ErrFileIsTooBig is returned when the size is to high.
	ErrFileIsTooBig = errors.New("file exceeds max size")

	// ErrIncomplete is returned along with partial results, when some of the
	// content of a directory could not be read.
	ErrIncomplete = errors.New("incomplete results")
)
