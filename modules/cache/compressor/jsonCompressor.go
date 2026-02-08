package compressor

import (
	"github.com/bytedance/sonic"
)

type JsonCompressor struct{}

func (JsonCompressor) Marshal(v any) ([]byte, error) {
	return sonic.Marshal(v)
}
func (JsonCompressor) Unmarshal(data []byte, v any) error {
	return sonic.Unmarshal(data, v)
}
