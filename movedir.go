package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// movedEntry is an entry of a directory which is being moved, identified by its
// path relative to that directory.
type movedEntry struct {
	path string
	info os.FileInfo
}

// moveDirByCopy moves the directory source to destination by copying it. The
// whole tree is copied aside before it takes its final name, and only the
// entries which were copied are removed from the source.
func moveDirByCopy(source, destination string) error {
	err := checkMoveDestination(source, destination)
	if err != nil {
		return err
	}

	tmp, err := os.MkdirTemp(filepath.Dir(destination), ".move-*")
	if err != nil {
		return err
	}

	entries, err := copyEntries(source, tmp)
	if err == nil {
		err = os.Rename(tmp, destination)
	}
	if err != nil {
		return errors.Join(err, removeTemporaryTree(tmp))
	}

	// Children come after their parent: remove them first. A directory which
	// received new content in the meantime is not empty, and is therefore kept.
	for _, entry := range slices.Backward(entries) {
		err = os.Remove(filepath.Join(source, entry.path))
		if err != nil {
			return fmt.Errorf("copied to %s, but the source could not be entirely removed: %w", destination, err)
		}
	}

	return nil
}

// checkMoveDestination rejects a destination which already exists, or which lies
// inside the source, for instance on a volume mounted there.
func checkMoveDestination(source, destination string) error {
	_, err := os.Lstat(destination)
	if err == nil {
		return fmt.Errorf("%w: %s", ErrFileAlreadyExist, destination)
	}
	if !os.IsNotExist(err) {
		return err
	}

	ancestor, err := existingAncestor(destination)
	if err != nil {
		return err
	}
	inside, err := containsDir(source, ancestor)
	if err != nil {
		return err
	}
	if inside {
		return fmt.Errorf("%w: %s", ErrDestInSource, destination)
	}

	return nil
}

// copyEntries copies the content of source into the empty directory dst, and
// returns every copied entry, source itself included, parents first.
func copyEntries(source, dst string) ([]movedEntry, error) {
	var entries, links []movedEntry

	err := filepath.WalkDir(source, func(path string, dirEntry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := dirEntry.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		entry := movedEntry{path: rel, info: info}
		entries = append(entries, entry)

		switch {
		case rel == ".":
			return nil
		case info.IsDir():
			return os.Mkdir(filepath.Join(dst, rel), 0o700)
		case info.Mode()&fs.ModeSymlink != 0:
			links = append(links, entry)
			return nil
		case info.Mode().IsRegular():
			return copyNewFile(path, filepath.Join(dst, rel), info)
		default:
			return fmt.Errorf("%w: moving %s to another device", errors.ErrUnsupported, path)
		}
	})
	if err != nil {
		return nil, err
	}

	// Links come last: on Windows, their kind depends on the existing target.
	for _, link := range links {
		err = copyLink(filepath.Join(source, link.path), filepath.Join(dst, link.path))
		if err != nil {
			return nil, err
		}
	}

	return entries, copyDirAttributes(dst, entries)
}

// copyDirAttributes applies the modification date and the permissions of the
// copied directories. It runs once their content is written, children first.
func copyDirAttributes(dst string, entries []movedEntry) error {
	for _, entry := range slices.Backward(entries) {
		if !entry.info.IsDir() {
			continue
		}
		path := filepath.Join(dst, entry.path)
		err := os.Chtimes(path, time.Time{}, entry.info.ModTime())
		if err != nil {
			return err
		}
		err = os.Chmod(path, entry.info.Mode().Perm())
		if err != nil {
			return err
		}
	}

	return nil
}

// copyNewFile copies the file source, described by info, to destination, which
// must not exist.
func copyNewFile(source, destination string, info os.FileInfo) error {
	dst, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	return fillFile(dst, source, info)
}

// removeTemporaryTree removes a partial copy, whose directories may already be
// read-only.
func removeTemporaryTree(path string) error {
	err := filepath.WalkDir(path, func(dir string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}

		return os.Chmod(dir, 0o700) //nolint:gosec // A directory needs the execute bit.
	})

	return errors.Join(err, os.RemoveAll(path))
}
