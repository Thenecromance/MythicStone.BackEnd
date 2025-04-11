package dungeonparser

type IParser interface {
	// ParseDBString parses the content of a storage string
	ParseDBString(content string) ([]interface{}, error)
	// ParseDBFile parses the content of a storage file
	ParseDBFile(filePath string) ([]interface{}, error)
}
