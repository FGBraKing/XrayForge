package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	apppkg "XrayForge/internal/app"
	"XrayForge/internal/domain"
)

func rawObjectTestApp(t *testing.T) *App {
	t.Helper()
	session, err := (&apppkg.ConfigService{}).ParseSession([]byte(`{"inbounds":[{"protocol":"vless",
		"settings":{"decryption":"none"},
		"streamSettings":{"network":"ws","security":"tls","tlsSettings":{
			"serverName":"example.com","certificates":[{"certificateFile":"/a.pem"}],
			"allowInsecure":false,"x-extra":"keep"}}}],"outbounds":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return a
}

// 传输子对象不再直接打开原始 JSON，而是按顶层键展开为字段。
func TestStreamRawFieldOpensStructuredEditor(t *testing.T) {
	a := rawObjectTestApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	index := -1
	for i, name := range stream.visibleFields() {
		if name == "tlsSettings" {
			index = i
			break
		}
	}
	if index < 0 {
		t.Fatalf("tlsSettings 不在可见字段中：%v", stream.visibleFields())
	}
	stream.cursor = index
	pressKey(a, "enter")
	screen, ok := a.stack[len(a.stack)-1].(*rawObjectScreen)
	if !ok {
		t.Fatalf("Enter 未进入结构化子对象编辑器：%T", a.stack[len(a.stack)-1])
	}
	view := stripANSI(screen.View(120))
	for _, want := range []string{"serverName", "certificates", "allowInsecure", "x-extra", "string", "array"} {
		if !strings.Contains(view, want) {
			t.Fatalf("结构化视图缺少 %q：\n%s", want, view)
		}
	}
	if strings.Contains(view, `"serverName": "example.com"`) {
		t.Fatalf("不应直接展示整块原始 JSON：\n%s", view)
	}
}

func TestRawObjectEditKeepsUnknownKeys(t *testing.T) {
	a := rawObjectTestApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	stream.cursor = indexOfField(stream.visibleFields(), "tlsSettings")
	pressKey(a, "enter")
	if _, ok := a.stack[len(a.stack)-1].(*rawObjectScreen); !ok {
		t.Fatalf("未进入结构化子对象编辑器：%T", a.stack[len(a.stack)-1])
	}

	pressKey(a, "enter") // serverName
	valueForm, ok := a.stack[len(a.stack)-1].(*rawValueForm)
	if !ok {
		t.Fatalf("标量键未进入单值表单：%T", a.stack[len(a.stack)-1])
	}
	valueForm.value = "other.example"
	pressKey(a, "enter")
	if _, ok := a.stack[len(a.stack)-1].(*rawObjectScreen); !ok {
		t.Fatalf("保存后未返回结构化编辑器：%T", a.stack[len(a.stack)-1])
	}
	raw := a.session.RawFieldJSON(a.session.ExistingStreamSettings(domain.ProtocolInbound, 0), "TLSSettings")
	if !strings.Contains(raw, `"serverName": "other.example"`) || !strings.Contains(raw, `"x-extra": "keep"`) {
		t.Fatalf("字段写回或未知键保留失败：\n%s", raw)
	}

	// 新增键
	pressKey(a, "n")
	if _, ok := a.stack[len(a.stack)-1].(*rawObjectAddScreen); !ok {
		t.Fatalf("n 未打开新增键表单：%T", a.stack[len(a.stack)-1])
	}
	typeText(a, "customPort")
	pressTab(a)
	typeText(a, "8443")
	pressKey(a, "enter")
	screen := a.stack[len(a.stack)-1].(*rawObjectScreen)
	if indexOfEntry(screen.entries, "customPort") < 0 {
		t.Fatalf("新增键未出现在列表：%#v", screen.entries)
	}

	// 删除未知键
	screen.cursor = indexOfEntry(screen.entries, "x-extra")
	pressKey(a, "d")
	if _, ok := a.stack[len(a.stack)-1].(*confirmScreen); !ok {
		t.Fatalf("d 未进入确认：%T", a.stack[len(a.stack)-1])
	}
	pressKey(a, "y")
	screen = a.stack[len(a.stack)-1].(*rawObjectScreen)
	if indexOfEntry(screen.entries, "x-extra") >= 0 {
		t.Fatalf("删除后仍存在 x-extra：%#v", screen.entries)
	}
	raw = a.session.RawFieldJSON(a.session.ExistingStreamSettings(domain.ProtocolInbound, 0), "TLSSettings")
	if strings.Contains(raw, "x-extra") || !strings.Contains(raw, "customPort") {
		t.Fatalf("删除影响了其他键：\n%s", raw)
	}
}

func TestRawObjectFullJSONFallback(t *testing.T) {
	a := rawObjectTestApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	stream.cursor = indexOfField(stream.visibleFields(), "tlsSettings")
	pressKey(a, "enter")
	pressKey(a, "e")
	screen, ok := a.stack[len(a.stack)-1].(*jsonEditScreen)
	if !ok {
		t.Fatalf("e 未打开完整 JSON 编辑器：%T", a.stack[len(a.stack)-1])
	}
	if !strings.Contains(screen.value, "serverName") {
		t.Fatalf("完整 JSON 未带入当前内容：\n%s", screen.value)
	}
}

func indexOfField(fields []string, want string) int {
	for i, field := range fields {
		if field == want {
			return i
		}
	}
	return -1
}

func indexOfEntry(entries []apppkg.RawObjectEntry, key string) int {
	for i, entry := range entries {
		if entry.Key == key {
			return i
		}
	}
	return -1
}
