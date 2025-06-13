// Package JsonEncoding implements JsonEncoding

package JsonEncoding

import (
	"github.com/bytedance/sonic"
)

const ModuleVersion = "0.1.0"

type JsonCompressor struct{}

func (JsonCompressor) Marshal(v any) ([]byte, error) {
	return sonic.Marshal(v)
}
func (JsonCompressor) Unmarshal(data []byte, v any) error {
	return sonic.Unmarshal(data, v)
}
