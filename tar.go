package files

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// TarList lists all files contained in a TAR archive.
func TarList(tarfile string) ([]string, error) {
	files := []string{}

	inFile, err := os.Open(tarfile)
	if err != nil {
		return files, err
	}
	defer inFile.Close()

	archive := tar.NewReader(inFile)
	for {
		hdr, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break // End of archive
		}
		if err != nil {
			return files, err
		}
		if hdr == nil {
			continue
		}
		files = append(files, hdr.Name)
	}

	return files, nil
}

// UnTar extracts a TAR archive to the destination directory.
// Entries that would be written outside of dest are rejected, as are symbolic
// links which could lead outside of it. Creating symbolic links requires a
// specific privilege on Windows.
func UnTar(tarfile, dest string) error {
	inFile, err := os.Open(tarfile)
	if err != nil {
		return err
	}
	defer inFile.Close()

	root, err := openExtractionRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()

	archive := tar.NewReader(inFile)
	for {
		hdr, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break // End of archive
		}
		if err != nil {
			return err
		}
		if hdr == nil {
			continue
		}
		err = unTarEntry(root, hdr, archive)
		if err != nil {
			return err
		}
	}

	return nil
}

// unTarEntry extracts a single TAR entry into root.
func unTarEntry(root *os.Root, hdr *tar.Header, content io.Reader) error {
	name, err := localEntryName(hdr.Name)
	if err != nil {
		return err
	}

	switch {
	case hdr.Typeflag == tar.TypeSymlink:
		return extractSymlink(root, name, hdr.Linkname)
	case hdr.FileInfo().IsDir():
		return root.MkdirAll(name, 0o750)
	default:
		return extractFile(root, name, hdr.FileInfo().Mode(), content)
	}
}

// extractSymlink creates the symbolic link name, relative to root, pointing to
// target. A previous file or link of that name is replaced, never a directory.
func extractSymlink(root *os.Root, name, target string) error {
	dir := filepath.Dir(name)
	if !isLocalLinkTarget(dir, target) {
		return fmt.Errorf("%w: %s -> %s", ErrPathIsTainted, name, target)
	}

	err := root.MkdirAll(dir, 0o750)
	if err != nil {
		return err
	}
	// The target was checked against the location written in the archive, which
	// must therefore not go through another link.
	err = checkRealDirectory(root, dir)
	if err != nil {
		return err
	}

	info, err := root.Lstat(name)
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return err
	case info.IsDir():
		return fmt.Errorf("%w: %s", ErrFileAlreadyExist, name)
	default:
		err = root.Remove(name)
		if err != nil {
			return err
		}
	}

	return root.Symlink(filepath.FromSlash(target), name)
}

// isLocalLinkTarget reports whether a link located in the directory dir and
// pointing to target stays inside the extraction root.
func isLocalLinkTarget(dir, target string) bool {
	target = filepath.FromSlash(target)
	separator := string(filepath.Separator)
	if target == "" || filepath.VolumeName(target) != "" || strings.HasPrefix(target, separator) {
		return false
	}

	depth := 0
	if dir != "." {
		depth = len(strings.Split(dir, separator))
	}

	// ".." is only accepted at the beginning: after a name, which may itself be
	// a link, it would not necessarily lead back to where it seems to.
	named := false
	for part := range strings.SplitSeq(target, separator) {
		switch part {
		case "", ".":
		case "..":
			depth--
			if named || depth < 0 {
				return false
			}
		default:
			named = true
		}
	}

	return true
}

// checkRealDirectory returns ErrPathIsTainted when dir, or one of its parents,
// is a link rather than a directory.
func checkRealDirectory(root *os.Root, dir string) error {
	for ; dir != "."; dir = filepath.Dir(dir) {
		info, err := root.Lstat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("%w: %s", ErrPathIsTainted, dir)
		}
	}

	return nil
}

// TarAll creates a TAR archive from a source folder.
func TarAll(baseFolder, tarfile string) error {
	outFile, err := os.Create(tarfile)
	if err != nil {
		return err
	}

	return closeWritten(outFile, tarFolder(outFile, baseFolder))
}

// tarFolder writes into outFile a TAR archive of the folder baseFolder.
func tarFolder(outFile *os.File, baseFolder string) error {
	outInfo, err := outFile.Stat()
	if err != nil {
		return err
	}

	writer := tar.NewWriter(outFile)

	err = addToTar(writer, baseFolder, "", outInfo)
	if err != nil {
		return err
	}

	err = writer.Close()
	if err != nil {
		return err
	}

	return nil
}

// addToTar recursively adds files from a directory to a TAR archive.
// The archive being written, described by archive, is skipped.
func addToTar(writer *tar.Writer, basePath, baseInTar string, archive os.FileInfo) error {
	files, err := os.ReadDir(basePath)
	if err != nil {
		return err
	}
	for _, file := range files {
		newBase := filepath.Join(basePath, file.Name())
		name := path.Join(baseInTar, file.Name())
		info, err := os.Stat(newBase)
		if err != nil {
			return err
		}
		if os.SameFile(info, archive) {
			continue
		}
		if !file.IsDir() {
			dat, err := os.ReadFile(newBase)
			if err != nil {
				return err
			}
			//nolint:exhaustruct
			hdr := &tar.Header{Name: name, Size: int64(len(dat))}
			err = writeTarEntry(writer, hdr, info, dat)
			if err != nil {
				return err
			}
		} else {
			// Directories have their own entry, so that empty ones are kept.
			//nolint:exhaustruct
			hdr := &tar.Header{Name: name + "/", Typeflag: tar.TypeDir}
			err = writeTarEntry(writer, hdr, info, nil)
			if err != nil {
				return err
			}
			err = addToTar(writer, newBase, name, archive)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// writeTarEntry adds an entry with the modification date and the permissions
// described by info. content is empty for a directory.
func writeTarEntry(writer *tar.Writer, hdr *tar.Header, info os.FileInfo, content []byte) error {
	hdr.Mode = int64(info.Mode().Perm())
	hdr.ModTime = info.ModTime()

	err := writer.WriteHeader(hdr)
	if err != nil {
		return err
	}
	_, err = writer.Write(content)

	return err
}
