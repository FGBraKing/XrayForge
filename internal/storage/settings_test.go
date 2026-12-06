package storage

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestSettingsMissingDefaultAndRoundTrip(t *testing.T) {
	layout := NewLayout(filepath.Join(t.TempDir(), "data"))
	store := NewSettingsStore(layout)
	got, err := store.Read()
	if err != nil || got.Schema != SettingsSchema || got.XrayBinary != nil {
		t.Fatalf("default = %#v, %v", got, err)
	}
	binary := "/opt/homebrew/bin/xray"
	asset := "/assets"
	want := Settings{XrayBinary: &binary, XrayAssetDir: &asset}
	if err := store.Write(want); err != nil {
		t.Fatal(err)
	}
	got, err = store.Read()
	if err != nil || got.XrayBinary == nil || *got.XrayBinary != binary || got.XrayCertDir != nil {
		t.Fatalf("roundtrip = %#v, %v", got, err)
	}
	data, _ := os.ReadFile(layout.SettingsPath())
	if !contains(string(data), `"xray_cert_dir": null`) {
		t.Fatalf("未配置路径应显式写 null: %s", data)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(layout.SettingsPath())
		if info.Mode().Perm() != 0o600 {
			t.Errorf("settings 权限 = %o", info.Mode().Perm())
		}
	}
}

func TestSettingsCorruptRenamedAndDefault(t *testing.T) {
	layout := NewLayout(filepath.Join(t.TempDir(), "data"))
	if err := layout.Ensure(); err != nil {
		t.Fatal(err)
	}
	path := layout.SettingsPath()
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewSettingsStore(layout)
	store.SetClock(func() time.Time { return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC) })
	got, err := store.Read()
	if !errors.Is(err, ErrSettingsCorrupt) || got.XrayBinary != nil {
		t.Fatalf("got=%#v err=%v", got, err)
	}
	matches, _ := filepath.Glob(path + ".corrupt-*")
	if len(matches) != 1 {
		t.Fatalf("损坏文件未保留: %v", matches)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("原 settings 路径应已移走")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
