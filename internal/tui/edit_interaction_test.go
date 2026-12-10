package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestPickerSelectionKeepsTyping(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","settings":{"flow":""}}],"outbounds":[]}`)
	focusFormKey(a, form.form, "settings.flow")
	_, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, "xtls-rprx-vision")
	typeText(a, "-udp443")
	if got, want := *form.values["settings.flow"], "xtls-rprx-vision-udp443"; got != want {
		t.Fatalf("选值后继续输入 = %q，期望 %q", got, want)
	}
}

func TestValuePickerPrintableKeyShowsHint(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","settings":{"flow":""}}],"outbounds":[]}`)
	focusFormKey(a, form.form, "settings.flow")
	_, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyF1})
	typeText(a, "abc")
	if !strings.Contains(a.message, "Esc 返回后") {
		t.Fatalf("提示 = %q，期望说明返回后继续输入", a.message)
	}
	if got := *form.values["settings.flow"]; got != "" {
		t.Fatalf("选值屏输入不应改值，实际 %q", got)
	}
	pressKey(a, "esc")
	if len(a.stack) != 2 || a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("Esc 未返回表单: %s", a.breadcrumb())
	}
}

func TestProtocolFormListEntryOpensClients(t *testing.T) {
	a, _ := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none",
		"clients":[{"id":"aaaaaaaabbbbccccddddeeeeffff0000","email":"a@example.com"}]}}],"outbounds":[]}`)
	form := a.stack[len(a.stack)-1].(*inboundForm).protocolForm
	focusFormKey(a, form.form, "list.clients")
	pressKey(a, "enter")
	list, ok := a.stack[len(a.stack)-1].(*entryListScreen)
	if !ok || list.fieldIndex != 1 {
		t.Fatalf("未打开 clients 列表: %T index=%d", a.stack[len(a.stack)-1], func() int {
			if ok {
				return list.fieldIndex
			}
			return -1
		}())
	}
	pressKey(a, "enter")
	entry, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("未打开 clients 条目表单: %T", a.stack[len(a.stack)-1])
	}
	focusFormKey(a, entry.form, "email")
	typeText(a, "-edited")
	pressKey(a, "esc")
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Clients[0].Email; got != "a@example.com-edited" {
		t.Fatalf("clients 编辑未写回: %q", got)
	}
}
