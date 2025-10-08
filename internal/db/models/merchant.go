package models

import (
	"time"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Merchant struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string    `gorm:"size:255;not null"`
	Email     string    `gorm:"size:255;uniqueIndex;not null"`
	APIKey    string    `gorm:"size:255;uniqueIndex;not null"`
	WebhookURL string   `gorm:"size:512"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (m *Merchant) BeforeCreate(tx *gorm.DB) (err error) {
	m.ID = uuid.New()
	return
}