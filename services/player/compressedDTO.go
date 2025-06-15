package playerservice

type CompressedDTO struct {
	rawData    string // for debugging purposes, can be empty
	compressed []byte
	UpdatedAt  int64
}

func (dto *CompressedDTO) Length() int {
	return len(dto.compressed)
}
