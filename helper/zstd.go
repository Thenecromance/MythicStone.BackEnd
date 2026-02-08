package helper

import (
	"bytes"
	"github.com/klauspost/compress/zstd"
	"sync"
)

var (
	// 使用 sync.Pool 来管理压缩器和解压器，提高并发性能
	encoderPool sync.Pool
	decoderPool sync.Pool
)

func init() {
	// 初始化 encoderPool
	encoderPool = sync.Pool{
		New: func() interface{} {
			enc, err := zstd.NewWriter(nil)
			if err != nil {
				panic(err) // 初始化失败时直接 panic，因为这是程序启动时的问题
			}
			return enc
		},
	}

	// 初始化 decoderPool
	decoderPool = sync.Pool{
		New: func() interface{} {
			dec, err := zstd.NewReader(nil)
			if err != nil {
				panic(err) // 同上
			}
			return dec
		},
	}
}

// Compress 压缩数据
func Compress(data []byte) ([]byte, error) {
	// 从池中获取 encoder
	encoder := encoderPool.Get().(*zstd.Encoder)
	defer encoderPool.Put(encoder)

	var buf bytes.Buffer
	encoder.Reset(&buf)

	if _, err := encoder.Write(data); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Decompress 解压数据
func Decompress(compressed []byte) ([]byte, error) {
	// 从池中获取 decoder
	decoder := decoderPool.Get().(*zstd.Decoder)
	defer decoderPool.Put(decoder)

	return decoder.DecodeAll(compressed, nil)
}
