package dbparser

type ParserBase struct{}

func (p *ParserBase) ParseDBString(content string) ([]interface{}, error) {
	return nil, nil
}

func (p *ParserBase) ParseDBFile(filePath string) ([]interface{}, error) {
	return nil, nil
}
