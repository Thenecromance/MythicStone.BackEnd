package Converters

import (
	"MythicStone/v1/Converters/ClassesConverter"
	"MythicStone/v1/Converters/DungeonNameConverter"
	"MythicStone/v1/Converters/RacesConverter"
	"MythicStone/v1/Converters/ServerConverter"
	"MythicStone/v1/Converters/SpecializationConverter"
	"MythicStone/v1/utils/log"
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
