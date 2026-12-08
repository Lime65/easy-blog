package model

import "time"

type Post struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"size:200;not null"`
	Slug        string `gorm:"size:200;uniqueIndex;not null"`
	Summary     string `gorm:"size:500"`
	Content     string `gorm:"type:text"`
	Status      string `gorm:"size:20;index;not null;default:draft"`
	Tags        string `gorm:"size:200"`
	PublishedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)
