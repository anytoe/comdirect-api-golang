package comdirect

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// InMemoryTokenStore stores tokens in memory (lost on process exit)
type InMemoryTokenStore struct {
	mu    sync.RWMutex
	token *Token
}

func (s *InMemoryTokenStore) SaveToken(token *Token) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
	return nil
}

func (s *InMemoryTokenStore) LoadToken() (*Token, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.token == nil {
		return nil, fmt.Errorf("no token stored")
	}
	return s.token, nil
}

func (s *InMemoryTokenStore) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = nil
	return nil
}

// FileTokenStore stores tokens in a JSON file for persistence across restarts
type FileTokenStore struct {
	filePath string
}

// NewFileTokenStore creates a token store that persists to a file.
// If path is empty, uses ~/.comdirect/token.json
func NewFileTokenStore(path string) *FileTokenStore {
	if path == "" {
		homeDir, _ := os.UserHomeDir()
		path = filepath.Join(homeDir, ".comdirect", "token.json")
	}
	return &FileTokenStore{filePath: path}
}

func (s *FileTokenStore) SaveToken(token *Token) error {
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create token directory: %w", err)
	}

	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	if err := os.WriteFile(s.filePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write token file: %w", err)
	}

	return nil
}

func (s *FileTokenStore) LoadToken() (*Token, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no token stored")
		}
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}

	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("failed to parse token file: %w", err)
	}

	if time.Now().After(token.ExpiresAt) {
		return nil, fmt.Errorf("token expired")
	}

	return &token, nil
}

func (s *FileTokenStore) Clear() error {
	err := os.Remove(s.filePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove token file: %w", err)
	}
	return nil
}

// IsValid checks if a stored token exists and is not expired
func (s *FileTokenStore) IsValid() bool {
	token, err := s.LoadToken()
	if err != nil {
		return false
	}
	return time.Now().Before(token.ExpiresAt)
}
