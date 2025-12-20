package store

import (
	"gin-auth-metamask/models"
	"time"
)

// UserStore defines the interface for user storage operations
type UserStore interface {
	// FindByAddress retrieves a user by their Ethereum address
	FindByAddress(address string) (*models.User, error)

	// Create creates a new user
	Create(user *models.User) error

	// Update updates an existing user
	Update(user *models.User) error

	// Delete deletes a user by their Ethereum address
	Delete(address string) error
}

// NonceStore defines the interface for nonce storage operations
type NonceStore interface {
	// Create creates a new nonce entry
	Create(address, nonce string, expiresAt time.Time) error

	// FindByAddress retrieves the latest nonce for an address
	FindByAddress(address string) (*models.Nonce, error)

	// Delete deletes a nonce entry
	Delete(id uint) error

	// DeleteByAddress deletes all nonces for an address
	DeleteByAddress(address string) error

	// DeleteExpired removes all expired nonce entries
	DeleteExpired() error
}
