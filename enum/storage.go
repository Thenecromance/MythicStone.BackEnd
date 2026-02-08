package enum

const (
	StorageDatabase = iota // database storage
	StorageRedis           // redis storage
	StorageMemory          // memory storage
)

func StorageTypeToString(storageType int) string {
	switch storageType {
	case StorageDatabase:
		return "database"
	case StorageRedis:
		return "redis"
	case StorageMemory:
		return "memory"
	default:
		return "unknown"
	}
}
