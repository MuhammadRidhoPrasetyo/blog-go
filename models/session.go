package models

import "time"

type Session struct {
	ID        string    `grom:"primaryKey;size:64"`
	UserID    uint      `gorm:"no null; index"`
	User      User      `gorm:"constraint:OnDelete:CASCADE"`
	ExpiresAt time.Time `gorm:"not null;index"`
}
