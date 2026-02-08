package compressor

import "github.com/vmihailenco/msgpack/v5"

type MsgPackCompressor struct{}

func (MsgPackCompressor) Marshal(v any) ([]byte, error) {
	return msgpack.Marshal(v)
}
func (MsgPackCompressor) Unmarshal(data []byte, v any) error {
	return msgpack.Unmarshal(data, v)
}

func NewMsgPackCompressor() MsgPackCompressor {
	return MsgPackCompressor{}
}
