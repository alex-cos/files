package files

import (
	"crypto/md5"  //nolint:gosec // MD5 is offered as a checksum algorithm, not for security
	"crypto/sha1" //nolint:gosec // SHA1 is offered as a checksum algorithm, not for security
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// fileDestination returns the path to which source must be written when the
// requested destination is dst, a file or a directory. Existing files are never
// overwritten.
func fileDestination(source, dst string) (string, error) {
	destination := filepath.Clean(dst)

	info, err := os.Stat(dst)
	switch {
	case os.IsNotExist(err):
		return destination, nil
	case err != nil:
		return "", err
	case !info.IsDir():
		return "", fmt.Errorf("%w: %s", ErrFileAlreadyExist, dst)
	}

	destination = filepath.Join(destination, filepath.Base(source))

	_, err = os.Lstat(destination)
	switch {
	case os.IsNotExist(err):
		return destination, nil
	case err != nil:
		return "", err
	default:
		return "", fmt.Errorf("%w: %s", ErrFileAlreadyExist, destination)
	}
}

// checkNotSource returns ErrSameFile when destination is one of the sources.
func checkNotSource(destination string, sources []string) error {
	dstInfo, err := os.Stat(destination)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	for _, src := range sources {
		srcInfo, err := os.Stat(filepath.Clean(src))
		if err != nil {
			return err
		}
		if os.SameFile(srcInfo, dstInfo) {
			return fmt.Errorf("%w: %s", ErrSameFile, destination)
		}
	}

	return nil
}

// CopyFile copies a source file to a destination file or directory.
func CopyFile(src, dst string) error {
	var source = filepath.Clean(src)

	infosrc, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrFileNotFound, source)
		}
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, source)
		}
		return err
	}

	if infosrc.IsDir() {
		return fmt.Errorf("%w: %s", ErrFileIsDir, source)
	}

	destination, err := fileDestination(source, dst)
	if err != nil {
		return err
	}

	srcFile, err := os.Open(source)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, infosrc.Mode())
	if err != nil {
		return err
	}

	_, err = io.Copy(dstFile, srcFile)

	return closeWritten(dstFile, err)
}

// ConcatFiles concatenates all given files into one.
func ConcatFiles(sources []string, dst string, perm os.FileMode) error {
	if len(sources) == 0 {
		return ErrEmptySource
	}

	destination := filepath.Clean(dst)

	// Truncating a destination which is also a source would lose its content.
	err := checkNotSource(destination, sources)
	if err != nil {
		return err
	}

	dstFile, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}

	return closeWritten(dstFile, appendFiles(dstFile, sources))
}

// appendFiles writes the content of all sources into dst.
func appendFiles(dst io.Writer, sources []string) error {
	for _, src := range sources {
		source := filepath.Clean(src)
		srcFile, err := os.Open(source)
		if err != nil {
			return err
		}

		_, err = io.Copy(dst, srcFile)
		srcFile.Close()
		if err != nil {
			return err
		}
	}

	return nil
}

// ConcatDir concatenates all files matching the given filter in a source directory.
func ConcatDir(src, dst string, filter FilterFile, perm os.FileMode) error {
	var source = filepath.Clean(src)

	info, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrDirNotFound, src)
		}
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, src)
		}
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrDirIsFile, src)
	}

	destination := filepath.Clean(dst)

	dstFile, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}

	return closeWritten(dstFile, appendDir(dstFile, source, filter))
}

// appendDir writes into dst the content of the files of the directory source
// which match filter.
func appendDir(dst *os.File, source string, filter FilterFile) error {
	dstInfo, err := dst.Stat()
	if err != nil {
		return err
	}

	return filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		fileInfo := &FileInfo{
			Path:         path,
			Name:         info.Name(),
			Ext:          filepath.Ext(path),
			Size:         info.Size(),
			Created:      getCreatedDate(info),
			Updated:      info.ModTime(),
			IsExecutable: isExecutableFile(path),
		}

		// The output file is skipped: copying it into itself would never end.
		if info.IsDir() || os.SameFile(info, dstInfo) || (filter != nil && !filter(fileInfo)) {
			return nil
		}

		srcFile, err := os.Open(path) //nolint:gosec
		if err != nil {
			return err
		}
		_, err = io.Copy(dst, srcFile)
		srcFile.Close()

		return err
	})
}

// containsDir reports whether target is dir or one of its subdirectories.
// Directories are compared by identity rather than by name, so that relative
// paths, letter case and links cannot hide the relationship. Links below dir are
// not followed, as CopyDir does not copy them.
func containsDir(dir string, target os.FileInfo) (bool, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return false, err
	}
	if os.SameFile(info, target) {
		return true, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		found, err := containsDir(filepath.Join(dir, entry.Name()), target)
		if err != nil || found {
			return found, err
		}
	}

	return false, nil
}

// existingAncestor returns the information of path or, when it does not exist
// yet, of its closest existing parent.
func existingAncestor(path string) (os.FileInfo, error) {
	current, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	for {
		info, err := os.Stat(current)
		if err == nil {
			return info, nil
		}
		parent := filepath.Dir(current)
		if !os.IsNotExist(err) || parent == current {
			return nil, err
		}
		current = parent
	}
}

