package models

import "time"

type Url struct {
	Id          uint      `gorm:"primaryKey;autoIncrement;" json:"id"`
	Url         string    `gorm:"not null" json:"url"`
	ShortCode   string    `gorm:"uniqueIndex;not null" json:"shortCode"`
	AccessCount uint      `gorm:"default:0" json:"accessCount"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
