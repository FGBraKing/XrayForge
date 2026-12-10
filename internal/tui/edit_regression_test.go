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
