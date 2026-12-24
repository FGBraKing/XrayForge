package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"XrayForge/internal/storage"
	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

func testConfigService(t *testing.T) (*ConfigService, *storage.ConfigStore, *storage.Layout) {
	t.Helper()
	layout := storage.NewLayout(filepath.Join(t.TempDir(), "data"))
	store := storage.NewConfigStore(layout)
	return NewConfigService(store), store, layout
}

func TestImportRejectsBadExtensionAndSyntaxWithoutFiles(t *testing.T) {
	svc, _, layout := testConfigService(t)
	dir := t.TempDir()
	for _, name := range []string{"config.yaml", "config.toml"} {
		path := filepath.Join(dir, name)
		_ = os.WriteFile(path, []byte("x: 1"), 0o600)
		if _, err := svc.ImportPath(path); err == nil {
			t.Fatalf("%s 应拒绝", name)
		}
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte(`{"inbounds": [}`), 0o600)
	if _, err := svc.ImportPath(bad); err == nil {
		t.Fatal("语法错误应拒绝")
	}
	entries, _ := os.ReadDir(layout.ConfigsDir())
	if len(entries) != 0 {
		t.Fatalf("导入失败不应创建文件: %v", entries)
	}
}

func TestSaveLoadListRenameAndValidationCounts(t *testing.T) {
	svc, _, _ := testConfigService(t)
	session, err := svc.Create("first")
	if err != nil {
		t.Fatal(err)
	}
	session.SetSourcePath("/tmp/source.jsonc")
	if err := svc.Save(session); err != nil {
		t.Fatal(err)
	}
	issues := []validation.Issue{
		{Severity: validation.SeverityError},
		{Severity: validation.SeverityWarning},
		{Severity: validation.SeverityInfo},
	}
	if err := svc.RecordValidation(session.ID, issues); err != nil {
		t.Fatal(err)
	}
	loaded, err := svc.Load(session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.sourcePath != "/tmp/source.jsonc" {
		t.Fatalf("sourcePath = %q", loaded.sourcePath)
	}
	summaries, err := svc.List()
	if err != nil || len(summaries) != 1 || summaries[0].Meta.LastValidation.Error != 1 ||
		summaries[0].Meta.LastValidation.Warning != 1 || summaries[0].Meta.LastValidation.Info != 1 {
		t.Fatalf("summaries=%#v err=%v", summaries, err)
	}
	if err := svc.Rename(session.ID, "renamed"); err != nil {
		t.Fatal(err)
	}
	copyID, err := svc.Copy(session.ID, "副本配置")
	if err != nil || copyID == session.ID {
		t.Fatalf("copyID=%q err=%v", copyID, err)
	}
	if err := svc.MoveToTrash(copyID); err != nil {
		t.Fatal(err)
	}
}

func TestExportRequiresConfirmationAndWritesBackup(t *testing.T) {
	svc, _, _ := testConfigService(t)
	session, _ := svc.Create("export")
	path := filepath.Join(t.TempDir(), "out.json")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Export(session, path, false); !errors.Is(err, storage.ErrExportConfirmation) {
		t.Fatalf("err = %v", err)
	}
	if _, err := svc.Export(session, path, true); err != nil {
		t.Fatal(err)
	}
	backup, _ := os.ReadFile(path + ".bak")
	if string(backup) != "old" {
		t.Fatalf("backup = %q", backup)
	}
}

func TestSettingsServiceAppliesPathsAndDetectsVersion(t *testing.T) {
	layout := storage.NewLayout(filepath.Join(t.TempDir(), "data"))
	store := storage.NewSettingsStore(layout)
	runner := xray.NewRunner(fakeXrayBinary(t))
	svc := NewSettingsService(store, runner)
	binary := runner.Binary
	asset := "/assets"
	probe, err := svc.Save(storage.Settings{XrayBinary: &binary, XrayAssetDir: &asset})
	if err != nil || DetectedVersion(probe) != "26.12.22" {
		t.Fatalf("probe=%#v err=%v", probe, err)
	}
	if svc.Runner().AssetDir != asset {
		t.Fatalf("asset = %q", svc.Runner().AssetDir)
	}
	loaded, err := svc.Load()
	if err != nil || loaded.XrayBinary == nil || *loaded.XrayBinary != binary {
		t.Fatalf("loaded=%#v err=%v", loaded, err)
	}
}

func fakeXrayBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "xray")
	script := "#!/bin/sh\nif [ \"$1\" = version ]; then\n  echo 'Xray 26.12.22 (fake)'\n  exit 0\nfi\necho 'Configuration OK.'\nexit 0\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}
