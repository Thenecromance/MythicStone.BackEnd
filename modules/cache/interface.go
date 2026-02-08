package cache

import (
	"time"
)

// Cache interface defines the methods for a cache system.
type Cache interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte, ttl time.Duration) error
	Delete(keys string) error
	MGet(keys ...string) (map[string][]byte, error)
	MSet(items map[string][]byte, ttl time.Duration) error
	Type() string
	Index() int // decide the load sequence
}
