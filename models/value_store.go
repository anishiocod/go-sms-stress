package models

import "time"

type ValueStore struct {
    ID        uint      `gorm:"primaryKey"`
    Value     string    `gorm:"type:text;not null"`
    CreatedAt time.Time `gorm:"autoCreateTime"`
}
