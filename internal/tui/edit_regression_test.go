package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/domain"
)

// 选值后必须立即刷新表单视图：huh 把字段渲染缓存在 Group viewport 中，
// 只改 Accessor 绑定不会重建已渲染内容。
func TestValuePickerRefreshesRenderedForm(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","settings":{"auth":"noauth"}}],"outbounds":[]}`)
	focusFormKey(a, form.form, "settings.auth")
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, "password")
	if got := *form.values["settings.auth"]; got != "password" {
		t.Fatalf("auth = %q，期望 password", got)
	}
	if view := stripANSI(form.View(120)); !strings.Contains(view, "password") {
		t.Fatalf("选值后表单视图未刷新：\n%s", view)
	}
}

// 条目表单末字段按 Enter 应提交并返回列表，而不是让 huh 完成表单后渲染空白页。
func TestEntryFormEnterOnLastFieldAppliesAndReturns(t *testing.T) {
	a, _ := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none","users":[{"id":"aaaaaaaabbbbccccddddeeeeffff0000"}]}}],"outbounds":[]}`)
	pressCtrl(a, 'g')
	if _, ok := a.stack[len(a.stack)-1].(*entryListScreen); !ok {
		t.Fatalf("Ctrl+G 未打开条目列表：%T", a.stack[len(a.stack)-1])
	}
	pressKey(a, "enter")
	entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("未进入条目表单：%T", a.stack[len(a.stack)-1])
	}
	last := lastFocusableField(entry.formFields)
	if last == nil {
		t.Fatal("条目表单没有可聚焦字段")
	}
	focusFormKey(a, entry.form, last.GetKey())
	typeText(a, "none")
	pressKey(a, "enter")
	if _, ok := a.stack[len(a.stack)-1].(*entryListScreen); !ok {
		t.Fatalf("末字段 Enter 未返回条目列表：%T", a.stack[len(a.stack)-1])
	}
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Users[0].Encryption; got != "none" {
		t.Fatalf("encryption = %q，期望 none", got)
	}
	if view := stripANSI(a.View().Content); strings.TrimSpace(view) == "" || !strings.Contains(view, "settings.users") {
		t.Fatalf("返回列表后视图异常：\n%s", view)
	}
}

// 传输设置默认只展示与当前 network / security 兼容的字段，Tab / Shift+Tab 切换，
// 按 a 可展开全部字段并标注不生效原因。
func TestStreamScreenShowsGroupedFieldsAndTabSwitches(t *testing.T) {
	a := testApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	view := stripANSI(stream.View(120))
	for _, want := range []string{"基础", "传输", "高级", "network", "rawSettings", "sockopt"} {
		if !strings.Contains(view, want) {
			t.Errorf("传输设置未显示 %q：\n%s", want, view)
		}
	}
	if strings.Contains(view, "tlsSettings") {
		t.Errorf("security 未设置时不应显示 tlsSettings：\n%s", view)
	}
	fields := stream.visibleFields()
	start := stream.cursor
	pressKey(a, "tab")
	if want := (start + 1) % len(fields); stream.cursor != want {
		t.Fatalf("Tab 后 cursor = %d，期望 %d", stream.cursor, want)
	}
	a.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if stream.cursor != start {
		t.Fatalf("Shift+Tab 后 cursor = %d，期望 %d", stream.cursor, start)
	}
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, "tcp")
	if got := stream.scalarValue("network"); got != "tcp" {
		t.Fatalf("network = %q，期望 tcp", got)
	}
	if view := stripANSI(stream.View(120)); !strings.Contains(view, "tcp") {
		t.Fatalf("F1 选值后传输设置未刷新：\n%s", view)
	}
	pressKey(a, "a")
	all := stripANSI(stream.View(120))
	if !strings.Contains(all, "tlsSettings") || !strings.Contains(all, "仅 security=tls 时生效") {
		t.Fatalf("a 未展开全部字段或缺少不生效原因：\n%s", all)
	}
}

// 字段标题要同时给出必填与可选提示，未核实字段保留原徽标。
func TestFieldTitleMarksRequiredAndOptional(t *testing.T) {
	if got := fieldTitle(domain.FieldSpec{Name: "decryption", Verified: true, Required: true}); !strings.Contains(got, "必填") {
		t.Fatalf("必填字段标题 = %q", got)
	}
	if got := fieldTitle(domain.FieldSpec{Name: "tag", Verified: true}); !strings.Contains(got, "可选") {
		t.Fatalf("可选字段标题 = %q", got)
	}
	if got := fieldTitle(domain.FieldSpec{Name: "future"}); !strings.Contains(got, "未核实") {
		t.Fatalf("未核实字段标题 = %q", got)
	}
}

// 整体 JSON 编辑里 Enter 只换行，不应触发表单提交导致空白视图。
func TestJSONEditEnterKeepsViewAndAddsNewline(t *testing.T) {
	a := testApp(t)
	screen := newJSONEditScreen(a, "streamSettings.tlsSettings", "{}", func(string) error { return nil })
	a.push(screen)
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyEnter})
	if view := stripANSI(screen.View(100)); strings.TrimSpace(view) == "" {
		t.Fatal("Enter 后 JSON 编辑视图为空（表单被提交）")
	}
	if !strings.Contains(screen.value, "\n") {
		t.Fatalf("Enter 未插入换行：%q", screen.value)
	}
}

// JSON 编辑器按窗口高度铺满，随缩放调整，并在内容超出可视区时提示滚动。
func TestJSONEditorLayoutFillsWindow(t *testing.T) {
	a := testApp(t)
	initial := strings.Repeat("{\"a\":1},\n", 60)
	screen := newJSONEditScreen(a, "streamSettings.tlsSettings", initial, func(string) error { return nil })
	if want := jsonEditorLines(a.height); screen.lines != want {
		t.Fatalf("初始行数 = %d，期望 %d", screen.lines, want)
	}
	if hint := stripANSI(screen.lineHint()); !strings.Contains(hint, "共 61 行") || !strings.Contains(hint, "PgUp/PgDn") {
		t.Fatalf("行数提示 = %q", hint)
	}

	a.push(screen)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 44})
	if want := jsonEditorLines(44); screen.lines != want {
		t.Fatalf("缩放后行数 = %d，期望 %d", screen.lines, want)
	}
	if view := stripANSI(screen.View(120)); !strings.Contains(view, "共 61 行") {
		t.Fatalf("视图缺少行数提示：\n%s", view)
	}
}

func TestJSONEditorLinesBounds(t *testing.T) {
	if got := jsonEditorLines(0); got != 12 {
		t.Errorf("未知高度 = %d，期望 12", got)
	}
	if got := jsonEditorLines(6); got != jsonEditorMinLines {
		t.Errorf("小窗口 = %d，期望 %d", got, jsonEditorMinLines)
	}
	if got := jsonEditorLines(30); got != 21 {
		t.Errorf("高度 30 = %d，期望 21", got)
	}
}
