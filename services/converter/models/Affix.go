package models

import "time"

type ConverterAffix struct {
	Id          int    `json:"id" gorm:"primaryKey;unique"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"` // URL to the icon image

	CreatedAt time.Time
	UpdatedAt time.Time
}
