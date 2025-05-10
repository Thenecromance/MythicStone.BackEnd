// Path: top_rating
package top_ratingservice

import (
	"MythicStone/Interface"
	playerservice "MythicStone/services/player"
	"MythicStone/services/player/model"
	"context"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	logger Interface.Logger

	/**/
	player *playerservice.Service
}

func (s *Service) onStart(ctx context.Context) error {
	for i := 0; i < 10; i++ {

		s.findAllOtherUsers(ctx, "黄色卷卷毛", "blanchard")
	}
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New(_db *gorm.DB, _logger Interface.LoggerModule, player *playerservice.Service) *Service {
	return &Service{
		db:     _db,
		logger: _logger.GetLoggerByName("TopRating"),
		player: player,
	}
}

// todo: this methods need to be moved to player service
func (s *Service) findAllOtherUsers(ctx context.Context, name string, realm string) []model.Character {
	start := time.Now()
	defer s.logger.Info(time.Since(start))
	result := make([]model.Character, 0)

	s.logger.Debugf("bid not found in cache, querying db")
	tx := s.db.
		Where(`b_net_id = (
						SELECT b_net_id
						FROM characters
						WHERE name = ? AND realm = ?
						LIMIT 1
						)
						ORDER BY rating DESC;`, name, realm).Find(&result) //3.7ms
	if tx.Error != nil {
		s.logger.Errorf("error getting other users: %v", tx.Error)
		return nil
	}

	return result
}
