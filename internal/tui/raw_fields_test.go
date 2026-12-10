package tui

import (
	"strings"
	"testing"

	apppkg "XrayForge/internal/app"
	"XrayForge/internal/domain"
)

func TestRawFieldSpecsCoverEveryStreamObject(t *testing.T) {
	for _, group := range streamFieldGroups() {
		for _, name := range group.fields {
			spec, ok := domain.StreamSettingsSpec.Field(name)
			if !ok || spec.Shape != domain.ShapeRaw || name == "address" {
				continue
			}
			if _, ok := domain.RawObjectSpecForGoName(spec.GoName); !ok {
				t.Errorf("Raw 字段 %s 缺少子对象声明", name)
			}
		}
	}
}

func TestRawNestedCertificateArrayEditing(t *testing.T) {
	a := rawObjectTestApp(t)
	session := a.session
	stream := session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := session.SetRawField(stream, "TLSSettings", `{"certificates":[{"certificateFile":"/a.pem","keyFile":"/a.key"}],"serverName":"example.com"}`); err != nil {
		t.Fatal(err)
	}
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	list := a.stack[len(a.stack)-1].(*streamScreen)
	list.cursor = indexOfField(list.visibleFields(), "tlsSettings")
	pressKey(a, "enter")
	screen := a.stack[len(a.stack)-1].(*rawObjectScreen)

	screen.cursor = indexOfRawEntry(screen.entries, "certificates")
	pressKey(a, "enter")
	screen = a.stack[len(a.stack)-1].(*rawObjectScreen)
	if len(screen.path) != 1 || screen.entries[0].Kind != "object" {
		t.Fatalf("未进入 certificates 数组：path=%v entries=%#v", screen.path, screen.entries)
	}
	pressKey(a, "enter") // [0]
	screen = a.stack[len(a.stack)-1].(*rawObjectScreen)
	if got := screen.nodeTitle(); !strings.HasSuffix(got, "certificates.[0]") {
		t.Fatalf("节点标题 = %q", got)
	}
	if indexOfRawEntry(screen.entries, "certificateFile") < 0 || indexOfRawEntry(screen.entries, "keyFile") < 0 {
		t.Fatalf("证书对象字段未展开：%#v", screen.entries)
	}
	screen.cursor = indexOfRawEntry(screen.entries, "usage")
	if screen.cursor < 0 {
		// 未设置的键不会自动出现；通过 n 新增以验证枚举。
		pressKey(a, "n")
		add := a.stack[len(a.stack)-1].(*rawObjectAddScreen)
		add.key = "usage"
		add.value = `"verify"`
		if !add.commit() {
			t.Fatalf("新增 usage 失败：%s", add.message)
		}
		a.pop()
		screen = a.stack[len(a.stack)-1].(*rawObjectScreen)
		screen.cursor = indexOfRawEntry(screen.entries, "usage")
	}
	pressKey(a, "enter")
	if _, ok := a.stack[len(a.stack)-1].(*valuePickerScreen); !ok {
		t.Fatalf("usage 未打开枚举选择器：%T", a.stack[len(a.stack)-1])
	}
}

func TestRawStringArrayEditsElementAsText(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "TLSSettings", `{"alpn":["h2"]}`); err != nil {
		t.Fatal(err)
	}
	a.push(newRawObjectScreen(a, "tls", func() any { return stream }, func() any { return stream }, "TLSSettings"))
	screen := a.stack[len(a.stack)-1].(*rawObjectScreen)
	screen.cursor = 0
	pressKey(a, "enter") // alpn
	screen = a.stack[len(a.stack)-1].(*rawObjectScreen)
	if len(screen.entries) != 1 || screen.entries[0].Value != "h2" {
		t.Fatalf("alpn 数组未展开：%#v", screen.entries)
	}
	pressKey(a, "enter") // [0]
	if _, ok := a.stack[len(a.stack)-1].(*rawValueForm); !ok {
		t.Fatalf("字符串元素未进入文本编辑：%T", a.stack[len(a.stack)-1])
	}
}

func TestRawSecretAndUnknownFieldDisplay(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "REALITYSettings", `{"privateKey":"secret-value","x-custom":{"a":1}}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "reality", func() any { return stream }, func() any { return stream }, "REALITYSettings")
	screen.cursor = indexOfRawEntry(screen.entries, "x-custom")
	view := stripANSI(screen.View(120))
	if strings.Contains(view, "secret-value") || !strings.Contains(view, "********") {
		t.Fatalf("私钥未掩码：\n%s", view)
	}
	if !strings.Contains(view, "未登记的键") {
		t.Fatalf("未知键缺少提示：\n%s", view)
	}
}

func TestRawFinalMaskAndQuicParamsEditing(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "FinalMask", `{"tcp":[{"type":"fragment","settings":{"packets":"tlshello"}}],"quicParams":{"congestion":"bbr"}}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "finalmask", func() any { return stream }, func() any { return stream }, "FinalMask")
	a.push(screen)
	if indexOfRawEntry(screen.entries, "tcp") < 0 || indexOfRawEntry(screen.entries, "quicParams") < 0 {
		t.Fatalf("finalmask 顶层未展开：%#v", screen.entries)
	}
	screen.cursor = indexOfRawEntry(screen.entries, "tcp")
	pressKey(a, "enter") // tcp 数组
	pressKey(a, "enter") // [0]
	screen = a.stack[len(a.stack)-1].(*rawObjectScreen)
	if indexOfRawEntry(screen.entries, "type") < 0 || indexOfRawEntry(screen.entries, "settings") < 0 {
		t.Fatalf("mask 未展开：%#v", screen.entries)
	}
}

func TestRawNestedSecretArrayElementStaysMasked(t *testing.T) {
	a := rawObjectTestApp(t)
	stream := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := a.session.SetRawField(stream, "TLSSettings", `{"certificates":[{"key":["SECRET-PEM"]}]}`); err != nil {
		t.Fatal(err)
	}
	screen := newRawObjectScreen(a, "tls", func() any { return stream }, func() any { return stream }, "TLSSettings")
	screen.path = []apppkg.RawPathStep{apppkg.RawKey("certificates"), apppkg.RawIndex(0), apppkg.RawKey("key")}
	screen.pathLabels = []string{"certificates", "[0]", "key"}
	screen.reload()
	if len(screen.entries) != 1 {
		t.Fatalf("key 数组未展开：%#v", screen.entries)
	}
	spec, ok := screen.fieldSpec(screen.entries[0])
	if !ok || !spec.Secret {
		t.Fatalf("嵌套私钥数组元素丢失 Secret 标记：%#v ok=%v", spec, ok)
	}
	if view := stripANSI(screen.View(120)); strings.Contains(view, "SECRET-PEM") || !strings.Contains(view, "********") {
		t.Fatalf("嵌套私钥未掩码：\n%s", view)
	}
}

func indexOfRawEntry(entries []apppkg.RawObjectEntry, key string) int {
	for i, entry := range entries {
		if entry.Key == key {
			return i
		}
	}
	return -1
}
