package FileSystem

import (
	"os"
	"strings"
)

type FileInfo struct {
	FSMeta

	handler *os.File
}

// Close closes the file handler if it is open.
//
// return: error
//   - nil if the file handler was successfully closed, or an error if it failed.
func (f *FileInfo) Close() error {
	if f.handler == nil {
		return nil
	}
	err := f.handler.Close()
	f.handler = nil
	return err
}

// Path returns the file's path.
//
// return: string
//   - The path of the file.
func (f *FileInfo) Path() string {
	return f.handler.Name()
}

// Size returns the size of the file in bytes.
//
// return: int64
//   - The size of the file in bytes, or 0 if the file handler is nil or an error occurs.
func (f *FileInfo) Size() int64 {
	if f.handler == nil {
		return 0
	}
	info, err := f.handler.Stat()
	if err != nil {
		return 0
	}
	return info.Size()
}

// Type returns the type of the file (custom implementation).
//
// return: int
//   - The type of the file.
func (f *FileInfo) Type() int {
	return f._type
}

// --- Read methods ---

// ReadAll reads the entire content of the file and returns it as a byte slice.
//
// return: []byte, error
//   - A byte slice containing the file content, or an error if the read operation fails.
func (f *FileInfo) ReadAll() ([]byte, error) {
	if f.handler == nil {
		return nil, os.ErrInvalid
	}
	data := make([]byte, f.Size())
	_, err := f.handler.Read(data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// ReadAsLines reads the file content and splits it into lines, returning a slice of strings.
//
// return: []string, error
//   - A slice of strings representing the lines in the file, or an error if the read operation fails.
func (f *FileInfo) ReadAsLines() ([]string, error) {
	data, err := f.ReadAsString()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(data, "\n")
	return lines, nil
}

// ReadAsString reads the entire content of the file and returns it as a string.
//
// return: string, error
//   - A string containing the file content, or an error if the read operation fails.
func (f *FileInfo) ReadAsString() (string, error) {
	if f.handler == nil {
		return "", os.ErrInvalid
	}
	data := make([]byte, f.Size())
	_, err := f.handler.Read(data)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// --- Write methods ---

// Write writes the given byte slice to the file, overwriting its content.
//
// params:
//   - data: The byte slice to write.
//
// return: error
//   - nil if the write operation was successful, or an error if it failed.
func (f *FileInfo) Write(data []byte) error {
	if f.handler == nil {
		return os.ErrInvalid
	}
	_, err := f.handler.Write(data)
	if err != nil {
		return err
	}
	return nil
}

// WriteAt writes the given byte slice to the file starting at the specified offset.
//
// params:
//   - data: The byte slice to write.
//   - offset: The offset in the file where the write operation should start.
//
// return: error
//   - nil if the write operation was successful, or an error if it failed.
func (f *FileInfo) WriteAt(data []byte, offset int64) error {
	if f.handler == nil {
		return os.ErrInvalid
	}
	_, err := f.handler.WriteAt(data, offset)
	if err != nil {
		return err
	}
	return nil
}

// Append appends the given byte slice to the end of the file.
//
// params:
//   - data: The byte slice to append.
//
// return: error
//   - nil if the append operation was successful, or an error if it failed.
func (f *FileInfo) Append(data []byte) error {
	if f.handler == nil {
		return os.ErrInvalid
	}
	_, err := f.handler.WriteAt(data, f.Size())
	if err != nil {
		return err
	}
	return nil
}

// Truncate resizes the file to the specified size.
//
// params:
//   - size: The new size of the file in bytes.
//
// return: error
//   - nil if the truncate operation was successful, or an error if it failed.
func (f *FileInfo) Truncate(size int64) error {
	if f.handler == nil {
		return os.ErrInvalid
	}
	err := f.handler.Truncate(size)
	if err != nil {
		return err
	}
	return nil
}

// Clear clears the file content by truncating it to zero size.
//
// return: error
//   - nil if the clear operation was successful, or an error if it failed.
func (f *FileInfo) Clear() error {
	if f.handler == nil {
		return os.ErrInvalid
	}
	err := f.handler.Truncate(0)
	if err != nil {
		return err
	}
	return nil
}
