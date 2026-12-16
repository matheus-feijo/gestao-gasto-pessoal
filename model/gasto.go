package model

import (
	"time"

	"gorm.io/gorm"
)

type Gasto struct {
    ID          uint           `json:"id" gorm:"primaryKey"`
    Name        string         `json:"name" gorm:"not null"`
    Value       float64        `json:"value" gorm:"not null"`
    Observation *string        `json:"observation"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}