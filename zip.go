package files

import (
	"archive/zip"
	"os"
	"path"
	"path/filepath"
)

// ZipList lists all files contained in a ZIP archive.
func ZipList(zipfile string) ([]string, error) {
	files := []string{}

	archive, err := zip.OpenReader(zipfile)
	if err != nil {
		return files, err
	}
	defer archive.Close()

	for _, f := range archive.File {
		files = append(files, f.Name)
	}

	return files, nil
}

// UnZip extracts a ZIP archive to the destination directory.
// Entries that would be written outside of dest are rejected.
func UnZip(zipfile, dest string) error {
	archive, err := zip.OpenReader(zipfile)
	if err != nil {
		return err
	}
	defer archive.Close()

	root, err := openExtractionRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()

	for _, file := range archive.File {
		err = unZipEntry(root, file)
		if err != nil {
			return err
		}
	}

	return nil
}

// unZipEntry extracts a single ZIP entry into root.
func unZipEntry(root *os.Root, file *zip.File) error {
	name, err := localEntryName(file.Name)
	if err != nil {
		return err
	}
	if file.FileInfo().IsDir() {
		return root.MkdirAll(name, 0o750)
	}

	fileInArchive, err := file.Open()
	if err != nil {
		return err
	}
	defer fileInArchive.Close()

	return extractFile(root, name, file.Mode(), fileInArchive)
}

// ZipAll creates a ZIP archive from a source folder.
func ZipAll(baseFolder, zipfile string) error {
	outFile, err := os.Create(zipfile)
	if err != nil {
		return err
	}

	return closeWritten(outFile, zipFolder(outFile, baseFolder))
}

// zipFolder writes into outFile a ZIP archive of the folder baseFolder.
func zipFolder(outFile *os.File, baseFolder string) error {
	outInfo, err := outFile.Stat()
	if err != nil {
		return err
	}

	writer := zip.NewWriter(outFile)

	err = addToZip(writer, baseFolder, "", outInfo)
	if err != nil {
		return err
	}

	err = writer.Close()
	if err != nil {
		return err
	}

	return nil
}

// addToZip recursively adds files from a directory to a ZIP archive.
// The archive being written, described by archive, is skipped.
func addToZip(writer *zip.Writer, basePath, baseInZip string, archive os.FileInfo) error {
	files, err := os.ReadDir(basePath)
	if err != nil {
		return err
	}
	for _, file := range files {
		newBase := filepath.Join(basePath, file.Name())
		name := path.Join(baseInZip, file.Name())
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
			err = writeZipEntry(writer, name, info, dat)
			if err != nil {
				return err
			}
		} else {
			err = writeZipEntry(writer, name+"/", info, nil)
			if err != nil {
				return err
			}
			err = addToZip(writer, newBase, name, archive)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// writeZipEntry adds an entry which keeps the modification date and the
// permissions described by info. content is empty for a directory.
func writeZipEntry(writer *zip.Writer, name string, info os.FileInfo, content []byte) error {
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = name
	header.Method = zip.Deflate

	entry, err := writer.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = entry.Write(content)

	return err
}
