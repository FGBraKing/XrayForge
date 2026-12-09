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

func TestWriteAtomicRenameFailureLeavesTargetIntact(t *testing.T) {
	dir := t.TempDir()
	// 目标是已存在的目录：os.Rename 文件到目录必然失败，可确定性注入失败。
	target := filepath.Join(dir, "config.json")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(keep, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := WriteAtomic(target, []byte("new"), 0o600); err == nil {
		t.Fatal("rename 到已存在的目录应失败")
	}
	data, err := os.ReadFile(keep)
	if err != nil || string(data) != "original" {
		t.Fatalf("原文件被改动: data=%q err=%v", data, err)
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		t.Fatalf("目标目录被破坏: info=%v err=%v", info, err)
	}
	assertNoAtomicTemp(t, dir)
}

func TestWriteAtomicMkdirFailureLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(blocker, "config.json")
	if err := WriteAtomic(target, []byte("new"), 0o600); err == nil {
		t.Fatal("父路径是文件时创建目录应失败")
	}
	data, err := os.ReadFile(blocker)
	if err != nil || string(data) != "keep" {
		t.Fatalf("原文件被改动: data=%q err=%v", data, err)
	}
	assertNoAtomicTemp(t, dir)
}

func assertNoAtomicTemp(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if matched, _ := filepath.Match(".xrayforge-*.tmp", e.Name()); matched {
			t.Errorf("残留临时文件 %s", e.Name())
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
		for _, dir := range []string{layout.Root, layout.ConfigsDir(), layout.TrashDir(), layout.LogsDir()} {
			info, err := os.Stat(dir)
			if err != nil {
				t.Fatalf("读取目录 %s: %v", dir, err)
			}
			if info.Mode().Perm() != 0o700 {
				t.Errorf("%s 权限 = %o，期望 700", dir, info.Mode().Perm())
			}
		}
	}
}

func TestDataDirUsesHomeDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "should-be-ignored"))
	dir, err := DataDir()
	want := filepath.Join(home, ".xrayforge")
	if err != nil || dir != want {
		t.Fatalf("DataDir = %q, %v；期望 %q", dir, err, want)
	}
}
