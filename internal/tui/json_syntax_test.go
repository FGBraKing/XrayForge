package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestJSONEditorSyntaxStatus(t *testing.T) {
	a := testApp(t)
	screen := newJSONEditScreen(a, "tls", `{"serverName":"example.com"}`, func(string) error { return nil })
	screen.checkSyntax()
	if screen.syntax != "" {
		t.Fatalf("合法 JSON 语法状态 = %q", screen.syntax)
	}
	if view := stripANSI(screen.View(100)); !strings.Contains(view, "可解析") {
		t.Fatalf("未显示语法通过：\n%s", view)
	}
	screen.value = `{"broken":`
	screen.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if screen.syntax == "" {
		t.Fatal("非法 JSON 未显示语法错误")
	}
	if view := stripANSI(screen.View(100)); !strings.Contains(view, "语法：") {
		t.Fatalf("视图缺少语法状态：\n%s", view)
	}
}
