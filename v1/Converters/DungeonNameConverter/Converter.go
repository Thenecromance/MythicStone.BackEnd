package DungeonNameConverter

import (
	"MythicStone/v1/model/wow/dungeonModel"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowAPI"
	"time"
)

var (
	dungeonList []dungeonModel.Dungeon
)

func Initialize() {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Infof("Class data initialized, duration: %d ms", cost.Milliseconds())
	}()

	data := wowAPI.RequestDungeonList()
	dungeonList = make([]dungeonModel.Dungeon, len(data))

	for i, v := range data {
		dungeonList[i] = v
	}

}

//
//func GetClassByID(id int) metaModel.Dungeon {
//	for _, v := range dungeonList {
//		if v.BNetID == id {
//			return v
//		}
//	}
//
//}
//
//func GetClassByName(name string) metaModel.Dungeon {
//	for _, v := range dungeonList {
//		if v.Name == name {
//			return v
//		}
//	}
//	return metaModel.Class{}
//}

func GetDungeonByID(id int) string {
	for _, v := range dungeonList {
		if v.ID == id {
			return v.Name
		}
	}
	return ""
}

func GetDungeonByName(name string) int {
	for _, v := range dungeonList {
		if v.Name == name {
			return v.ID
		}
	}
	return 0
}
