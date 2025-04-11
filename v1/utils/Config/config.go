package Config

import (
	"MythicStone/v1/global"
	"MythicStone/v1/global/Constants"
	"MythicStone/v1/utils/file"
	"MythicStone/v1/utils/log"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
)

func Initialize() error {

	defer func() {
		err := save()
		if err != nil {
			log.Error(err)
		}
	}()

	if !file.Exists(Constants.SettingFile) {
		fmt.Print("not found setting files , use default config instead")
		global.Setting = global.DefaultSetting()
		return nil
	}

	if err := readConfigFromFile(Constants.SettingFile); err != nil {
		return err
	}

	return nil
}

func readConfigFromFile(filePath string) error {

	bytes, err := file.Read(filePath)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(bytes, &global.Setting)
}

func save() error {
	bytes, err := yaml.Marshal(global.Setting)
	if err != nil {
		return err
	}
	return os.WriteFile(Constants.SettingFile, bytes, 0644)
}
