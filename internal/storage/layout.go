package storage

import (
	"os"
	"path/filepath"
)

// DataDir 解析应用数据目录：所有平台统一使用 ~/.xrayforge。
func DataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".xrayforge"), nil
}

// Layout 管理配置、元数据、回收站与设置文件的位置。
type Layout struct {
	Root string
}

func NewLayout(root string) *Layout {
	return &Layout{Root: root}
}

func (l *Layout) ConfigsDir() string { return filepath.Join(l.Root, "configs") }
func (l *Layout) TrashDir() string   { return filepath.Join(l.Root, "trash") }
func (l *Layout) LogsDir() string    { return filepath.Join(l.Root, "logs") }
func (l *Layout) SettingsPath() string {
	return filepath.Join(l.Root, "settings.json")
}

func (l *Layout) Ensure() error {
	for _, dir := range []string{l.Root, l.ConfigsDir(), l.TrashDir(), l.LogsDir()} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		if err := os.Chmod(dir, 0o700); err != nil {
			return err
		}
	}
	return nil
}

func (l *Layout) ConfigPath(id string) string {
	return filepath.Join(l.ConfigsDir(), id+".json")
}

func (l *Layout) MetaPath(id string) string {
	return filepath.Join(l.ConfigsDir(), id+".meta.json")
}
