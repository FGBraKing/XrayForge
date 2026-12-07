package app

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

// TestVersionMatchesChangelog 防止发版时漏改 Version；--version 直接输出该常量。
func TestVersionMatchesChangelog(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位测试文件")
	}
	path := filepath.Join(filepath.Dir(thisFile), "..", "..", "CHANGELOG.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 CHANGELOG.md: %v", err)
	}
	match := regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\]`).FindSubmatch(data)
	if match == nil {
		t.Fatal("CHANGELOG.md 中没有版本节")
	}
	if got, want := Version, string(match[1]); got != want {
		t.Fatalf("--version 输出 xrayforge %s，与 CHANGELOG 当前版本 %s 不一致", got, want)
	}
}
