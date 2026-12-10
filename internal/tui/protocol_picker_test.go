package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	apppkg "XrayForge/internal/app"
	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

func TestWizardSettingsMatchProtocolDefaults(t *testing.T) {
	for _, scenario := range inboundScenarios() {
		raw, ok := apppkg.ProtocolDefault(domain.ProtocolInbound, scenario.protocol)
		if !ok {
			t.Errorf("入站 %s 缺少默认 settings", scenario.protocol)
			continue
		}
		if raw != scenario.settings {
			t.Errorf("入站 %s 默认 settings 与向导漂移: %q vs %q", scenario.protocol, raw, scenario.settings)
		}
	}
	for _, scenario := range outboundScenarios() {
		raw, ok := apppkg.ProtocolDefault(domain.ProtocolOutbound, scenario.protocol)
		if !ok {
			t.Errorf("出站 %s 缺少默认 settings", scenario.protocol)
			continue
		}
		if raw != scenario.settings {
			t.Errorf("出站 %s 默认 settings 与向导漂移: %q vs %q", scenario.protocol, raw, scenario.settings)
		}
	}
}

func TestProtocolListSelectsSupportedProtocol(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks"}],"outbounds":[]}`)
	_ = form
	pressTab(a) // listen -> port
	pressTab(a) // port -> protocol
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	if _, ok := a.stack[len(a.stack)-1].(*protocolListScreen); !ok {
		t.Fatalf("F1 未打开协议清单: %T", a.stack[len(a.stack)-1])
	}
	names := domain.ProtocolNames(domain.ProtocolInbound)
	indexOf := func(target string) int {
		for i, name := range names {
			if name == target {
				return i
			}
		}
		t.Fatalf("协议清单缺少 %s", target)
		return 0
	}
	for i := indexOf("socks") + 1; i <= indexOf("vmess"); i++ {
		pressKey(a, "j")
	}
	pressKey(a, "enter")
	entry := a.session.Working.Inbounds[0]
	if entry.Protocol != "vmess" {
		t.Fatalf("协议 = %q，期望 vmess", entry.Protocol)
	}
	if entry.Settings == nil || entry.Settings.Raw == nil ||
		!strings.Contains(string(jsonx.Stringify(entry.Settings.Raw)), "00000000-0000-0000-0000-000000000000") {
		t.Fatalf("空白条目未载入默认 settings: %+v", entry.Settings)
	}
	if !strings.Contains(a.message, "载入默认") {
		t.Fatalf("提示未说明载入默认模板: %q", a.message)
	}
	if top, ok := a.stack[len(a.stack)-1].(*inboundForm); !ok {
		t.Fatalf("选中后未返回表单: %T", a.stack[len(a.stack)-1])
	} else if !strings.Contains(top.View(100), "vmess") {
		t.Fatalf("表单未按新协议重建: %s", top.View(100))
	}
}

func TestProtocolListEscKeepsFormDraft(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","settings":{"auth":"noauth"}}],"outbounds":[]}`)
	draft := "draft-tag"
	form.values["tag"] = &draft
	pressTab(a) // listen -> port
	pressTab(a) // port -> protocol
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	pressKey(a, "esc")
	top, ok := a.stack[len(a.stack)-1].(*inboundForm)
	if !ok {
		t.Fatalf("Esc 未返回表单: %T", a.stack[len(a.stack)-1])
	}
	if got := top.values["tag"]; got == nil || *got != draft {
		t.Fatalf("Esc 丢失表单草稿: %+v", got)
	}
	if a.session.Working.Inbounds[0].Protocol != "socks" {
		t.Fatal("Esc 不应改变协议")
	}
}

func TestProtocolFormShowsOnlyCurrentProtocolFields(t *testing.T) {
	openOutbound := func(cfg string) *protocolForm {
		session, err := (&apppkg.ConfigService{}).ParseSession([]byte(cfg))
		if err != nil {
			t.Fatal(err)
		}
		a := NewApp(session)
		a.openOutbound(0)
		return a.stack[len(a.stack)-1].(*protocolForm)
	}
	vmessForm := openOutbound(`{"outbounds":[{"protocol":"vmess","settings":{"address":"example.com","port":443,"id":"aaaaaaaabbbbccccddddeeeeffff0000"}}]}`)
	ssForm := openOutbound(`{"outbounds":[{"protocol":"shadowsocks","settings":{"address":"example.com","port":8388,"method":"chacha20-ietf-poly1305","password":"x"}}]}`)
	vmessView := vmessForm.View(100)
	ssView := ssForm.View(100)
	if !strings.Contains(vmessView, "security") || strings.Contains(vmessView, "method") {
		t.Errorf("VMess 出站表单未按协议显隐字段:\n%s", vmessView)
	}
	if !strings.Contains(ssView, "method") || strings.Contains(ssView, "security") {
		t.Errorf("Shadowsocks 出站表单未按协议显隐字段:\n%s", ssView)
	}
}
