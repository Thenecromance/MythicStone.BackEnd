package storage

import (
	"MythicStone/Interface"
	"MythicStone/modules/cache"
	"MythicStone/modules/cache/compressor"
	"MythicStone/modules/database"
	"context"
	"errors"
	"math/rand"
	"time"
)

type UnifiedStorage struct {
	logger      Interface.Logger
	cache       []cache.Cache
	persistence database.Persistence

	encoding compressor.Compressor
	// queue       Queue
}

func (u *UnifiedStorage) ensureContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func (u *UnifiedStorage) FlushCache(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	buf, err := u.encoding.Marshal(value)
	if err != nil {
		return err
	}
	// local storage
	for _, c := range u.cache {
		if c == nil {
			continue
		}
		if err := c.Set(key, buf, u.randomDuration(ttl)); err != nil {
			return err
		}
	}

	return nil
}

// BatchGet implements Storage.
func (u *UnifiedStorage) BatchGet(ctx context.Context, keys []string) (map[string][]byte, error) {
	result := make(map[string][]byte, len(keys))
	if len(keys) == 0 {
		return result, nil
	}
	missing := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		if key == "" {
			continue
		}
		missing[key] = struct{}{}
	}
	for _, c := range u.cache {
		if c == nil || len(missing) == 0 {
			continue
		}
		missingKeys := make([]string, 0, len(missing))
		for key := range missing {
			missingKeys = append(missingKeys, key)
		}
		items, err := c.MGet(missingKeys...)
		if err != nil {
			u.logger.Warnf("%s cache MGet error: %v", c.Type(), err)
			continue
		}
		for key, value := range items {
			if value == nil {
				continue
			}
			result[key] = value
			delete(missing, key)
		}
	}
	if len(missing) == 0 {
		return result, nil
	}
	if u.persistence == nil {
		return result, errors.New("persistence is not configured for batch get")
	}
	missingKeys := make([]string, 0, len(missing))
	for key := range missing {
		missingKeys = append(missingKeys, key)
	}
	items, err := u.persistence.BatchGet(u.ensureContext(ctx), missingKeys)
	if err != nil {
		return result, err
	}
	for key, value := range items {
		if value == nil {
			continue
		}
		result[key] = value
	}
	return result, nil
}

// BatchSet implements Storage.
func (u *UnifiedStorage) BatchSet(ctx context.Context, items []any, ttl time.Duration) error {
	persistCtx := u.ensureContext(ctx)
	mapItems := make(map[string][]byte, len(items))
	for _, item := range items {
		if kv, ok := item.(Interface.KVSupport); ok {
			buf, err := u.encoding.Marshal(item)
			if err != nil {
				u.logger.Errorf("marshal error: %v", err)
				return err
			}
			mapItems[kv.Key()] = buf
		}
	}
	for _, c := range u.cache {
		if c == nil {
			continue
		}
		if err := c.MSet(mapItems, u.randomDuration(ttl)); err != nil {
			u.logger.Errorf("%s cache MSet error: %v", c.Type(), err)
			continue // try next cache
		}
	}
	if u.persistence != nil {
		if err := u.persistence.BatchSet(persistCtx, items); err != nil {
			u.logger.Errorf("persistence batch set error: %v", err)
			return err
		}
	}
	return nil
}

func (u *UnifiedStorage) randomDuration(ttl time.Duration) time.Duration {

	// random duration between 0 and ttl
	newTTL := float64(ttl) * (1 + rand.Float64())
	return time.Duration(newTTL)
}

// Delete implements Storage.
func (u *UnifiedStorage) Delete(ctx context.Context, keys ...string) error {
	for _, c := range u.cache {
		if c == nil {
			continue
		}
		for _, key := range keys {
			if err := c.Delete(key); err != nil {
				u.logger.Warnf("cache delete error: %v", err)
				return err
			}
		}
	}
	return nil
}

// Get implements Storage.
func (u *UnifiedStorage) Get(ctx context.Context, key string, out interface{}) error {
	persistCtx := u.ensureContext(ctx)
	// load from cache
	u.logger.Debugf("trying to get %s from cache", key)
	for _, c := range u.cache {
		if c == nil {
			continue
		}
		buf, err := c.Get(key) // try to get from cache
		if err != nil {
			//u.logger.Errorf("%s cache error: %v", c.Type(), err)
			continue
		}
		if buf == nil {
			//u.logger.Debugf("key %s not found in cache %s", key, c.Type())
			continue // not found in this cache
		}

		if err = u.encoding.Unmarshal(buf, out); err != nil {
			u.logger.Error("unmarshal error:", err) // wrong type or data, need to request persistence
			break                                   // stop trying other caches
		}
		u.logger.Debugf("found %s in cache, no more need to request persistence", key)
		return nil // found
	}

	// load from sql
	u.logger.Debugf("trying to get %s from persistence", key)
	if u.persistence != nil {
		return u.persistence.Get(persistCtx, out)
	}
	return nil
}

// Set implements Storage.
func (u *UnifiedStorage) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	persistCtx := u.ensureContext(ctx)
	buf, err := u.encoding.Marshal(value)
	if err != nil {
		return err
	}
	// local storage
	for _, c := range u.cache {
		if c == nil {
			continue
		}
		if err = c.Set(key, buf, u.randomDuration(ttl)); err != nil {
			return err
		}
	}

	if u.persistence != nil {
		if err = u.persistence.Save(persistCtx, value); err != nil {
			u.logger.Errorf("persistence save error: %v", err)
			return err
		}
	}

	return nil
}

func (u *UnifiedStorage) Migrate(obj interface{}) error {
	return u.persistence.Migrate(obj)
}

func (u *UnifiedStorage) GetDB() any {
	return u.persistence.GetDB()
}

func removeNilPtr(s []cache.Cache) []cache.Cache {
	// Remove nil pointers from the slice
	var result []cache.Cache
	for _, c := range s {
		if c != nil {
			result = append(result, c)
		}
	}
	return result
}

func New(
	logger Interface.Logger,
	compress compressor.Compressor,
	cacheProviders []cache.Cache,
	persi database.Persistence,
) Storage {
	logger.Info("storage module is loaded")
	if compress == nil {
		logger.Info("no compressor is set, using default MsgPackCompressor")
		compress = compressor.MsgPackCompressor{}
	}
	for i, c := range cacheProviders {
		logger.Infof("cache %d: %s", i, c.Type())
	}
	s := &UnifiedStorage{
		logger:      logger,
		cache:       make([]cache.Cache, 2),
		encoding:    compress,
		persistence: persi,
	}

	for _, cc := range cacheProviders {
		if cc == nil {
			continue
		}
		s.cache[cc.Index()] = cc // cache sequence just let the config file to control it
	}
	//resize cache , to transform [nil, nil, memory , nil, redis] to [memory, redis]
	s.cache = removeNilPtr(s.cache)
	return s
}
