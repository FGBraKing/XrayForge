package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"XrayForge/internal/logging"
)

func TestPanicRecoveryLogsStackAndReturnsFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".xrayforge"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".xrayforge", "settings.json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer

	code := run(runOptions{
		args:   nil,
		getenv: func(string) string { return "" },
		stderr: &stderr,
		beforeTUI: func() {
			panic(`"password":"super-secret-value" "id":"uuid-secret-value"`)
		},
	})
	if code != 1 {
		t.Fatalf("退出码 = %d，期望 1", code)
	}
	if !strings.Contains(stderr.String(), logging.FileName) {
		t.Fatalf("stderr 未提示日志位置: %q", stderr.String())
	}

	data, err := os.ReadFile(filepath.Join(home, ".xrayforge", "logs", logging.FileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"panic", "debug.Stack", "goroutine"} {
		if !strings.Contains(text, want) {
			t.Errorf("日志缺少 %q：\n%s", want, text)
		}
	}
}

func TestPanicLogRedactsSecretLikeText(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	code := run(runOptions{
		getenv: func(string) string { return "" },
		stderr: io.Discard,
		beforeTUI: func() {
			panic(`"password":"super-secret-value" "id":"uuid-secret-value"`)
		},
	})
	if code != 1 {
		t.Fatalf("退出码 = %d，期望 1", code)
	}
	data, err := os.ReadFile(filepath.Join(home, ".xrayforge", "logs", logging.FileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, secret := range []string{"super-secret-value", "uuid-secret-value"} {
		if strings.Contains(text, secret) {
			t.Errorf("日志泄露凭据 %q：\n%s", secret, text)
		}
	}
	if !strings.Contains(text, "<redacted>") {
		t.Errorf("日志未出现脱敏标记：\n%s", text)
	}
}

func TestVersionDoesNotInitializeDataDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	code := run(runOptions{args: []string{"--version"}, getenv: func(string) string { return "" }})
	if code != 0 {
		t.Fatalf("退出码 = %d", code)
	}
	if _, err := os.Stat(filepath.Join(home, ".xrayforge")); !os.IsNotExist(err) {
		t.Fatalf("--version 不应创建数据目录，stat err = %v", err)
	}
}

func TestRunStartupFailuresReturnOne(t *testing.T) {
	t.Run("HOME 不可用", func(t *testing.T) {
		t.Setenv("HOME", "")
		var stderr bytes.Buffer
		if code := run(runOptions{stderr: &stderr, getenv: func(string) string { return "" }}); code != 1 {
			t.Fatalf("退出码 = %d，期望 1", code)
		}
		if !strings.Contains(stderr.String(), "xrayforge:") {
			t.Fatalf("stderr 未给出错误: %q", stderr.String())
		}
	})

	t.Run("数据目录无法创建", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		if err := os.WriteFile(filepath.Join(home, ".xrayforge"), []byte("blocker"), 0o600); err != nil {
			t.Fatal(err)
		}
		var stderr bytes.Buffer
		if code := run(runOptions{stderr: &stderr, getenv: func(string) string { return "" }}); code != 1 {
			t.Fatalf("退出码 = %d，期望 1", code)
		}
		if !strings.Contains(stderr.String(), "xrayforge:") {
			t.Fatalf("stderr 未给出错误: %q", stderr.String())
		}
	})

	t.Run("启动参数导入失败", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		var stderr bytes.Buffer
		missing := filepath.Join(t.TempDir(), "missing.jsonc")
		if code := run(runOptions{args: []string{missing}, stderr: &stderr, getenv: func(string) string { return "" }}); code != 1 {
			t.Fatalf("退出码 = %d，期望 1", code)
		}
		if !strings.Contains(stderr.String(), "导入失败") {
			t.Fatalf("stderr = %q，期望导入失败提示", stderr.String())
		}
	})
}
