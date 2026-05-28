package entity

import (
	"time"
)

type Bookmark struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	URL       string    `json:"url" gorm:"not null"`
	Title     string    `json:"title" gorm:"not null"`
	UserID    uint      `json:"user_id" gorm:"not null;index"`
	Tags      []Tag     `json:"tags" gorm:"many2many:bookmark_tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