// CopyDir copies the entire source directory and sub-directories to a destination directory.
// It returns ErrDestInSource, without writing anything, when the destination is the
// source directory or lies inside it.
func CopyDir(src, dst string) error {
	src = filepath.Clean(src)
	dst = filepath.Clean(dst)

	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrDirNotFound, src)
		}
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, src)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrDirIsFile, src)
	}

	// Copying a directory into itself would never end.
	ancestor, err := existingAncestor(dst)
	if err != nil {
		return err
	}
	inside, err := containsDir(src, ancestor)
	if err != nil {
		return err
	}
	if inside {
		return fmt.Errorf("%w: %s", ErrDestInSource, dst)
	}

	return copyTree(src, dst)
}

// copyTree copies the directory src into dst, creating dst if needed.
// dst must not lie inside src.
func copyTree(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	_, err = os.Stat(dst)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if err != nil {
		err = os.MkdirAll(dst, info.Mode())
		if err != nil {
			return err
		}
	}

	return copyDirEntries(src, dst)
}

// copyDirEntries copies the content of src into the existing directory dst, skipping symlinks.
func copyDirEntries(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		switch {
		case entry.IsDir():
			err = copyTree(srcPath, dstPath)
		case entry.Type()&fs.ModeSymlink != 0:
			continue
		default:
			err = CopyFile(srcPath, dstPath)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// DeleteFile removes a single file.
func DeleteFile(path string) error {
	source := filepath.Clean(path)

	info, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrFileNotFound, source)
		}
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, source)
		}
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%w: %s", ErrFileIsDir, source)
	}

	return os.Remove(source)
}

// DeleteDir removes a directory and all its contents recursively.
func DeleteDir(path string) error {
	source := filepath.Clean(path)

	info, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrDirNotFound, source)
		}
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, source)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrDirIsFile, source)
	}

	return os.RemoveAll(source)
}

// MoveFile moves a file to a destination file or directory. Between two devices,
// the file is copied then removed: its content, permissions and modification
// date are kept.
func MoveFile(src, dst string) error {
	source := filepath.Clean(src)

	info, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrFileNotFound, source)
		}
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, source)
		}
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("%w: %s", ErrFileIsDir, source)
	}

	destination, err := fileDestination(source, dst)
	if err != nil {
		return err
	}

	err = os.Rename(source, destination)
	if isCrossDevice(err) {
		return moveByCopy(source, destination)
	}

	return err
}

// MoveDir moves a directory and all its contents to a destination directory.
// Between two devices, the tree is copied then removed: the destination must not
// exist, and the source should not be modified in the meantime.
func MoveDir(src, dst string) error {
	src = filepath.Clean(src)
	dst = filepath.Clean(dst)

	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %s", ErrDirNotFound, src)
		}
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, src)
		}
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrDirIsFile, src)
	}

	dstInfo, err := os.Stat(dst)
	if err == nil && dstInfo.IsDir() {
		dst = filepath.Join(dst, filepath.Base(src))
	}

	err = os.Rename(src, dst)
	if isCrossDevice(err) {
		return moveByCopy(src, dst)
	}

	return err
}

// FileHash calculates the hash of a file using the specified algorithm (md5, sha1, sha256, sha512).
func FileHash(path, algo string) (string, error) {
	source := filepath.Clean(path)

	info, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("%w: %s", ErrFileNotFound, source)
		}
		if os.IsPermission(err) {
			return "", fmt.Errorf("%w: %s", ErrPermissionDenied, source)
		}
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("%w: %s", ErrFileIsDir, source)
	}

	var h hash.Hash
	switch algo {
	case MD5:
		h = md5.New() //nolint:gosec
	case SHA1:
		h = sha1.New() //nolint:gosec
	case SHA256:
		h = sha256.New()
	case SHA512:
		h = sha512.New()
	default:
		return "", fmt.Errorf("unsupported algorithm: %s", algo)
	}

	file, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer file.Close()

	_, err = io.Copy(h, file)
	if err != nil {
		return "", err
	}

	hashBytes := h.Sum(nil)
	return hex.EncodeToString(hashBytes), nil
}

// GetDirStats calculates statistics for a directory (total files, size, oldest/newest file).
// OldestFile and NewestFile are zero when the directory holds no file.
// What cannot be read below the directory is skipped: the statistics of the
// rest are returned along with an error wrapping ErrIncomplete.
func GetDirStats(dir string) (*DirStats, error) {
	source := filepath.Clean(dir)

	info, err := os.Stat(source)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrDirNotFound, source)
		}
		if os.IsPermission(err) {
			return nil, fmt.Errorf("%w: %s", ErrPermissionDenied, source)
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: %s", ErrDirIsFile, source)
	}

	var stats DirStats

	var skipped []error
	err = filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if path == source {
				return err
			}
			skipped = append(skipped, err)
			// An unreadable directory still counts as one.
			if info != nil && info.IsDir() {
				stats.TotalDirs++
			}
			return nil
		}

		if info.IsDir() {
			stats.TotalDirs++
			return nil
		}

		stats.TotalFiles++
		stats.TotalSize += info.Size()

		// The first file gives both dates their initial value.
		modTime := info.ModTime()
		if stats.TotalFiles == 1 || modTime.Before(stats.OldestFile) {
			stats.OldestFile = modTime
		}
		if stats.TotalFiles == 1 || modTime.After(stats.NewestFile) {
			stats.NewestFile = modTime
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	if stats.TotalFiles > 0 {
		stats.AverageSize = stats.TotalSize / stats.TotalFiles
	}

	return &stats, incompleteError(skipped)
}
