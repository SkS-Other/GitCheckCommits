package keyring

import (
	"errors"
	"fmt"
	"sync"

	gokeyring "github.com/zalando/go-keyring"
)

const serviceName = "GitCheckCommits"

// ErrNotFound is returned when no token exists for the given repository ID.
var ErrNotFound = errors.New("token not found")

// TokenStore defines persistence operations for repository access tokens.
type TokenStore interface {
	Set(repoID int64, token string) error
	Get(repoID int64) (string, error)
	Delete(repoID int64) error
}

// KeyTokenStore extends keyring storage with arbitrary string keys.
type KeyTokenStore interface {
	SetKey(key, token string) error
	GetKey(key string) (string, error)
	DeleteKey(key string) error
}

// OSStore stores repository tokens in the operating system keyring.
type OSStore struct{}

// NewOSStore creates a new OS-backed TokenStore.
func NewOSStore() *OSStore { return &OSStore{} }

func keyForRepo(repoID int64) string {
	return fmt.Sprintf("repo:%d", repoID)
}

// Set saves a repository token in the OS keyring.
func (s *OSStore) Set(repoID int64, token string) error {
	return gokeyring.Set(serviceName, keyForRepo(repoID), token)
}

// Get retrieves a repository token from the OS keyring, returning ErrNotFound if absent.
func (s *OSStore) Get(repoID int64) (string, error) {
	v, err := gokeyring.Get(serviceName, keyForRepo(repoID))
	if errors.Is(err, gokeyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return v, err
}

// Delete removes a repository token from the OS keyring.
func (s *OSStore) Delete(repoID int64) error {
	err := gokeyring.Delete(serviceName, keyForRepo(repoID))
	if errors.Is(err, gokeyring.ErrNotFound) {
		return nil
	}
	return err
}

// SetKey saves a token under an arbitrary key in the OS keyring.
func (s *OSStore) SetKey(key, token string) error {
	return gokeyring.Set(serviceName, key, token)
}

// GetKey retrieves a token by key from the OS keyring, returning ErrNotFound if absent.
func (s *OSStore) GetKey(key string) (string, error) {
	v, err := gokeyring.Get(serviceName, key)
	if errors.Is(err, gokeyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return v, err
}

// DeleteKey removes a token by key from the OS keyring.
func (s *OSStore) DeleteKey(key string) error {
	err := gokeyring.Delete(serviceName, key)
	if errors.Is(err, gokeyring.ErrNotFound) {
		return nil
	}
	return err
}

// MemoryStore is an in-memory TokenStore primarily intended for testing.
type MemoryStore struct {
	mu     sync.RWMutex
	tokens map[int64]string
	byKey  map[string]string
}

// NewMemoryStore creates a new in-memory TokenStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tokens: make(map[int64]string),
		byKey:  make(map[string]string),
	}
}

// Set stores a token in memory for the given repository ID.
func (m *MemoryStore) Set(repoID int64, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[repoID] = token
	return nil
}

// Get retrieves a token from memory, returning ErrNotFound if absent.
func (m *MemoryStore) Get(repoID int64) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.tokens[repoID]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// Delete removes a token from memory.
func (m *MemoryStore) Delete(repoID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.tokens, repoID)
	return nil
}

// SetKey stores a token in memory under an arbitrary key.
func (m *MemoryStore) SetKey(key, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.byKey == nil {
		m.byKey = make(map[string]string)
	}
	m.byKey[key] = token
	return nil
}

// GetKey retrieves a token by key from memory, returning ErrNotFound if absent.
func (m *MemoryStore) GetKey(key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.byKey[key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

// DeleteKey removes a token by key from memory.
func (m *MemoryStore) DeleteKey(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byKey, key)
	return nil
}
