package store

import (
	"gin-auth-metamask/models"
	"sync"
	"time"
)

// MemoryUserStore implements UserStore using in-memory storage
type MemoryUserStore struct {
	mu    sync.RWMutex
	users map[string]*models.User
}

// NewMemoryUserStore creates a new in-memory user store
func NewMemoryUserStore() UserStore {
	return &MemoryUserStore{
		users: make(map[string]*models.User),
	}
}

// FindByAddress retrieves a user by their Ethereum address
func (s *MemoryUserStore) FindByAddress(address string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[address]
	if !exists {
		return nil, nil
	}

	// Return a copy to prevent external modifications
	userCopy := *user
	return &userCopy, nil
}

// Create creates a new user
func (s *MemoryUserStore) Create(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Store a copy
	userCopy := *user
	s.users[user.EthereumAddress] = &userCopy

	return nil
}

// Update updates an existing user
func (s *MemoryUserStore) Update(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Update timestamp
	user.UpdatedAt = time.Now()

	// Store a copy
	userCopy := *user
	s.users[user.EthereumAddress] = &userCopy

	return nil
}

// Delete deletes a user by their Ethereum address
func (s *MemoryUserStore) Delete(address string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.users, address)
	return nil
}
