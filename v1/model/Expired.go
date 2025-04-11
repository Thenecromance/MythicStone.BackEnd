package model

// Timer struct for record the expired time
type Timer struct {
	Created int64 `gorm:"autoCreateTime"`
	Updated int64 `gorm:"autoUpdateTime:milli"`
}
