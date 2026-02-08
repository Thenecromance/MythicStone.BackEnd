package sync_playerservice

import (
	"MythicStone/models/model"
	"time"
)

// twoWeeksAgo returns the Unix timestamp in milliseconds for the time exactly two weeks ago from now.
func twoWeeksAgo() int64 {
	return time.Now().AddDate(0, 0, -14).UnixMilli() // 14 days ago
}

func transformToSyncModelList(originList []model.Character) []*model.PrepareToSync {
	// Transform a list of model.Character to a list of model.PrepareToSync
	syncList := make([]*model.PrepareToSync, 0, len(originList))
	for _, origin := range originList {
		preparedSync := transformToSyncModel(&origin)
		syncList = append(syncList, preparedSync)
	}
	return syncList
}

func transformToSyncModel(origin *model.Character) *model.PrepareToSync {
	// Transform the model.Character to model.PrepareToSync
	return &model.PrepareToSync{
		Name:   origin.Name,
		Server: origin.Realm,
		//BnetId:    origin.BNetId,
		RoleId:    origin.RoleId,
		JobsIndex: 0, // Assuming JobsIndex is not used in this context
	}
}
