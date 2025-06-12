package sync_playerservice

import (
	"MythicStone/models/model"
	"MythicStone/modules/system/logger"
	"context"
	"gorm.io/gorm"
)

type syncAlive struct {
	db       *gorm.DB
	syncList []*model.PrepareToSync
}

func (s *syncAlive) prepare(ctx context.Context) error {
	logger := logger.GetLoggerByName("sync_alive")
	// check context is not cancelled
	if ctx.Err() != nil {
		logger.Errorf("Context is cancelled: %v", ctx.Err())
		return ctx.Err()
	}

	logger.Infof("Preparing to collect alive roles from DB...")
	ok, err := s.collectAliveRoleFromDB()
	if !ok {
		logger.Errorf("Failed to collect alive roles from DB: %v", err)
		return err
	}
	logger.Infof("Successfully collected alive roles from DB, starting to sync...")

	return nil
}

func (s *syncAlive) collectAliveRoleFromDB() (success bool, err error) {
	prepareToSyncList := make([]model.Character, 0)
	err = s.db.
		Model(model.Character{}).
		Where("allow = 1 and level = 80"). //roles must be allowed to search and level is 80
		Where("last_login_timestamp > ?", twoWeeksAgo()).
		Order("rating desc"). // order by rating, so the best roles will be at the top
		Select("role_id,name,realm"). // choose what I need, to reduce the amount of data transferred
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
	logger.GetLoggerByName("sync_alive").Infof("Found %d alive roles in DB to sync.", len(prepareToSyncList))
	// transform the model.Character to model.PrepareToSync
	s.syncList = transformToSyncModelList(prepareToSyncList)

	/*err = s.db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "role_id"}}, // just need to check the role_id which is unique for different players
		}).
		CreateInBatches(syncList, 1000).Error
	if err != nil { // If there is an error while inserting the data, log it and return false
		logger.GetLoggerByName("sync_alive").Errorf("Failed to insert alive roles into sync table: %v", err)
		return false, err
	}

	logger.GetLoggerByName("sync_alive").Infof("Successfully inserted %d alive roles into sync table.", len(syncList))*/
	return true, nil
}

func (s *syncAlive) getSyncList(ctx context.Context) ([]*model.PrepareToSync, error) {
	return s.syncList, nil
	l := logger.GetLoggerByName("sync_alive")

	l.Infof("Getting sync list from DB...")
	syncList := make([]*model.PrepareToSync, 0)
	err := s.db.
		Model(&model.PrepareToSync{}).
		Find(&syncList).
		Error
	if err != nil {
		l.Errorf("Failed to get sync list: %v", err)
		return nil, err
	}
	l.Infof("Successfully retrieved %d items from sync list.", len(syncList))
	return syncList, nil
}

func newSyncAlive(db *gorm.DB) syncMethods {
	return &syncAlive{
		db: db,
	}
}
