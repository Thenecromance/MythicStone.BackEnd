package Interface

type Compressor interface {
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
}
