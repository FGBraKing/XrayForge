package tui

import (
	"regexp"
	"strings"
	"testing"
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*(?:\x07|\x1b\\)`)

// stripANSI 去掉 Lip Gloss / Bubble Tea 写入的 ANSI 转义序列，
// 让界面结构快照只断言文本，不被颜色与样式变化干扰。
func stripANSI(s string) string { return ansiEscapeRe.ReplaceAllString(s, "") }

// normalizedLines 剥离 ANSI 后逐行裁掉尾部空白，得到稳定的结构快照。
func normalizedLines(s string) []string {
	raw := strings.Split(stripANSI(s), "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		out = append(out, strings.TrimRight(line, " \t\r"))
	}
	return out
}

func TestStripANSIRemovesEscapeSequences(t *testing.T) {
	in := "\x1b[1m配置库\x1b[0m  \x1b[38;2;255;0;0m标题\x1b[39m"
	if got, want := stripANSI(in), "配置库  标题"; got != want {
		t.Errorf("剥离 ANSI 后为 %q，期望 %q", got, want)
	}
	if got, want := stripANSI("中文 空格\t制表"), "中文 空格\t制表"; got != want {
		t.Errorf("中文与空白被改变: %q，期望 %q", got, want)
	}
}
