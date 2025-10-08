package models

import (
	"time"
	"github.com/google/uuid"
)

type PaymentStatus string

const (
	StatusPending  PaymentStatus = "PENDING"
	StatusSuccess  PaymentStatus = "SUCCESS"
	StatusFailed   PaymentStatus = "FAILED"
)

type Payment struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey"`
	MerchantID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	Merchant      Merchant       `gorm:"foreignKey:MerchantID"`
	Chain         string         `gorm:"size:50;not null"`
	Token         string         `gorm:"size:50;not null"`
	Amount        string         `gorm:"size:100;not null"`
	TxHash        string         `gorm:"size:100;uniqueIndex"`
	Status        PaymentStatus  `gorm:"type:varchar(20);default:'PENDING'"`
	Receiver      string         `gorm:"size:255;not null"`
	Sender        string         `gorm:"size:255"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
