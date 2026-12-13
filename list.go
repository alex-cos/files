package files

import (
	"fmt"
	"os"
	"path/filepath"
)

// ListDirs lists all directories recursively within the given directory.
// It returns a slice of DirInfo for each directory found. If a filter is provided,
// only directories matching the filter are returned.
// Subdirectories which cannot be read are left out: the others are returned
// along with an error wrapping ErrIncomplete.
func ListDirs(directory string, filter FilterDir) ([]*DirInfo, error) {
	dirs := []*DirInfo{}
	dir := filepath.Clean(directory)

	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return dirs, fmt.Errorf("%w: %s", ErrDirNotFound, dir)
		}
		if os.IsPermission(err) {
			return dirs, fmt.Errorf("%w: %s", ErrPermissionDenied, dir)
		}
		return dirs, err
	}

	if !info.IsDir() {
		return dirs, fmt.Errorf("%w: %s", ErrDirIsFile, dir)
	}

	list, err := os.ReadDir(dir)
	if err != nil {
		return dirs, err
	}

	var skipped []error
	dirs = listDirs(dir, list, filter, &skipped)

	return dirs, incompleteError(skipped)
}

// listDirs returns the directories below dir, whose entries are list, followed
// by dir itself. The errors of unreadable directories are added to skipped.
func listDirs(dir string, list []os.DirEntry, filter FilterDir, skipped *[]error) []*DirInfo {
	dirs := []*DirInfo{}
	nbDirs := int64(0)
	nbFiles := int64(0)
	size := int64(0)
	for _, file := range list {
		if file.IsDir() {
			nbDirs++
			subdir := filepath.Join(dir, file.Name())
			entries, err := os.ReadDir(subdir)
			if err != nil {
				*skipped = append(*skipped, err)
				continue
			}
			dirs = append(dirs, listDirs(subdir, entries, filter, skipped)...)
		} else {
			nbFiles++
			info, err := file.Info()
			if err != nil {
				continue
			}
			size += info.Size()
		}
	}

	dirInfo := &DirInfo{
		Path:    dir,
		Name:    filepath.Base(dir),
		NbDirs:  nbDirs,
		Nbfiles: nbFiles,
		Size:    size,
	}
	if filter != nil && !filter(dirInfo) {
		return dirs
	}

	return append(dirs, dirInfo)
}

// ListFiles lists all files within the given directory.
// It returns a slice of FileInfo for each file found. If a filter is provided,
// only files matching the filter are returned.
func ListFiles(directory string, filter FilterFile) ([]*FileInfo, error) {
	files := []*FileInfo{}
	dir := filepath.Clean(directory)

	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return files, fmt.Errorf("%w: %s", ErrDirNotFound, dir)
		}
		if os.IsPermission(err) {
			return files, fmt.Errorf("%w: %s", ErrPermissionDenied, dir)
		}
		return files, err
	}

	if !info.IsDir() {
		return files, fmt.Errorf("%w: %s", ErrDirIsFile, dir)
	}

	list, err := os.ReadDir(dir)
	if err != nil {
		return files, err
	}

	for _, file := range list {
		if file.IsDir() {
			continue
		}

		info, err := file.Info()
		if err != nil {
			return files, err
		}

		fullPath := filepath.Join(dir, file.Name())
		fileInfo := &FileInfo{
			Path:         fullPath,
			Name:         file.Name(),
			Ext:          filepath.Ext(file.Name()),
			Size:         info.Size(),
			Created:      getCreatedDate(info),
			Updated:      info.ModTime(),
			IsExecutable: isExecutableFile(fullPath),
		}
		if filter != nil && !filter(fileInfo) {
			continue
		}

		files = append(files, fileInfo)
	}

	return files, nil
}

// WalkFiles recursively walks through a directory and lists all files.
// It returns a slice of FileInfo for each file found. If a filter is provided,
// only files matching the filter are returned.
// What cannot be read below the directory is skipped: the other files are
// returned along with an error wrapping ErrIncomplete.
func WalkFiles(directory string, filter FilterFile) ([]*FileInfo, error) {
	files := []*FileInfo{}
	dir := filepath.Clean(directory)

	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return files, fmt.Errorf("%w: %s", ErrDirNotFound, dir)
		}
		if os.IsPermission(err) {
			return files, fmt.Errorf("%w: %s", ErrPermissionDenied, dir)
		}
		return files, err
	}

	if !info.IsDir() {
		return files, fmt.Errorf("%w: %s", ErrDirIsFile, dir)
	}

	var skipped []error
	err = filepath.Walk(dir,
		func(path string, info os.FileInfo, err error) error {
			if err != nil {
				if path == dir {
					return err
				}
				skipped = append(skipped, err)
				return nil
			}

			if info.IsDir() {
				return nil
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

			if filter != nil && !filter(fileInfo) {
				return nil
			}

			files = append(files, fileInfo)

			return nil
		})

	if err != nil {
		return files, err
	}

	return files, incompleteError(skipped)
}
