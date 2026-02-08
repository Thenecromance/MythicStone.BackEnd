package compressor

type Compressor interface {
	Marshal(obj any) ([]byte, error)
	Unmarshal(data []byte, obj any) error
}
