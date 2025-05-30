package model

type Blog struct {
	ID      int    `json:"id" gorm:"primaryKey"`
	Title   string `json:"title"`
	Tag     string `json:"tag"`
	Content string `json:"content"`
}
