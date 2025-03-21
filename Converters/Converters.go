package Converters

import (
	"MythicStone/Converters/ClassesConverter"
	"MythicStone/Converters/DungeonNameConverter"
	"MythicStone/Converters/RacesConverter"
	"MythicStone/Converters/ServerConverter"
	"MythicStone/Converters/SpecializationConverter"
	"MythicStone/utils/log"
	"time"
)

func Initialize() {
	start := time.Now()
	defer func() {
		log.Info("Converters initialized, duration: ", time.Since(start))
	}()

	ClassesConverter.Initialize()
	RacesConverter.Initialize()
	ServerConverter.Initialize()
	SpecializationConverter.Initialize()
	DungeonNameConverter.Initialize()
}
