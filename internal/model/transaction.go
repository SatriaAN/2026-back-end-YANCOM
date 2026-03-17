package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;" json:"id"`
	Type         string         `gorm:"not null" json:"type"` // "BUY" or "SELL"
	ItemID       uuid.UUID      `gorm:"type:uuid;not null" json:"item_id"`
	Item         Item           `gorm:"foreignKey:ItemID" json:"item"`
	Quantity     float64        `gorm:"not null" json:"quantity"`
	PricePerUnit float64        `gorm:"not null" json:"price_per_unit"`
	TotalPrice       float64        `gorm:"not null" json:"total_price"` // Quantity * PricePerUnit
	CounterpartyName string         `json:"counterparty_name"`           // Nama pemulung / pengepul
	Notes            string         `json:"notes"`
	CreatedAt        time.Time      `json:"created_at"` // Act as transaction date
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) (err error) {
	t.ID = uuid.New()
	return
}
