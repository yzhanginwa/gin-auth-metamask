package store

import (
	"fmt"
	"gin-auth-metamask/models"

	"gorm.io/gorm"
)

// DBUserStore implements UserStore using a database
type DBUserStore struct {
	db *gorm.DB
}

// NewDBUserStore creates a new database-backed user store
func NewDBUserStore(db *gorm.DB) UserStore {
	return &DBUserStore{db: db}
}

// FindByAddress retrieves a user by their Ethereum address
func (s *DBUserStore) FindByAddress(address string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("ethereum_address = ?", address).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}
	return &user, nil
}

// Create creates a new user
func (s *DBUserStore) Create(user *models.User) error {
	if err := s.db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

// Update updates an existing user
func (s *DBUserStore) Update(user *models.User) error {
	if err := s.db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

// Delete deletes a user by their Ethereum address
func (s *DBUserStore) Delete(address string) error {
	if err := s.db.Where("ethereum_address = ?", address).Delete(&models.User{}).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}
