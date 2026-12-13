package files

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const maxDecompressedSize = 1 << 30 // 1 073 741 824 bytes
const bufferSize = 64 * 1024        // 64 KB buffer

// openExtractionRoot creates dest if needed and opens it as a root that archive
// entries cannot escape, including through symbolic links.
func openExtractionRoot(dest string) (*os.Root, error) {
	err := os.MkdirAll(dest, 0o750)
	if err != nil {
		return nil, err
	}

	return os.OpenRoot(dest)
}

// localEntryName converts the name of an archive entry into a path relative to
// the destination directory, rejecting names that would lead outside of it.
func localEntryName(name string) (string, error) {
	local := filepath.Clean(filepath.FromSlash(name))
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("%w: %s", ErrPathIsTainted, name)
	}

	return local, nil
}

// extractFile writes the content of src into the file name, relative to root.
// Only the permission bits of mode are applied.
func extractFile(root *os.Root, name string, mode os.FileMode, src io.Reader) error {
	err := root.MkdirAll(filepath.Dir(name), 0o750)
	if err != nil {
		return err
	}

	dstFile, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode.Perm())
	if err != nil {
		return err
	}

	return closeWritten(dstFile, copyIO(dstFile, src))
}

// closeWritten closes a file which was written to, and returns the error of
// that writing, err. Some data may only be found to be lost when closing, so
// that failure is returned when the writing succeeded.
func closeWritten(file io.Closer, err error) error {
	closeErr := file.Close()
	if err != nil {
		return err
	}

	return closeErr
}

// incompleteError reports the errors of the parts of a directory which had to
// be skipped. It returns nil when there is none.
func incompleteError(skipped []error) error {
	if len(skipped) == 0 {
		return nil
	}

	return fmt.Errorf("%w: %w", ErrIncomplete, errors.Join(skipped...))
}

func copyIO(dst io.Writer, src io.Reader) error {
	var total int64
	buf := make([]byte, bufferSize)
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			total += int64(n)
			if total > maxDecompressedSize {
				return ErrFileIsTooBig
			}
			_, err := dst.Write(buf[:n])
			if err != nil {
				return err
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return readErr
		}
	}

	return nil
}
