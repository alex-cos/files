package files

import (
	"regexp"
	"strings"
	"time"
)

var (
	// Directory filters.

	// FilterDirAll returns a filter that matches all directories.
	FilterDirAll = func() FilterDir {
		return func(f *DirInfo) bool {
			return true
		}
	}

	// FilterDirByName returns a filter that matches directories by exact name.
	FilterDirByName = func(name string) FilterDir {
		return func(f *DirInfo) bool {
			return name == f.Name
		}
	}

	// FilterDirByRegEx returns a filter that matches directories by regex pattern.
	FilterDirByRegEx = func(regex regexp.Regexp) FilterDir {
		return func(f *DirInfo) bool {
			return regex.MatchString(f.Name)
		}
	}

	// FilterDirBySizeGreater returns a filter that matches directories larger than the given size.
	FilterDirBySizeGreater = func(size int64) FilterDir {
		return func(f *DirInfo) bool {
			return f.Size > size
		}
	}

	// FilterDirBySizeLower returns a filter that matches directories smaller than the given size.
	FilterDirBySizeLower = func(size int64) FilterDir {
		return func(f *DirInfo) bool {
			return f.Size < size
		}
	}

	// FilterDirByNbFilesGreater returns a filter that matches directories with more files than the given count.
	FilterDirByNbFilesGreater = func(nb int64) FilterDir {
		return func(f *DirInfo) bool {
			return f.Nbfiles > nb
		}
	}

	// FilterDirByNbFilesLower returns a filter that matches directories with fewer files than the given count.
	FilterDirByNbFilesLower = func(nb int64) FilterDir {
		return func(f *DirInfo) bool {
			return f.Nbfiles < nb
		}
	}

	// FilterDirByNbFilesEqual returns a filter that matches directories with exactly the given number of files.
	FilterDirByNbFilesEqual = func(nb int64) FilterDir {
		return func(f *DirInfo) bool {
			return f.Nbfiles == nb
		}
	}

	// FilterDirAnd returns a filter that matches directories matched by all the given
	// filters. A nil filter matches everything, as does an empty list.
	FilterDirAnd = func(filters ...FilterDir) FilterDir {
		return allOf(filters)
	}

	// FilterDirOr returns a filter that matches directories matched by at least one of
	// the given filters. It matches nothing when the list is empty.
	FilterDirOr = func(filters ...FilterDir) FilterDir {
		return anyOf(filters)
	}

	// FilterDirNot returns a filter that matches directories not matched by the given
	// filter. As a nil filter matches everything, its negation matches nothing.
	FilterDirNot = not[*DirInfo, FilterDir]

	// File filters.

	// FilterFileAll returns a filter that matches all files.
	FilterFileAll = func() FilterFile {
		return func(f *FileInfo) bool {
			return true
		}
	}

	// FilterFileByName returns a filter that matches files by exact name.
	FilterFileByName = func(name string) FilterFile {
		return func(f *FileInfo) bool {
			return name == f.Name
		}
	}

	// FilterFileByRegEx returns a filter that matches files by regex pattern.
	FilterFileByRegEx = func(regex regexp.Regexp) FilterFile {
		return func(f *FileInfo) bool {
			return regex.MatchString(f.Name)
		}
	}

	// FilterFileByExt returns a filter that matches files by extension.
	FilterFileByExt = func(ext string) FilterFile {
		return func(f *FileInfo) bool {
			return strings.ToLower(ext) == f.GetExt()
		}
	}

	// FilterFileByCategory returns a filter that matches files by category.
	FilterFileByCategory = func(category string) FilterFile {
		return func(f *FileInfo) bool {
			ext := f.GetExt()
			if cat := GetFileDescCat(ext); cat != Unknown {
				return strings.EqualFold(cat, category)
			}
			return false
		}
	}

	// FilterFileByMimeType returns a filter that matches files by MIME type.
	FilterFileByMimeType = func(mimeType string) FilterFile {
		return func(f *FileInfo) bool {
			ext := f.GetExt()
			return GetMimeType(ext) == mimeType
		}
	}

	// FilterFileBySizeGreater returns a filter that matches files larger than the given size.
	FilterFileBySizeGreater = func(size int64) FilterFile {
		return func(f *FileInfo) bool {
			return f.Size > size
		}
	}

	// FilterFileBySizeLower returns a filter that matches files smaller than the given size.
	FilterFileBySizeLower = func(size int64) FilterFile {
		return func(f *FileInfo) bool {
			return f.Size < size
		}
	}

	// FilterFileByCreatedAfter returns a filter that matches files created after the given time.
	FilterFileByCreatedAfter = func(datetime time.Time) FilterFile {
		return func(f *FileInfo) bool {
			return f.Created.UnixNano() > datetime.UnixNano()
		}
	}

	// FilterFileByCreatedBefore returns a filter that matches files created before the given time.
	FilterFileByCreatedBefore = func(datetime time.Time) FilterFile {
		return func(f *FileInfo) bool {
			return f.Created.UnixNano() < datetime.UnixNano()
		}
	}

	// FilterFileByUpdatedAfter returns a filter that matches files updated after the given time.
	FilterFileByUpdatedAfter = func(datetime time.Time) FilterFile {
		return func(f *FileInfo) bool {
			return f.Updated.UnixNano() > datetime.UnixNano()
		}
	}

	// FilterFileByUpdatedBefore returns a filter that matches files updated before the given time.
	FilterFileByUpdatedBefore = func(datetime time.Time) FilterFile {
		return func(f *FileInfo) bool {
			return f.Updated.UnixNano() < datetime.UnixNano()
		}
	}

	// FilterFileAnd returns a filter that matches files matched by all the given
	// filters. A nil filter matches everything, as does an empty list.
	FilterFileAnd = func(filters ...FilterFile) FilterFile {
		return allOf(filters)
	}

	// FilterFileOr returns a filter that matches files matched by at least one of
	// the given filters. It matches nothing when the list is empty.
	FilterFileOr = func(filters ...FilterFile) FilterFile {
		return anyOf(filters)
	}

	// FilterFileNot returns a filter that matches files not matched by the given
	// filter. As a nil filter matches everything, its negation matches nothing.
	FilterFileNot = not[*FileInfo, FilterFile]
)

// allOf returns a filter matching what all the filters match.
func allOf[T any, F ~func(T) bool](filters []F) F {
	return func(item T) bool {
		for _, filter := range filters {
			if filter != nil && !filter(item) {
				return false
			}
		}

		return true
	}
}

// anyOf returns a filter matching what at least one of the filters matches.
func anyOf[T any, F ~func(T) bool](filters []F) F {
	return func(item T) bool {
		for _, filter := range filters {
			if filter == nil || filter(item) {
				return true
			}
		}

		return false
	}
}

// not returns a filter matching what filter does not match.
func not[T any, F ~func(T) bool](filter F) F {
	return func(item T) bool {
		return filter != nil && !filter(item)
	}
}
