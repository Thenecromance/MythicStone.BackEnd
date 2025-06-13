package playerservice

import (
	"MythicStone/global"
	"errors"
	"time"
)

func (s *Service) getFromMemory(key string, out interface{}) error {
	buf, err := s.mem.Get(key)
	if err != nil {
		return err
	}
	if buf == nil {
		return errors.New("Key not found in memory")
	}

	return s.encoding.Unmarshal(buf, out)
}

func (s *Service) setToMemory(key string, value interface{}, ttl time.Duration) error {
	buf, err := s.encoding.Marshal(value)
	if err != nil {
		return err
	}

	if err := s.mem.Set(key, buf, ttl); err != nil {
		s.logger.Error("Failed to set cache in memory", "key", key, "error", err)
		return err
	}

	return nil
}

func (s *Service) deleteFromMemory(key string) error {
	if err := s.mem.Delete(key); err != nil {
		s.logger.Error("Failed to delete cache in memory", "key", key, "error", err)
		return err
	}
	return nil
}

func (s *Service) getFromRedis(key string, out interface{}) error {
	buf, err := s.redis.Get(key)
	if err != nil {
		return err
	}
	if buf == nil {
		return errors.New("Key not found in redis")
	}

	if err := s.encoding.Unmarshal(buf, out); err != nil {
		return err
	}

	// Cache in memory for faster access next time
	if err := s.mem.Set(key, buf, 8*time.Hour); err != nil {
		s.logger.Error("Failed to set cache in memory", "key", key, "error", err)
	}

	return nil
}

func (s *Service) setToRedis(key string, value interface{}, ttl time.Duration) error {
	buf, err := s.encoding.Marshal(value)
	if err != nil {
		return err
	}

	if err := s.redis.Set(key, buf, ttl); err != nil {
		s.logger.Error("Failed to set cache in redis", "key", key, "error", err)
		return err
	}

	return nil
}

func (s *Service) deleteFromRedis(key string) error {
	if err := s.redis.Delete(key); err != nil {
		s.logger.Error("Failed to delete cache in redis", "key", key, "error", err)
		return err
	}
	return nil
}

func (s *Service) getDataByKey(key string, out interface{}) error {

	if err := s.getFromMemory(key, out); err == nil {
		return nil
	}
	if err := s.getFromRedis(key, out); err == nil {
		return s.setToMemory(key, out, global.UserCacheTime)
	}

	db := s.db.GetDB()
	if db == nil {
		return errors.New("Key not found")
	}
	db.Take(out)

	return errors.New("Key not found")
}

func (s *Service) setDataByKey(key string, value interface{}, ttl time.Duration) error {
	buf, err := s.encoding.Marshal(value)
	if err != nil {
		return err
	}

	if err := s.mem.Set(key, buf, ttl); err != nil {
		s.logger.Error("Failed to set cache in memory", "key", key, "error", err)
	}

	if err := s.redis.Set(key, buf, ttl); err != nil {
		s.logger.Error("Failed to set cache in redis", "key", key, "error", err)
	}

	if err := s.db.GetDB().Save(value).Error; err != nil {
		s.logger.Errorf("Failed to save data in database  key[%s] , error:%v ", key, err)
		return err
	}

	return nil
}

func (s *Service) deleteDataByKey(key string) error {
	if err := s.mem.Delete(key); err != nil {
		s.logger.Error("Failed to delete cache in memory", "key", key, "error", err)
	}

	if err := s.redis.Delete(key); err != nil {
		s.logger.Error("Failed to delete cache in redis", "key", key, "error", err)
	}

	return nil
}
