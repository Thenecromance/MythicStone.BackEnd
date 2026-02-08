package Interface

import (
	"context"
	"time"
)

type Storage interface {
	Save(ctx context.Context, key string, value any) error

	Get(ctx context.Context, key string, out any) error

	Delete(ctx context.Context, key string) error

	Exists(ctx context.Context, key string) (bool, error)

	//// GetDB returns the underlying database connection or client.
	//// which can be used for more complex queries or operations.
	////
	//// Returns:
	////   - any: the player character data or nil if not available.
	//GetDB() any

	// Type return the storage type.
	//
	// Returns:
	//   - any:  @see enum/storage.go for details.
	Type() int

	// IsLocalStorage checks if the storage is local.
	// @return true if the storage is local, false otherwise.
	IsLocalStorage() bool
}

// KVSupport is an interface that defines methods for key-value storage support.
// If a struct need some key-value storage support, it should implement this interface.
// for example, a struct needs to be stored in redis or memcached, it should implement this interface, to let the storage know how to handle it
type KVSupport interface {
	//Key returns the key for the storage item.
	//
	// Returns:
	//   - string: the key for the storage item.
	Key() string

	// TTL returns the time-to-live duration for the key.
	//
	// Returns:
	//   - time.Duration: the TTL for the key, or 0 if no TTL is set.
	TTL() time.Duration
}
