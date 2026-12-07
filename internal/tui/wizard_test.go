package tui

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
)

func TestInboundWizardGeneratesEditableEntry(t *testing.T) {
	a := testApp(t)
	a.stack = []Screen{newInboundsScreen(a)}
	pressKey(a, "w")
	wizard, ok := a.stack[len(a.stack)-1].(*wizardScreen)
	if !ok {
		t.Fatalf("按 w 未进入向导: %T", a.stack[len(a.stack)-1])
	}
	if !containsText(wizard.View(120), "VLESS 入站") {
		t.Fatalf("向导未列出场景: %s", wizard.View(120))
	}
	// 移动到 VLESS 入站（第 3 项）。
	pressKey(a, "j")
	pressKey(a, "j")
	pressKey(a, "enter")
	inbounds := a.session.Working.Inbounds
	if len(inbounds) != 2 {
		t.Fatalf("入站数 = %d", len(inbounds))
	}
	entry := inbounds[1]
	if entry.Protocol != "vless" {
		t.Fatalf("协议 = %q", entry.Protocol)
	}
	listen, _ := entry.Listen.Value()
	if listen != "0.0.0.0" {
		t.Errorf("listen = %q", listen)
	}
	port, _ := entry.Port.Value()
	if port == nil {
		t.Error("端口未设置")
	}
	if entry.Settings == nil || entry.Settings.VLESS == nil {
		t.Fatalf("settings = %+v", entry.Settings)
	}
	decryption, ok := entry.Settings.VLESS.Decryption.Value()
	if !ok || decryption != "none" {
		t.Errorf("decryption = %q, %v", decryption, ok)
	}
	if _, ok := a.stack[len(a.stack)-1].(*inboundForm); !ok {
		t.Fatalf("生成后应进入可编辑表单: %T", a.stack[len(a.stack)-1])
	}
	if strings.TrimSpace(a.message) == "" {
		t.Error("应提示生成成功")
	}
}

func TestOutboundWizardGeneratesFreedom(t *testing.T) {
	a := testApp(t)
	a.stack = []Screen{newOutboundsScreen(a)}
	pressKey(a, "w")
	pressKey(a, "enter") // 默认第一项：直连出站
	outbounds := a.session.Working.Outbounds
	if len(outbounds) != 2 || outbounds[1].Protocol != "freedom" {
		t.Fatalf("出站生成失败: %+v", outbounds)
	}
	if _, ok := a.stack[len(a.stack)-1].(*protocolForm); !ok {
		t.Fatalf("生成后应进入协议表单: %T", a.stack[len(a.stack)-1])
	}
	// 向导产物与手工编辑走同一结构：SetProtocolSettingsJSON 可整体替换。
	if err := a.session.SetProtocolSettingsJSON(domain.ProtocolOutbound, 1, `{}`); err != nil {
		t.Fatalf("向导产物不可再编辑: %v", err)
	}
}

func TestWizardFailureDoesNotLeavePartialEntry(t *testing.T) {
	a := testApp(t)
	before := len(a.session.Working.Inbounds)
	w := &wizardScreen{app: a, kind: domain.ProtocolInbound,
		scenarios: []wizardScenario{{protocol: "vless", settings: "{not-json"}}}
	a.stack = []Screen{w}
	w.generate()
	if len(a.session.Working.Inbounds) != before {
		t.Fatalf("生成失败仍残留条目: %+v", a.session.Working.Inbounds)
	}
	if a.session.Dirty {
		t.Fatal("生成失败不应置脏")
	}
	if !strings.Contains(a.message, "向导生成失败") {
		t.Fatalf("错误提示 = %q", a.message)
	}
}

func TestWizardCancelKeepsConfiguration(t *testing.T) {
	a := testApp(t)
	a.stack = []Screen{newInboundsScreen(a)}
	pressKey(a, "w")
	pressKey(a, "esc")
	if len(a.session.Working.Inbounds) != 1 {
		t.Fatal("取消向导不应新增条目")
	}
	if _, ok := a.stack[len(a.stack)-1].(*itemListScreen); !ok {
		t.Fatal("取消后应回到列表")
	}
}
