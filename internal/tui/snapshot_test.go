package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

// 关键屏结构快照只断言结构性事实（行数上限、关键标记、标题与 footer），
// 不做逐字节 golden 基线，避免颜色/文案微调造成脆弱失败。

func TestConfigListScreenSnapshot(t *testing.T) {
	a := NewEmptyApp()
	a.SetConfigService(&fakeConfigView{})
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	list := a.stack[len(a.stack)-1].(*configListScreen)
	view := a.View().Content
	lines := normalizedLines(view)

	if got := len(normalizedLines(list.View(a.width))); got > a.listLimit() {
		t.Errorf("配置库渲染 %d 行，超过可用高度 %d", got, a.listLimit())
	}
	const emptyHint = "（暂无配置；按 n 新建，按 i 导入 JSON/JSONC）"
	if !strings.Contains(view, emptyHint) {
		t.Errorf("空配置库首屏缺少空态提示 %q:\n%s", emptyHint, strings.Join(lines, "\n"))
	}
	if strings.Contains(view, "配置库未连接") {
		t.Error("已注入配置服务仍显示未连接提示")
	}
	if !strings.HasPrefix(lines[0], "XrayForge "+app.Version) {
		t.Errorf("标题行不符: %q", lines[0])
	}
	if got, want := lines[len(lines)-1], list.Footer(); got != want {
		t.Errorf("footer 行 %q，期望 %q", got, want)
	}
}

func TestOverviewScreenSnapshot(t *testing.T) {
	a := testApp(t)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	view := a.View().Content
	lines := normalizedLines(view)
	top := a.stack[len(a.stack)-1]

	if got := len(normalizedLines(top.View(a.width))); got > a.listLimit() {
		t.Errorf("总览渲染 %d 行，超过可用高度 %d", got, a.listLimit())
	}
	if crumb := a.breadcrumb(); !strings.Contains(view, crumb) {
		t.Errorf("总览缺少面包屑 %q:\n%s", crumb, strings.Join(lines, "\n"))
	}
	for _, want := range []string{"inbounds", "outbounds", "routing"} {
		if !strings.Contains(view, want) {
			t.Errorf("总览缺少分区 %q", want)
		}
	}
	if got, want := lines[len(lines)-1], top.Footer(); got != want {
		t.Errorf("footer 行 %q，期望 %q", got, want)
	}
}

func TestHelpPanelSnapshot(t *testing.T) {
	a := testApp(t)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	pressKey(a, "?")
	help, ok := a.stack[len(a.stack)-1].(*helpScreen)
	if !ok {
		t.Fatalf("未打开帮助: %T", a.stack[len(a.stack)-1])
	}
	view := a.View().Content
	lines := normalizedLines(view)

	if got := len(normalizedLines(help.View(a.width))); got > a.listLimit() {
		t.Errorf("帮助渲染 %d 行，超过可用高度 %d", got, a.listLimit())
	}
	for _, want := range []string{"j/k 滚动", "PgUp/PgDn 翻页", "Esc 返回"} {
		if !strings.Contains(view, want) {
			t.Errorf("帮助面板缺少滚动提示 %q", want)
		}
	}
	if got, want := lines[len(lines)-1], help.Footer(); got != want {
		t.Errorf("footer 行 %q，期望 %q", got, want)
	}
}
