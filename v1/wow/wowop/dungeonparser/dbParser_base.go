package dungeonparser

type DbParserBase struct {
}

func (d *DbParserBase) ParseDBString(content string) ([]interface{}, error) {
	return nil, nil
}

func (d *DbParserBase) ParseDBFile(filePath string) ([]interface{}, error) {
	return nil, nil
}
