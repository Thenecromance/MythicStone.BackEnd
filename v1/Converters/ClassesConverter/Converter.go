package ClassesConverter

import (
	"MythicStone/v1/model/wow/metaModel"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowAPI"
	"time"
)

var (
	classList []metaModel.Class
)

func Initialize() {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Infof("Class data initialized, duration: %d ms", cost.Milliseconds())
	}()

	data := wowAPI.RequestPlayableClassesIndex()
	classList = make([]metaModel.Class, len(data))

	for i, v := range data {
		classList[i] = v
	}

}

func GetClassByID(id int) metaModel.Class {
	for _, v := range classList {
		if v.ID == id {
			return v
		}
	}
	return metaModel.Class{}
}

func GetClassByName(name string) metaModel.Class {
	for _, v := range classList {
		if v.Name == name {
			return v
		}
	}
	return metaModel.Class{}
}
