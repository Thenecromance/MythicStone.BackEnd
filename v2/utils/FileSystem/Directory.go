package FileSystem

import (
	"os"
	"path/filepath"
)

type DirectoryInfo struct {
	FSMeta

	path string
}

// Path returns the directory's path.
//
// return: string
//   - The path of the directory.
func (d *DirectoryInfo) Path() string {
	return d.path
}

// Exists checks if the directory exists.
//
// return: bool
//   - true if the directory exists, false otherwise.
func (d *DirectoryInfo) Exists() bool {
	_, err := os.Stat(d.path)
	return !os.IsNotExist(err)
}

// Create creates the directory if it does not exist.
//
// return: error
//   - nil if the directory was successfully created, or an error if it failed.
func (d *DirectoryInfo) Create() error {
	return os.MkdirAll(d.path, os.ModePerm)
}

// Delete removes the directory and its contents.
//
// return: error
//   - nil if the directory was successfully deleted, or an error if it failed.
func (d *DirectoryInfo) Delete() error {
	return os.RemoveAll(d.path)
}

// ListFiles lists all files in the directory.
//
// return: []string, error
//   - A slice of file names in the directory, or an error if the operation fails.
func (d *DirectoryInfo) ListFiles() ([]string, error) {
	files := []string{}
	entries, err := os.ReadDir(d.path)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

// ListDirectories lists all subdirectories in the directory.
//
// return: []string, error
//   - A slice of subdirectory names in the directory, or an error if the operation fails.
func (d *DirectoryInfo) ListDirectories() ([]string, error) {
	directories := []string{}
	entries, err := os.ReadDir(d.path)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			directories = append(directories, entry.Name())
		}
	}
	return directories, nil
}

// Walk traverses the directory tree rooted at the directory.
//
// params:
//   - walkFn: A function to call for each file or directory visited.
//
// return: error
//   - nil if the walk operation was successful, or an error if it failed.
func (d *DirectoryInfo) Walk(walkFn filepath.WalkFunc) error {
	return filepath.Walk(d.path, walkFn)
}
