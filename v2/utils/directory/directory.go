package directory

type Directory struct {
	path string
}

func (dir *Directory) open() error {
	return nil
}

func Open(path string) (*Directory, error) {
	dir := &Directory{
		path: path,
	}
	err := dir.open()
	if err != nil {
		return nil, err
	}
	return dir, nil
}
