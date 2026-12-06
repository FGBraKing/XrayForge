package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteAtomicReplacesAndLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "configs", "a.json")
	if err := WriteAtomic(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(target, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	if string(data) != "new" {
		t.Fatalf("data = %q", data)
	}
	entries, _ := os.ReadDir(filepath.Dir(target))
	for _, e := range entries {
		if matched, _ := filepath.Match(".xrayforge-*.tmp", e.Name()); matched {
			t.Errorf("残留临时文件 %s", e.Name())
		}
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(target)
		if info.Mode().Perm() != 0o600 {
			t.Errorf("文件权限 = %o", info.Mode().Perm())
		}
	}
}

func TestConfigStoreRoundTripAndMissing(t *testing.T) {
	layout := NewLayout(filepath.Join(t.TempDir(), "data"))
	store := NewConfigStore(layout)
	id, err := NewID()
	if err != nil || len(id) != 12 {
		t.Fatalf("NewID = %q, %v", id, err)
	}
	if err := store.Save(id, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load(id)
	if err != nil || string(got) != "{}" {
		t.Fatalf("Load = %q, %v", got, err)
	}
	if _, err := store.Load("000000000000"); err != ErrNotFound {
		t.Fatalf("missing err = %v", err)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(layout.Root)
		if info.Mode().Perm() != 0o700 {
			t.Errorf("数据目录权限 = %o", info.Mode().Perm())
		}
	}
}

func TestDataDirLinuxUsesXDG(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("仅 Linux 验证 XDG_DATA_HOME")
	}
	t.Setenv("XDG_DATA_HOME", "/tmp/xdg-test")
	dir, err := DataDir()
	if err != nil || dir != "/tmp/xdg-test/xrayforge" {
		t.Fatalf("DataDir = %q, %v", dir, err)
	}
}
