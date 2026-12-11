package tui

import (
	"testing"

	"XrayForge/internal/domain"
)

func TestStreamAddressAndPortStructuredEditing(t *testing.T) {
	a := rawObjectTestApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	list := a.stack[len(a.stack)-1].(*streamScreen)
	for _, name := range []string{"address", "port", "method", "finalmask"} {
		if !containsString(streamEditableFields(), name) {
			t.Fatalf("传输列表缺少 %s", name)
		}
	}

	list.cursor = indexOfField(list.visibleFields(), "address")
	pressKey(a, "enter")
	form, ok := a.stack[len(a.stack)-1].(*streamValueForm)
	if !ok {
		t.Fatalf("address 未进入专用表单：%T", a.stack[len(a.stack)-1])
	}
	form.value = "10.0.0.8"
	pressKey(a, "enter")
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if got := list.scalarValue("address"); got != "10.0.0.8" {
		t.Fatalf("address = %q", got)
	}

	list.cursor = indexOfField(list.visibleFields(), "port")
	pressKey(a, "enter")
	form = a.stack[len(a.stack)-1].(*streamValueForm)
	form.value = "8443"
	pressKey(a, "enter")
	if stream.Port != 8443 {
		t.Fatalf("port = %d", stream.Port)
	}

	list.cursor = indexOfField(list.visibleFields(), "port")
	pressKey(a, "enter")
	form = a.stack[len(a.stack)-1].(*streamValueForm)
	form.value = "70000"
	if err := form.commit(); err == nil {
		t.Fatal("越界端口应报错")
	}
}

func TestProtocolFormStreamEntryOpensStreamScreen(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","settings":{"auth":"noauth"}}],"outbounds":[]}`)
	focusFormKey(a, form.form, "stream")
	pressKey(a, "enter")
	if _, ok := a.stack[len(a.stack)-1].(*streamScreen); !ok {
		t.Fatalf("传输入口 Enter 未打开传输设置：%T", a.stack[len(a.stack)-1])
	}
}
