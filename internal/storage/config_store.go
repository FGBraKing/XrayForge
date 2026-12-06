package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
)

var ErrNotFound = errors.New("配置不存在")

// ConfigStore 是 M0.5 的最小配置内容存储：只负责 <id>.json。
type ConfigStore struct {
	layout *Layout
}

func NewConfigStore(layout *Layout) *ConfigStore {
	return &ConfigStore{layout: layout}
}

func (s *ConfigStore) Save(id string, data []byte) error {
	if err := s.layout.Ensure(); err != nil {
		return err
	}
	return WriteAtomic(s.layout.ConfigPath(id), data, 0o600)
}

func (s *ConfigStore) Load(id string) ([]byte, error) {
	data, err := os.ReadFile(s.layout.ConfigPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return data, err
}

func NewID() (string, error) {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
