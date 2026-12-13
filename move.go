package files

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// moveByCopy moves source to destination when renaming is not possible, as
// between two devices. The source is removed only once its copy is complete, and
// nothing is left behind when the copy fails.
func moveByCopy(source, destination string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}

	switch {
	case info.IsDir():
		return moveDirByCopy(source, destination)
	case info.Mode()&fs.ModeSymlink != 0:
		// The link itself is moved, as a rename would do.
		err = copyLink(source, destination)
	case info.Mode().IsRegular():
		err = copyThroughTempFile(source, destination, info)
	default:
		err = fmt.Errorf("%w: moving %s to another device", errors.ErrUnsupported, source)
	}
	if err != nil {
		return err
	}

	err = os.Remove(source)
	if err != nil {
		return errors.Join(err, os.Remove(destination))
	}

	return nil
}

// copyLink creates at destination a link with the same target as source.
func copyLink(source, destination string) error {
	target, err := os.Readlink(source)
	if err != nil {
		return err
	}

	return os.Symlink(target, destination)
}

// copyThroughTempFile copies the file source, described by info, to
// destination. The data is written to a temporary file first, so that
// destination never holds a partial copy.
func copyThroughTempFile(source, destination string, info os.FileInfo) error {
	tmp, err := os.CreateTemp(filepath.Dir(destination), ".move-*")
	if err != nil {
		return err
	}

	err = fillFile(tmp, source, info)
	if err == nil {
		err = os.Rename(tmp.Name(), destination)
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}

	return nil
}

// fillFile writes the content, modification date and permissions of source into
// dst, then closes it.
func fillFile(dst *os.File, source string, info os.FileInfo) error {
	defer dst.Close()

	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()

	_, err = io.Copy(dst, src)
	if err != nil {
		return err
	}

	// The source is about to be removed: write errors must not go unnoticed.
	err = dst.Sync()
	if err != nil {
		return err
	}
	err = dst.Close()
	if err != nil {
		return err
	}

	err = os.Chtimes(dst.Name(), time.Time{}, info.ModTime())
	if err != nil {
		return err
	}

	return os.Chmod(dst.Name(), info.Mode().Perm())
}
