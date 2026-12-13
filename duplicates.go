package files

import (
	"cmp"
	"errors"
	"maps"
	"os"
	"slices"
)

// FindDuplicates searches directory recursively for files with the same content,
// among those matching filter, which may be nil. Files are grouped by size, then
// by SHA-256 hash, so that only files sharing their size are read.
//
// Each group holds at least two files, in the order of WalkFiles. Groups are
// sorted by decreasing file size. Symbolic links and special files are ignored.
// Hard links to a same file are reported, although removing one of them frees no
// space. All empty files are identical: FilterFileBySizeGreater(0) excludes them.
//
// What cannot be read is skipped: the duplicates found among the other files are
// returned along with an error wrapping ErrIncomplete.
func FindDuplicates(directory string, filter FilterFile) ([][]*FileInfo, error) {
	found, walkErr := WalkFiles(directory, filter)
	if walkErr != nil && !errors.Is(walkErr, ErrIncomplete) {
		return nil, walkErr
	}

	bySize := map[int64][]*FileInfo{}
	for _, file := range found {
		bySize[file.Size] = append(bySize[file.Size], file)
	}
	largestFirst := func(a, b int64) int { return cmp.Compare(b, a) }

	var skipped []error
	groups := [][]*FileInfo{}
	for _, size := range slices.SortedFunc(maps.Keys(bySize), largestFirst) {
		if len(bySize[size]) > 1 {
			groups = append(groups, groupByHash(bySize[size], &skipped)...)
		}
	}

	return groups, errors.Join(walkErr, incompleteError(skipped))
}

// groupByHash returns the groups of at least two files, among candidates, which
// have the same content. The errors of unreadable files are added to skipped.
func groupByHash(candidates []*FileInfo, skipped *[]error) [][]*FileInfo {
	hashes := []string{} // in the order of their first file
	byHash := map[string][]*FileInfo{}
	for _, file := range candidates {
		// Reading a link would read its target, and reading a pipe may block.
		info, err := os.Lstat(file.Path)
		if err == nil && !info.Mode().IsRegular() {
			continue
		}
		hash := ""
		if err == nil {
			hash, err = FileHash(file.Path, SHA256)
		}
		if err != nil {
			*skipped = append(*skipped, err)
			continue
		}

		if byHash[hash] == nil {
			hashes = append(hashes, hash)
		}
		byHash[hash] = append(byHash[hash], file)
	}

	groups := [][]*FileInfo{}
	for _, hash := range hashes {
		if len(byHash[hash]) > 1 {
			groups = append(groups, byHash[hash])
		}
	}

	return groups
}
