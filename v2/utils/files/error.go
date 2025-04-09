package files

import "fmt"

var (
	FileNotFoundError = fmt.Errorf("File not found")
	FileWriteError    = fmt.Errorf("File write error")
	FileReadError     = fmt.Errorf("File read error")
)
