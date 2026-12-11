package tui

import (
	"fmt"
	"strings"
	"testing"

	"XrayForge/internal/app"
)

func templateTestApp() (*App, *fakeConfigView) {
	fake := &fakeConfigView{templates: []app.ConfigTemplate{{
		ID:          "tpl-1",
		Name:        "测试模板",
		Description: "来自官方样本",
		File:        "tpl.jsonc",
		Source:      "reference/Xray-examples/demo/client.jsonc",
	}}}
	a := NewEmptyApp()
	a.SetConfigService(fake)
	return a, fake
}

func TestTemplatePickerCreatesBlankAndTemplate(t *testing.T) {
	a, fake := templateTestApp()
	pressKey(a, "n")
	screen, ok := a.stack[len(a.stack)-1].(*templateScreen)
	if !ok {
		t.Fatalf("按 n 未进入模板选择屏: %T", a.stack[len(a.stack)-1])
	}
	if !containsText(screen.View(120), "空白配置") || !containsText(screen.View(120), "测试模板") {
		t.Fatalf("模板屏未列出空白与模板: %s", screen.View(120))
	}
	pressKey(a, "enter")
	if fake.createdTemplateID != "" {
		t.Fatalf("空白配置应传空模板 ID，实际 %q", fake.createdTemplateID)
	}
	if a.session == nil || a.session.ID != "未命名配置" {
		t.Fatalf("空白配置未打开: %+v", a.session)
	}
	if _, ok := a.stack[0].(*overviewScreen); !ok {
		t.Fatalf("创建后应回到总览: %T", a.stack[0])
	}

	a2, fake2 := templateTestApp()
	pressKey(a2, "n")
	pressKey(a2, "j")
	pressKey(a2, "enter")
	if fake2.createdTemplateID != "tpl-1" {
		t.Fatalf("模板创建应传 tpl-1，实际 %q", fake2.createdTemplateID)
	}
	if a2.session == nil || a2.session.ID != "测试模板" {
		t.Fatalf("模板配置未打开: %+v", a2.session)
	}
}

func TestTemplatePickerKeepsSelectionInViewport(t *testing.T) {
	fake := &fakeConfigView{}
	for i := 0; i < 40; i++ {
		fake.templates = append(fake.templates, app.ConfigTemplate{
			ID:          fmt.Sprintf("tpl-%d", i),
			Name:        fmt.Sprintf("模板 %d", i),
			Description: "来自官方样本",
		})
	}
	a := NewEmptyApp()
	a.SetConfigService(fake)
	pressKey(a, "n")
	screen, ok := a.stack[len(a.stack)-1].(*templateScreen)
	if !ok {
		t.Fatalf("按 n 未进入模板选择屏: %T", a.stack[len(a.stack)-1])
	}
	for i := 0; i < 60; i++ {
		pressKey(a, "j")
	}
	if screen.cursor != len(screen.choices)-1 {
		t.Fatalf("连续按 j 后光标应停在最后一项，实际 %d", screen.cursor)
	}
	view := screen.View(120)
	if !containsText(view, "模板 39") {
		t.Fatalf("选中项应始终在可视区: %s", view)
	}
	if lines := strings.Count(view, "\n"); lines > a.listLimit() {
		t.Fatalf("模板列表渲染 %d 行，超出可视上限 %d", lines, a.listLimit())
	}
}

func TestTemplatePickerCancelKeepsList(t *testing.T) {
	a, fake := templateTestApp()
	pressKey(a, "n")
	pressKey(a, "esc")
	if _, ok := a.stack[len(a.stack)-1].(*configListScreen); !ok {
		t.Fatalf("Esc 应返回配置库: %T", a.stack[len(a.stack)-1])
	}
	if fake.createdTemplateID != "" || a.session != nil {
		t.Fatal("取消不应创建配置")
	}
}

func TestWizardExpandedScenariosFromExamples(t *testing.T) {
	a := testApp(t)
	a.stack = []Screen{newInboundsScreen(a)}
	pressKey(a, "w")
	if _, ok := a.stack[len(a.stack)-1].(*wizardScreen); !ok {
		t.Fatalf("按 w 未进入向导: %T", a.stack[len(a.stack)-1])
	}
	for _, name := range []string{"VMess 入站", "Trojan 入站", "Shadowsocks 入站"} {
		if !containsText(a.stack[len(a.stack)-1].View(120), name) {
			t.Errorf("向导缺少场景 %q", name)
		}
	}
	for i := 0; i < 3; i++ {
		pressKey(a, "j") // 第 4 项：VMess 入站
	}
	pressKey(a, "enter")
	entry := a.session.Working.Inbounds[1]
	if entry.Protocol != "vmess" {
		t.Fatalf("入站协议 = %q", entry.Protocol)
	}
	if entry.Settings == nil || entry.Settings.VMess == nil || len(entry.Settings.VMess.Clients) == 0 {
		t.Fatalf("VMess 场景未生成可编辑客户端: %+v", entry.Settings)
	}
	if _, ok := a.stack[len(a.stack)-1].(*inboundForm); !ok {
		t.Fatalf("生成后应进入表单: %T", a.stack[len(a.stack)-1])
	}

	a2 := testApp(t)
	a2.stack = []Screen{newOutboundsScreen(a2)}
	pressKey(a2, "w")
	for i := 0; i < 5; i++ {
		pressKey(a2, "j") // 第 6 项：Shadowsocks 出站
	}
	pressKey(a2, "enter")
	out := a2.session.Working.Outbounds[1]
	if out.Protocol != "shadowsocks" {
		t.Fatalf("出站协议 = %q", out.Protocol)
	}
	if out.Settings == nil || out.Settings.Shadowsocks == nil || out.Settings.Shadowsocks.Password != "CHANGE_ME" {
		t.Fatalf("Shadowsocks 场景未生成可编辑密码: %+v", out.Settings)
	}
}
