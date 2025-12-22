package store

import (
	"context"
	"gin-auth-metamask/models"
	"sync"
	"time"
)

// MemoryNonceStore implements NonceStore using in-memory storage
type MemoryNonceStore struct {
	mu      sync.RWMutex
	nonces  map[string]*models.Nonce // key: address
	nextID  uint
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewMemoryNonceStore creates a new in-memory nonce store
// It automatically starts a background goroutine to clean up expired nonces
func NewMemoryNonceStore() NonceStore {
	ctx, cancel := context.WithCancel(context.Background())
	store := &MemoryNonceStore{
		nonces: make(map[string]*models.Nonce),
		nextID: 1,
		ctx:    ctx,
		cancel: cancel,
	}

	// Start background cleanup goroutine
	go store.cleanupExpiredNonces()

	return store
}

// Create creates a new nonce entry
func (s *MemoryNonceStore) Create(address, nonce string, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	nonceModel := &models.Nonce{
		ID:        s.nextID,
		Address:   address,
		Nonce:     nonce,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
	s.nextID++

	s.nonces[address] = nonceModel
	return nil
}

// FindByAddress retrieves the latest nonce for an address
func (s *MemoryNonceStore) FindByAddress(address string) (*models.Nonce, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nonce, exists := s.nonces[address]
	if !exists {
		return nil, nil
	}

	// Return a copy to prevent external modifications
	nonceCopy := *nonce
	return &nonceCopy, nil
}

// Delete deletes a nonce entry by ID
func (s *MemoryNonceStore) Delete(id uint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Find and delete by ID
	for address, nonce := range s.nonces {
		if nonce.ID == id {
			delete(s.nonces, address)
			break
		}
	}

	return nil
}

// DeleteByAddress deletes all nonces for an address
func (s *MemoryNonceStore) DeleteByAddress(address string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.nonces, address)
	return nil
}

// DeleteExpired removes all expired nonce entries
func (s *MemoryNonceStore) DeleteExpired() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for address, nonce := range s.nonces {
		if now.After(nonce.ExpiresAt) {
			delete(s.nonces, address)
		}
	}

	return nil
}

// cleanupExpiredNonces runs in the background to periodically clean up expired nonces
func (s *MemoryNonceStore) cleanupExpiredNonces() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.DeleteExpired()
		}
	}
}

// Close stops the background cleanup goroutine
func (s *MemoryNonceStore) Close() {
	if s.cancel != nil {
		s.cancel()
	}
}
