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
		if _, ok := obj.(models.SqlTag); ok {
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

	cacheObj := obj.(models.RedisTag)
	if cacheObj != nil {
		val, err := m.redis.Get(ctx, cacheObj.Key()).Result()
		if err == nil && val != "" {
			m.logger.Debug("object found in Redis cache")
			return true, nil
		} else if !errors.Is(err, redis.Nil) {
			m.logger.Errorf("error checking Redis cache: %v", err)
		}
	}

	// Fallback to database
	if _, ok := obj.(models.SqlTag); ok {
		result := obj
		tx := m.db.Find(result, obj)
		if err := tx.Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				m.logger.Info("object not found in database")
				return false, nil
			}
			m.logger.Errorf("error checking object existence in database: %v", err)
			return false, err
		}
		if tx.RowsAffected != 1 {
			m.logger.Info("object not found in database")
			return false, nil
		}
		m.logger.Info(result)
	}

	m.logger.Debug("object exists")
	return true, nil
}

func (m *Module) Store(ctx context.Context, obj any) error {

	if _, ok := obj.(models.SqlTag); ok {
		m.logger.Debug("storing object in database")
		// Store in database
		if cl, ok := obj.(models.SQLAdvanced); ok {
			if err := m.db.Clauses(cl.Conflict()).Create(obj).Error; err != nil {
				m.logger.Errorf("failed to store object: %v", err)
				return err
			}
		} else {
			if err := m.db.Create(obj).Error; err != nil {
				m.logger.Errorf("failed to store object: %v", err)
				return err
			}
		}
	}

	if redisCache, ok := obj.(models.RedisTag); ok {
		m.logger.Debug("storing object in Redis cache")
		// Cache in Redis
		key := generateRedisKey(redisCache)
		data, err := json.Marshal(obj)
		if err != nil {
			m.logger.Errorf("failed to serialize object for Redis: %v", err)
			return err
		}
		if err := m.redis.HSet(ctx, key, data, 4*time.Hour).Err(); err != nil {
			m.logger.Errorf("failed to cache object in Redis: %v", err)
		}
	}

	m.logger.Info("object stored successfully")
	return nil
}

func (m *Module) Delete(ctx context.Context, obj any) error {
	// Remove from Redis cache
	cacheObj := obj.(models.RedisTag)
	if cacheObj != nil {
		if err := m.redis.Del(ctx, cacheObj.Key()).Err(); err != nil {
			m.logger.Errorf("failed to remove object from Redis cache: %v", err)
		}
	}

	// Delete from database
	if _, ok := obj.(models.SqlTag); ok {
		if err := m.db.Delete(obj).Error; err != nil {
			m.logger.Errorf("failed to delete object: %v", err)
			return err
		}
	}

	m.logger.Info("object deleted successfully")
	return nil
}

func (m *Module) Update(ctx context.Context, obj any) error {
	// Update in database
	if _, ok := obj.(models.SqlTag); ok {
		if err := m.db.Save(obj).Error; err != nil {
			m.logger.Errorf("failed to update object: %v", err)
			return err
		}
	}

	// Update Redis cache

	if cacheObj, ok := obj.(models.RedisTag); ok {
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
	// Check Redis cache first
	cacheObj, ok := obj.(models.RedisTag)
	if ok {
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

	// Fallback to database
	if _, ok := obj.(models.SqlTag); ok {
		if err := m.db.First(obj).Error; err != nil {
			m.logger.Errorf("failed to get object: %v", err)
			return err
		}
	}

	// Cache in Redis
	if ok {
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
