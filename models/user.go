package models

import (
	"time"
)

type User struct {
	EthereumAddress string    `gorm:"primaryKey;column:ethereum_address" json:"ethereum_address"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
