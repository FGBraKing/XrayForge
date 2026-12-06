package storage

import (
	"os"
	"path/filepath"
	"runtime"
)

// DataDir 解析应用数据目录：macOS 用 UserConfigDir，Linux 用 XDG_DATA_HOME。
func DataDir() (string, error) {
	if runtime.GOOS == "linux" {
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			return filepath.Join(xdg, "xrayforge"), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".local", "share", "xrayforge"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "XrayForge"), nil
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
func (l *Layout) SettingsPath() string {
	return filepath.Join(l.Root, "settings.json")
}

func (l *Layout) Ensure() error {
	for _, dir := range []string{l.Root, l.ConfigsDir(), l.TrashDir()} {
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
