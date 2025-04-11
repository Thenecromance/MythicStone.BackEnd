package SimcConverter

import "MythicStone/v1/model/wow/gameModel"

func SpecializationConvertToCN(specialization *gameModel.SpecializationsCN) *gameModel.Specialization {
	result := &gameModel.Specialization{}

	return result
}

func convertSpecialization(cn *gameModel.SpecializationsCN, patched *gameModel.Specialization) {
	patched.Specializations = make([]gameModel.SpecializationItem, len(cn.Specializations))
	for i, v := range cn.Specializations {
		patched.Specializations[i].Specialization.Name = v.Loadouts[0].SelectedClassTalentTree.Name
		patched.Specializations[i].Specialization.Id = v.Loadouts[0].SelectedClassTalentTree.Id
	}
}

func patchedLoadOuts(cn *gameModel.SpecializationsCN, patched *gameModel.SpecializationItem) {
	//patched.Loadouts = make([]gameModel.Loadout, len(cn.Specializations))
}
