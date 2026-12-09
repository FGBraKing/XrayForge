package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

const SettingsSchema = 1

// Settings 的路径使用 *string 表示 null/未配置。
type Settings struct {
	Schema       int     `json:"schema"`
	XrayBinary   *string `json:"xray_binary"`
	XrayAssetDir *string `json:"xray_asset_dir"`
	XrayCertDir  *string `json:"xray_cert_dir"`
}

func DefaultSettings() Settings {
	return Settings{Schema: SettingsSchema}
}

var ErrSettingsCorrupt = errors.New("设置文件损坏，已保留原文件并回退默认值")

type SettingsStore struct {
	layout *Layout
	now    func() time.Time
}

func NewSettingsStore(layout *Layout) *SettingsStore {
	return &SettingsStore{layout: layout, now: time.Now}
}

func (s *SettingsStore) SetClock(now func() time.Time) { s.now = now }

func (s *SettingsStore) Read() (Settings, error) {
	settings, err := ReadSettingsFile(s.layout.SettingsPath())
	if !errors.Is(err, ErrSettingsCorrupt) {
		return settings, err
	}
	backup := s.layout.SettingsPath() + ".corrupt-" + s.now().Format("20060107-150405")
	if renameErr := os.Rename(s.layout.SettingsPath(), backup); renameErr != nil {
		return DefaultSettings(), fmt.Errorf("%w；重命名失败: %v", ErrSettingsCorrupt, renameErr)
	}
	return DefaultSettings(), fmt.Errorf("%w：%s", ErrSettingsCorrupt, backup)
}

// ReadReadOnly 解析设置但不改名、不创建目录；供非交互命令使用。
func (s *SettingsStore) ReadReadOnly() (Settings, error) {
	return ReadSettingsFile(s.layout.SettingsPath())
}

// ReadSettingsFile 只读解析设置；文件不存在时返回默认值。
func ReadSettingsFile(path string) (Settings, error) {
	settings := DefaultSettings()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	if err := json.Unmarshal(data, &settings); err != nil || settings.Schema != SettingsSchema {
		return DefaultSettings(), fmt.Errorf("%w：%s", ErrSettingsCorrupt, path)
	}
	settings.Schema = SettingsSchema
	return settings, nil
}

func (s *SettingsStore) Write(settings Settings) error {
	if err := s.layout.Ensure(); err != nil {
		return err
	}
	settings.Schema = SettingsSchema
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return WriteAtomic(s.layout.SettingsPath(), data, 0o600)
}
