package files

import (
	"archive/tar"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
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
// Entries that would be written outside of dest are rejected.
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
		name, err := localEntryName(hdr.Name)
		if err != nil {
			return err
		}
		if hdr.FileInfo().IsDir() {
			err = root.MkdirAll(name, 0o750)
		} else {
			err = extractFile(root, name, hdr.FileInfo().Mode(), archive)
		}
		if err != nil {
			return err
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
	defer outFile.Close()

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
