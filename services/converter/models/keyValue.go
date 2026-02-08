package models

import "time"

type KeyValue struct {
	ID   int    `json:"id" gorm:"primaryKey;unique"` // Unique identifier for the key-value pair
	Name string `json:"name" `

	CreatedAt time.Time
	UpdatedAt time.Time
}
