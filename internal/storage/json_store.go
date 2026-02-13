package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type JSONStore struct {
	path string
	mu   sync.Mutex
}

func NewJSONStore(path string) (*JSONStore, error) {
	store := &JSONStore{path: path}
	if err := store.ensureFile(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *JSONStore) ReadInto(dest any) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := s.readRawUnlocked()
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dest)
}

func (s *JSONStore) UpdateWith(modifier func([]byte) ([]byte, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := s.readRawUnlocked()
	if err != nil {
		return err
	}

	updated, err := modifier(raw)
	if err != nil {
		return err
	}

	var check any
	if err := json.Unmarshal(updated, &check); err != nil {
		return err
	}

	var pretty any
	if err := json.Unmarshal(updated, &pretty); err != nil {
		return err
	}
	formatted, err := json.MarshalIndent(pretty, "", "  ")
	if err != nil {
		return err
	}
	formatted = append(formatted, '\n')
	return os.WriteFile(s.path, formatted, 0o644)
}

func (s *JSONStore) ensureFile() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}

	if _, err := os.Stat(s.path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	empty := []any{}
	data, err := json.MarshalIndent(empty, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(s.path, data, 0o644)
}

func (s *JSONStore) readRawUnlocked() ([]byte, error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}

	if len(raw) == 0 {
		return []byte("[]"), nil
	}
	return raw, nil
}
