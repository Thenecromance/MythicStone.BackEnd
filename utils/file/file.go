package file

import (
	"os"
)

func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func Read(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func Save(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
