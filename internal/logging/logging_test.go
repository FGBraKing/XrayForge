package logging

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRotatingWriterKeepsBoundedFiles(t *testing.T) {
	dir := t.TempDir()
	w, err := NewRotatingWriter(dir, 64, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if _, err := w.Write([]byte("0123456789\n")); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("日志文件数 = %d，期望 3：%v", len(entries), names(entries))
	}
	got := map[string]bool{}
	for _, entry := range entries {
		got[entry.Name()] = true
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() > 64 {
			t.Errorf("%s 大小 = %d，超过上限 64", entry.Name(), info.Size())
		}
	}
	for _, want := range []string{FileName, FileName + ".1", FileName + ".2"} {
		if !got[want] {
			t.Errorf("缺少日志文件 %s：%v", want, names(entries))
		}
	}
	if got[FileName+".3"] {
		t.Errorf("不应保留第 4 个日志文件：%v", names(entries))
	}
}

func TestRotatingWriterRotatesOversizedExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), 100), 0o600); err != nil {
		t.Fatal(err)
	}

	w, err := NewRotatingWriter(dir, 50, 3)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("new\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(current) != "new\n" {
		t.Fatalf("当前日志 = %q", current)
	}
	archived, err := os.ReadFile(path + ".1")
	if err != nil {
		t.Fatal(err)
	}
	if len(archived) != 100 {
		t.Fatalf("归档大小 = %d，期望 100", len(archived))
	}
}

func TestRotatingWriterSingleFileDiscardsOldContent(t *testing.T) {
	dir := t.TempDir()
	w, err := NewRotatingWriter(dir, 16, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("aaaaaaaaaa\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("bbbbbbbbbb\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("日志文件数 = %d，期望 1：%v", len(entries), names(entries))
	}
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "bbbbbbbbbb\n" {
		t.Fatalf("当前日志 = %q", data)
	}
}

func TestRotatingWriterPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 不校验 POSIX 权限")
	}
	dir := filepath.Join(t.TempDir(), "logs")
	w, err := NewRotatingWriter(dir, DefaultMaxBytes, DefaultFiles)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Errorf("日志目录权限 = %o，期望 700", dirInfo.Mode().Perm())
	}
	fileInfo, err := os.Stat(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if fileInfo.Mode().Perm() != 0o600 {
		t.Errorf("日志文件权限 = %o，期望 600", fileInfo.Mode().Perm())
	}
}

func TestNewWritesSlogText(t *testing.T) {
	dir := t.TempDir()
	logger, closer, err := New(dir, slog.LevelInfo)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("启动", "data_dir", "/tmp/x")
	if err := closer.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "启动") || !strings.Contains(text, "data_dir=/tmp/x") {
		t.Fatalf("日志内容 = %q", text)
	}
}

func TestParseLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"":          slog.LevelInfo,
		"info":      slog.LevelInfo,
		"debug":     slog.LevelDebug,
		"warn":      slog.LevelWarn,
		"warning":   slog.LevelWarn,
		"error":     slog.LevelError,
		"unknown":   slog.LevelInfo,
		"INFO":      slog.LevelInfo,
		" debug \n": slog.LevelDebug,
	}
	for input, want := range cases {
		if got := ParseLevel(input); got != want {
			t.Errorf("ParseLevel(%q) = %v，期望 %v", input, got, want)
		}
	}
}

func names(entries []os.DirEntry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Name())
	}
	return out
}
