package FileSystem

const (
	Dir = 1 << iota
	File
)

type FSMeta struct {
	_type int
}
