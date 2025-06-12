package sync_playerservice

import (
	"MythicStone/models/model"
	"MythicStone/modules/system/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type syncAlive struct {
	db *gorm.DB
}

func (s *syncAlive) startSync() error {
	ok, err := s.collectAliveRoleFromDB()
	if !ok {
		logger.GetLoggerByName("sync_alive").Errorf("Failed to collect alive roles from DB: %v", err)
		return err
	}

	return nil
}

func (s *syncAlive) collectAliveRoleFromDB() (success bool, err error) {

	/*
		type PrepareToSync struct {
			// player name
			Name string `json:"name" gorm:"primaryKey;index"`
			// player realm
			Server string `json:"server" gorm:"primaryKey;index"`

			BnetId int `json:"b_net_id" gorm:"index:idx_bnet_realm"` // bnet id, can be nil
			RoleId int `json:"role_id" gorm:"unique"`                // role id, can be nil

			JobsIndex int `json:"jobs_index"` // index of the job, can be nil
			models.SqlBase
		}
	*/
	prepareToSyncList := make([]model.Character, 0)
	err = s.db.
		Model(model.Character{}).
		Where("allow = 1 and level = 80"). //roles must be allowed to search and level is 80
		Where("last_login_timestamp > ", twoWeeksAgo()).
		Select("b_net_id,role_id,name,realm"). // choose what I need, to reduce the amount of data transferred
		Find(&prepareToSyncList).
		Error
	if err != nil { // If there is an error while querying the database, log it and return false
		logger.GetLoggerByName("sync_alive").Errorf("Failed to collect alive roles from DB: %v", err)
		return false, err
	}
	if len(prepareToSyncList) == 0 { // if the list is empty, log that no alive roles were found and return false
		logger.GetLoggerByName("sync_alive").Infof("No alive roles found in DB to sync.")
		return false, nil
	}

	syncList := make([]*model.PrepareToSync, 0, len(prepareToSyncList))
	for _, character := range prepareToSyncList {
		// Transform the model.Character to model.PrepareToSync
		preparedSync := TransformToSyncModle(&character)
		syncList = append(syncList, preparedSync)
	}

	s.db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "role_id"}}, // just need to check the role_id which is unique for different players
		}).
		CreateInBatches(syncList, 1000)

	return true, nil
}

func TransformToSyncModle(origin *model.Character) *model.PrepareToSync {
	// Transform the model.Character to model.PrepareToSync
	return &model.PrepareToSync{
		Name:      origin.Name,
		Server:    origin.Realm,
		BnetId:    origin.BNetId,
		RoleId:    origin.RoleId,
		JobsIndex: 0, // Assuming JobsIndex is not used in this context
	}
}
