package store

import (
	"fmt"
	"gin-auth-metamask/models"
	"time"

	"gorm.io/gorm"
)

// DBNonceStore implements NonceStore using a database
type DBNonceStore struct {
	db *gorm.DB
}

// NewDBNonceStore creates a new database-backed nonce store
func NewDBNonceStore(db *gorm.DB) NonceStore {
	return &DBNonceStore{db: db}
}

// Create creates a new nonce entry
func (s *DBNonceStore) Create(address, nonce string, expiresAt time.Time) error {
	nonceModel := &models.Nonce{
		Address:   address,
		Nonce:     nonce,
		ExpiresAt: expiresAt,
	}
	if err := s.db.Create(nonceModel).Error; err != nil {
		return fmt.Errorf("failed to create nonce: %w", err)
	}
	return nil
}

// FindByAddress retrieves the latest nonce for an address
func (s *DBNonceStore) FindByAddress(address string) (*models.Nonce, error) {
	var nonce models.Nonce
	if err := s.db.Where("address = ?", address).First(&nonce).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find nonce: %w", err)
	}
	return &nonce, nil
}

// Delete deletes a nonce entry
func (s *DBNonceStore) Delete(id uint) error {
	if err := s.db.Delete(&models.Nonce{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete nonce: %w", err)
	}
	return nil
}

// DeleteByAddress deletes all nonces for an address
func (s *DBNonceStore) DeleteByAddress(address string) error {
	if err := s.db.Where("address = ?", address).Delete(&models.Nonce{}).Error; err != nil {
		return fmt.Errorf("failed to delete nonces by address: %w", err)
	}
	return nil
}

// DeleteExpired removes all expired nonce entries
func (s *DBNonceStore) DeleteExpired() error {
	if err := s.db.Where("expires_at < ?", time.Now()).Delete(&models.Nonce{}).Error; err != nil {
		return fmt.Errorf("failed to delete expired nonces: %w", err)
	}
	return nil
}
