package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixedClock() time.Time { return time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC) }

func newTestStore(t *testing.T) (*ConfigStore, *Layout) {
	t.Helper()
	layout := NewLayout(filepath.Join(t.TempDir(), "data"))
	store := NewConfigStore(layout)
	store.SetClock(fixedClock)
	return store, layout
}

func TestImportLeavesSourceUntouchedAndListExcludesMeta(t *testing.T) {
	store, layout := newTestStore(t)
	source := filepath.Join(t.TempDir(), "source.jsonc")
	original := []byte(`// comment\n{"outbounds":[]}`)
	if err := os.WriteFile(source, original, 0o600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.Stat(source)
	id, _, err := store.ImportText("server", source, original)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := os.Stat(source)
	if before.ModTime() != after.ModTime() {
		t.Fatal("导入修改了原文件")
	}
	summaries, err := store.List()
	if err != nil || len(summaries) != 1 || summaries[0].ID != id || summaries[0].Name != "server" {
		t.Fatalf("List = %#v, %v", summaries, err)
	}
	entries, _ := os.ReadDir(layout.ConfigsDir())
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".meta.json") && !strings.HasPrefix(entry.Name(), id) {
			t.Fatalf("meta 文件异常: %s", entry.Name())
		}
	}
}

func TestRenameCopyDuplicateNamesAndCorruptMeta(t *testing.T) {
	store, layout := newTestStore(t)
	id, _, err := store.Create("same", []byte(`{"v":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Create("same", []byte(`{"v":2}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Rename(id, "renamed"); err != nil {
		t.Fatal(err)
	}
	copyID, _, err := store.Copy(id)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := store.Load(copyID)
	if string(data) != `{"v":1}` {
		t.Fatalf("copy data = %s", data)
	}
	if err := os.WriteFile(layout.MetaPath(id), []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	summaries, err := store.List()
	if err != nil || len(summaries) != 3 {
		t.Fatalf("损坏 meta 不应影响列表: %#v %v", summaries, err)
	}
	for _, summary := range summaries {
		if summary.ID == id && summary.Name != id {
			t.Fatalf("损坏 meta 应以 id 重建: %#v", summary)
		}
	}
	if _, err := store.Load(id); err != nil {
		t.Fatalf("配置内容应仍可打开: %v", err)
	}
}

func TestMoveToTrashMovesBothAndPurgeGroups(t *testing.T) {
	store, layout := newTestStore(t)
	id, _, err := store.Create("delete-me", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.MoveToTrash(id); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(id); err != ErrNotFound {
		t.Fatalf("删除后仍可 Load: %v", err)
	}
	entries, _ := os.ReadDir(layout.TrashDir())
	if len(entries) != 2 {
		t.Fatalf("trash 应含配置与 meta 两个文件，实际 %d", len(entries))
	}
	if _, err := store.PurgeTrash(50, 90*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	// 修改 trash 文件时间为 100 天前，验证过期清理按份删除两个文件。
	old := time.Now().Add(-100 * 24 * time.Hour)
	for _, entry := range entries {
		_ = os.Chtimes(filepath.Join(layout.TrashDir(), entry.Name()), old, old)
	}
	removed, err := store.PurgeTrash(50, 90*24*time.Hour)
	if err != nil || removed != 2 {
		t.Fatalf("removed=%d err=%v", removed, err)
	}
	left, _ := os.ReadDir(layout.TrashDir())
	if len(left) != 0 {
		t.Fatalf("回收站未清空: %v", left)
	}
}

func TestPurgeTrashKeepsLatestNEntries(t *testing.T) {
	store, _ := newTestStore(t)
	base := fixedClock()
	for i := 0; i < 4; i++ {
		store.SetClock(func() time.Time { return base.Add(time.Duration(i) * time.Minute) })
		id, _, err := store.Create("x", []byte(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		if err := store.MoveToTrash(id); err != nil {
			t.Fatal(err)
		}
	}
	removed, err := store.PurgeTrash(2, 0)
	if err != nil || removed != 4 {
		t.Fatalf("removed=%d err=%v（4 份中保留 2 份，应删 4 个文件）", removed, err)
	}
	entries, _ := os.ReadDir(store.layout.TrashDir())
	if len(entries) != 4 {
		t.Fatalf("应保留最近 2 份共 4 个文件，实际 %d", len(entries))
	}
}

func TestSaveWithMetaValidationCountsAndInvalidID(t *testing.T) {
	store, _ := newTestStore(t)
	id, _, _ := store.Create("n", []byte(`{}`))
	at := fixedClock()
	counts := ValidationCounts{At: &at, Error: 2, Warning: 1}
	meta, err := store.SaveWithMeta(id, []byte(`{"x":1}`), func(m *Meta) {
		m.LastValidation = counts
	})
	if err != nil || meta.LastValidation.Error != 2 {
		t.Fatalf("meta=%#v err=%v", meta, err)
	}
	loaded, err := store.ReadMeta(id)
	if err != nil || loaded.LastValidation.Warning != 1 {
		t.Fatalf("loaded=%#v err=%v", loaded, err)
	}
	if _, err := store.Load("../escape"); err != ErrInvalidID {
		t.Fatalf("路径穿越应拒绝: %v", err)
	}
}

func TestExportSameConfirmAndSingleBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportFile(path, []byte("new"), false); !errors.Is(err, ErrExportConfirmation) {
		t.Fatalf("未确认应拒绝: %v", err)
	}
	result, err := ExportFile(path, []byte("new"), true)
	if err != nil || !result.BackedUp {
		t.Fatalf("result=%#v err=%v", result, err)
	}
	backup, _ := os.ReadFile(path + ".bak")
	if string(backup) != "old" {
		t.Fatalf("bak = %q", backup)
	}
	if err := os.WriteFile(path, []byte("third"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportFile(path, []byte("newer"), true); err != nil {
		t.Fatal(err)
	}
	matches, _ := filepath.Glob(path + ".bak*")
	if len(matches) != 1 {
		t.Fatalf("只应保留一份 .bak: %v", matches)
	}
	result, err = ExportFile(path, []byte("newer"), false)
	if err != nil || !result.Unchanged {
		t.Fatalf("相同内容应跳过: %#v %v", result, err)
	}
}

func TestMetaJSONShape(t *testing.T) {
	store, layout := newTestStore(t)
	id, _, _ := store.Create("name", []byte(`{}`))
	data, _ := os.ReadFile(layout.MetaPath(id))
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["schema"].(float64) != 1 || raw["id"] != id || raw["name"] != "name" {
		t.Fatalf("meta = %s", data)
	}
}
