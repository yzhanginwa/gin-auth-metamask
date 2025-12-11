package models

import (
	"time"
)

type Nonce struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Address   string    `gorm:"index;not null" json:"address"`
	Nonce     string    `gorm:"not null" json:"nonce"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Nonce) TableName() string {
	return "nonces"
}
