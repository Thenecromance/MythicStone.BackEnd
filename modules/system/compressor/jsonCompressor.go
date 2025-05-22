package compressor

import "encoding/json"

type JsonCompressor struct{}

func (JsonCompressor) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}
func (JsonCompressor) Unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
