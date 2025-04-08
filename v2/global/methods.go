package global

import "MythicStone/v2/Interface"

func GetModule(moduleName string) (mod Interface.IModule) {
	if Engine == nil {
		return nil
	}

	return Engine.GetModule(moduleName)
}
