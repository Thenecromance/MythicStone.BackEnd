package storageModule

import (
	"MythicStone/v2/models"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Module struct {
	logger *zap.SugaredLogger
	db     *gorm.DB
	redis  *redis.Client
}

func (m *Module) Migrate(objs ...interface{}) {
	for _, obj := range objs {
		if _, ok := obj.(models.DAO); ok {
			m.logger.Debug("migrating object to database")
			m.db.Model(obj)
		}
		if _, ok := obj.(models.RedisTag); ok {
			m.logger.Debug("migrating object to Redis cache")
		}
	}
	m.db.AutoMigrate(objs...)
}

func (m *Module) onStart(ctx context.Context) error {
	// This method is called when the module starts. Add any initialization logic here.
	return nil
}

func (m *Module) onStop(ctx context.Context) error {
	// This method is called when the module stops. Add any cleanup logic here.
	return nil
}

func (m *Module) Has(ctx context.Context, obj any) (bool, error) {
	if models.Is[models.RedisTag](obj) {
		cacheObj, _ := obj.(models.RedisTag)
		val, err := m.redis.Get(ctx, cacheObj.Key()).Result()
		if err == nil && val != "" {
			m.logger.Debug("object found in Redis cache")
			return true, nil
		} else if !errors.Is(err, redis.Nil) {
			m.logger.Errorf("error checking Redis cache: %v", err)
		}
	}

	if models.Is[models.DAO](obj) {
		daoObj, _ := obj.(models.DAO)
		exists := daoObj.Exists(ctx, m.db)

		return exists, nil
	}

	return false, nil
}

func (m *Module) Store(ctx context.Context, obj any) error {

	if models.Is[models.DAO](obj) {
		m.logger.Debug("storing object in database")
		// Store in database
		cl, _ := obj.(models.DAO)
		if err := cl.Store(ctx, m.db); err != nil {
			m.logger.Errorf("failed to store object: %v", err)
		}
	}

	if models.Is[models.RedisTag](obj) {

		redisCache, _ := obj.(models.RedisTag)
		m.logger.Debug("storing object in Redis cache")
		// Cache in Redis
		data, err := json.Marshal(obj)
		if err != nil {
			m.logger.Errorf("failed to serialize object for Redis: %v", err)
			return err
		}
		if err = m.redis.HSet(ctx, redisCache.Key(), data, 4*time.Hour).Err(); err != nil {
			m.logger.Errorf("failed to cache object in Redis: %v", err)
		}
	}

	m.logger.Info("object stored successfully")
	return nil
}

func (m *Module) Delete(ctx context.Context, obj any) error {
	if models.Is[models.RedisTag](obj) {
		cacheObj, _ := obj.(models.RedisTag)
		if err := m.redis.Del(ctx, cacheObj.Key()).Err(); err != nil {
			m.logger.Errorf("failed to remove object from Redis cache: %v", err)
		}
	}

	if models.Is[models.DAO](obj) {
		daoObj, _ := obj.(models.DAO)
		if err := daoObj.Delete(ctx, m.db); err != nil {
			m.logger.Errorf("failed to delete object from database: %v", err)
			return err
		}
	}

	m.logger.Info("object deleted successfully")
	return nil
}

func (m *Module) Update(ctx context.Context, obj any) error {
	if models.Is[models.DAO](obj) {
		daoObj, _ := obj.(models.DAO)
		if err := daoObj.Update(ctx, m.db); err != nil {
			m.logger.Errorf("failed to update object in database: %v", err)
			return err
		}
	}

	if models.Is[models.RedisTag](obj) {
		cacheObj, _ := obj.(models.RedisTag)
		data, err := json.Marshal(obj)
		if err != nil {
			m.logger.Errorf("failed to serialize object for Redis: %v", err)
			return err
		}
		if err := m.redis.Set(ctx, cacheObj.Key(), data, 4*time.Hour).Err(); err != nil {
			m.logger.Errorf("failed to update object in Redis cache: %v", err)
		}
	}

	m.logger.Info("object updated successfully")
	return nil
}

func (m *Module) Get(ctx context.Context, obj any) error {
	if models.Is[models.RedisTag](obj) {
		cacheObj, _ := obj.(models.RedisTag)
		val, err := m.redis.Get(ctx, cacheObj.Key()).Result()
		if err == nil && val != "" {
			if err := json.Unmarshal([]byte(val), obj); err != nil {
				m.logger.Errorf("failed to deserialize object from Redis: %v", err)
				return err
			}
			m.logger.Info("object retrieved from Redis cache")
			return nil
		} else if !errors.Is(err, redis.Nil) {
			m.logger.Infof("error checking Redis cache: %v", err)
		}
	}

	if models.Is[models.DAO](obj) {
		daoObj, _ := obj.(models.DAO)
		if err := daoObj.Get(ctx, m.db); err != nil {
			m.logger.Errorf("failed to retrieve object from database: %v", err)
			return err
		}
	}

	if models.Is[models.RedisTag](obj) {
		cacheObj, _ := obj.(models.RedisTag)
		data, err := json.Marshal(obj)
		if err != nil {
			m.logger.Errorf("failed to serialize object for Redis: %v", err)
			return err
		}
		if err := m.redis.Set(ctx, cacheObj.Key(), data, 4*time.Hour).Err(); err != nil {
			m.logger.Errorf("failed to cache object in Redis: %v", err)
		}
	}

	m.logger.Info("object retrieved successfully")
	return nil
}

// generateRedisKey generates a Redis key for the given object.
// You can customize this function to suit your key generation logic.
func generateRedisKey(obj models.RedisTag) string {
	return obj.Key()
}
