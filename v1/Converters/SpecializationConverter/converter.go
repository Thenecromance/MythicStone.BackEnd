package SpecializationConverter

import (
	"MythicStone/v1/model/wow/metaModel"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowAPI"
	"time"
)

var (
	specList []metaModel.Specialization
)

func Initialize() {
	start := time.Now()
	defer func() {
		cost := time.Since(start)
		log.Infof("Specialization data initialized, duration: %d ms", cost.Milliseconds())
	}()

	data := wowAPI.RequestPlayableSpecializationsIndex()
	specList = make([]metaModel.Specialization, len(data))

	for i, v := range data {
		specList[i] = v
	}
}

func ByID(id int) metaModel.Specialization {
	for _, v := range specList {
		if v.SpecializationId == id {
			return v
		}
	}
	return metaModel.Specialization{}
}

func ByName(name string) metaModel.Specialization {
	for _, v := range specList {
		if v.Name == name {
			return v
		}
	}
	return metaModel.Specialization{}
}
func Debug() []metaModel.Specialization {
	return specList
}
