package file

import (
	"MythicStone/global/Constants"
	"os"
)

func Exists(path string) bool {
	_, err := os.Stat(Constants.SettingFile)
	return err == nil
}

func Read(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func Save(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
