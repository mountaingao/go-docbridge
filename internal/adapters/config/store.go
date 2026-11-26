// Package config 将用户设置（上次保存目录等）持久化到本地配置文件。
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"docbridge/internal/ports"
)

// Store 实现 ports.SettingsStore。
type Store struct {
	path string
	mu   sync.Mutex
}

// NewStore 在系统配置目录（如 %AppData%\DocBridge）下创建存储。
func NewStore() *Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return NewStoreAt(filepath.Join(dir, "DocBridge", "config.json"))
}

// NewStoreAt 在指定路径创建存储，便于测试与自定义部署。
func NewStoreAt(path string) *Store {
	return &Store{path: path}
}

// Load 读取设置；文件不存在或损坏时返回零值而不报错。
func (s *Store) Load() ports.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()

	var settings ports.Settings
	data, err := os.ReadFile(s.path)
	if err != nil {
		return settings
	}
	_ = json.Unmarshal(data, &settings)
	return settings
}

// Save 以原子方式写入设置。
func (s *Store) Save(settings ports.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
