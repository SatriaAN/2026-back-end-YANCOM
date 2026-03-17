package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Item struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	Category  string         `gorm:"not null" json:"category"` // "Mentahan" or "Hasil Ekstrak"
	Unit      string         `gorm:"not null" json:"unit"`     // "Pcs", "Kg", "Gram"
	Quantity  float64        `gorm:"default:0" json:"current_quantity"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (i *Item) BeforeCreate(tx *gorm.DB) (err error) {
	i.ID = uuid.New()
	return
}
