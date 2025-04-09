package files

import "os"

type File struct {
	path    string
	handler *os.File
}

func (f *File) open() error {
	var err error

	f.handler, err = os.OpenFile(f.path /* os.O_APPEND| */, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		if os.IsNotExist(err) {
			return FileNotFoundError
		}
		return err
	}
	return nil
}

func (f *File) Close() {
	if f.handler != nil {
		f.handler.Close()
	}
}

func (f *File) Path() string {
	return f.path
}

func (f *File) Exists() bool {
	_, err := f.handler.Stat()
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		return true
	}
	return true
}

func (f *File) Size() int64 {
	info, err := f.handler.Stat()
	if err != nil {
		return 0
	}
	return info.Size()
}

func (f *File) Write(data []byte) error {
	_, err := f.handler.Write(data)
	if err != nil {
		return FileWriteError
	}
	return nil
}

// Append appends data to the file. If the file does not exist, it creates it.
// If the file exists, it appends the data to the end of the file.
// It returns an error if the file cannot be opened or written to.
func (f *File) Append(data []byte) error {
	if f.handler == nil {
		var err error
		f.handler, err = os.OpenFile(f.path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
		if err != nil {
			return FileWriteError
		}
	}

	_, err := f.handler.WriteAt(data, f.Size())
	if err != nil {
		return FileWriteError
	}
	return nil

}

func (f *File) Clear() {
	f.handler.Seek(0, 0)
	f.handler.Truncate(0)

}

func (f *File) Read() []byte {
	data := make([]byte, f.Size())
	_, err := f.handler.Read(data)
	if err != nil {
		return nil
	}
	return data
}

func Open(path string) *File {
	f := &File{
		path: path,
	}
	if err := f.open(); err != nil {
		return nil
	}
	return f
}
