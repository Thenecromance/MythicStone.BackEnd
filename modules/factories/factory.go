package factory

import "MythicStone/modules/cache"

type CacheFactory struct {
	container []cache.Cache
}

func (cf *CacheFactory) GetAll() []cache.Cache {
	return cf.container
}

func (cf *CacheFactory) LoadCache(cache cache.Cache) {
	cf.container = append(cf.container, cache)
}
