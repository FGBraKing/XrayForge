package app

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

// TestVersionEmbedded 防止 version.txt 缺失或内容非法导致 --version 输出空值。
func TestVersionEmbedded(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("version.txt 中的版本号非法: %q", Version)
	}
}

// TestVersionMatchesChangelog 防止发版时漏改 version.txt；--version 输出 go:embed 读入的版本。
func TestVersionMatchesChangelog(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位测试文件")
	}
	path := filepath.Join(filepath.Dir(thisFile), "..", "..", "CHANGELOG.md")
	data, err := os.ReadFile(path)
	if err != nil {
		// 模块缓存副本或裁剪后的源码包中没有 CHANGELOG；此处只做仓库内守护，不阻断外部测试。
		t.Skipf("CHANGELOG.md 不可用，跳过版本守护: %v", err)
	}
	match := regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\]`).FindSubmatch(data)
	if match == nil {
		t.Fatal("CHANGELOG.md 中没有版本节")
	}
	if got, want := Version, string(match[1]); got != want {
		t.Fatalf("--version 输出 xrayforge %s，与 CHANGELOG 当前版本 %s 不一致", got, want)
	}
}
