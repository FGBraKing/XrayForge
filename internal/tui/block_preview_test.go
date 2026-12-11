package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// TestBlockPreviewFoldsNestedValues 验证 F5 块预览：结构体与数组折叠为摘要，
// 不嵌套展开内部键值。
func TestBlockPreviewFoldsNestedValues(t *testing.T) {
	a := appWithConfig(t, `{"inbounds":[{"protocol":"vless","listen":"0.0.0.0","port":443,
    "settings":{"decryption":"none","clients":[{"id":"27848739-7e62-4138-9fd3-098a63964b6b"}]},
    "streamSettings":{"network":"ws","wsSettings":{"path":"/ws"}},"tag":"in"}],
    "outbounds":[{"protocol":"freedom","settings":{}}]}`)

	pressKey(a, "f5")
	preview, ok := a.stack[len(a.stack)-1].(*blockPreviewScreen)
	if !ok {
		t.Fatalf("按 F5 未打开块预览: %T", a.stack[len(a.stack)-1])
	}
	view := preview.View(120)

	// 顶层键必须列出。
	for _, want := range []string{"protocol", "listen", "port", "settings", "streamSettings", "tag"} {
		if !strings.Contains(view, want) {
			t.Errorf("块预览缺少键 %q:\n%s", want, view)
		}
	}
	// 标量显示真实值。
	if !strings.Contains(view, "0.0.0.0") {
		t.Errorf("块预览未显示 listen 的值:\n%s", view)
	}
	// 结构体与数组折叠：显示摘要而非内部键值。
	if !strings.Contains(view, "…") {
		t.Errorf("结构体值应折叠显示省略符号:\n%s", view)
	}
	// 内部键值不展开。
	for _, unwanted := range []string{"decryption", "clients", "wsSettings"} {
		if strings.Contains(view, unwanted) {
			t.Errorf("块预览不应嵌套展开 %q:\n%s", unwanted, view)
		}
	}
}

// TestBlockPreviewFromInboundList 验证在入站列表按 F5 也能预览当前条目。
func TestBlockPreviewFromInboundList(t *testing.T) {
	a := appWithConfig(t, `{"inbounds":[{"protocol":"vless","listen":"0.0.0.0","port":443,
    "settings":{"decryption":"none"},"tag":"in"}],"outbounds":[{"protocol":"freedom","settings":{}}]}`)
	a.stack = []Screen{newInboundsScreen(a)}
	pressKey(a, "f5")
	preview, ok := a.stack[len(a.stack)-1].(*blockPreviewScreen)
	if !ok {
		t.Fatalf("按 F5 未打开块预览: %T", a.stack[len(a.stack)-1])
	}
	if !strings.Contains(preview.View(120), "0.0.0.0") {
		t.Errorf("块预览内容不对:\n%s", preview.View(120))
	}
}

// TestBlockPreviewEscReturns 验证 Esc 返回上一屏且不修改会话。
func TestBlockPreviewEscReturns(t *testing.T) {
	a := appWithConfig(t, `{"inbounds":[{"protocol":"vless","listen":"0.0.0.0","port":443,
    "settings":{"decryption":"none"},"tag":"in"}],"outbounds":[{"protocol":"freedom","settings":{}}]}`)
	before, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	pressKey(a, "f5")
	pressKey(a, "esc")
	if _, ok := a.stack[len(a.stack)-1].(*blockPreviewScreen); ok {
		t.Fatal("Esc 后仍停留在块预览屏")
	}
	after, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("块预览不应修改会话")
	}
}

// TestBlockPreviewDoesNotConflictWithForms 验证块预览屏不抢占文本输入按键。
func TestBlockPreviewDoesNotConflictWithForms(t *testing.T) {
	a := appWithConfig(t, `{"inbounds":[{"protocol":"vless","listen":"0.0.0.0","port":443,
    "settings":{"decryption":"none"},"tag":"in"}],"outbounds":[{"protocol":"freedom","settings":{}}]}`)
	pressKey(a, "f5")
	preview := a.stack[len(a.stack)-1].(*blockPreviewScreen)
	pressKey(a, "j")
	if preview.cursor != 1 {
		t.Fatalf("j 应下移光标，实际 cursor=%d", preview.cursor)
	}
	pressKey(a, "k")
	if preview.cursor != 0 {
		t.Fatalf("k 应上移光标，实际 cursor=%d", preview.cursor)
	}
}

var _ = tea.KeyPressMsg{}
