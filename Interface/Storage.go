package Interface

import "context"

type Storage interface {
	Save(ctx context.Context, key string, value any) error

	Get(ctx context.Context, key string, out any) error

	Delete(ctx context.Context, key string) error

	Exists(ctx context.Context, key string) (bool, error)

	// GetDB returns the underlying database connection or client.
	// which can be used for more complex queries or operations.
	//
	// Returns:
	//   - any: the player character data or nil if not available.
	GetDB() any

	// Type return the storage type.
	//
	// Returns:
	//   - any:  @see enum/storage.go for details.
	Type() int

	// IsLocalStorage checks if the storage is local.
	// @return true if the storage is local, false otherwise.
	IsLocalStorage() bool
}
