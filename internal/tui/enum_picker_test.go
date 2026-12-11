package tui

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	apppkg "XrayForge/internal/app"
	"XrayForge/internal/domain"
)

func focusFormKey(a *App, form *huh.Form, key string) {
	for i := 0; i < 24; i++ {
		if focusedFieldKey(form) == key {
			return
		}
		pressTab(a)
	}
	panic("无法聚焦字段: " + key)
}

func selectPickerValue(t *testing.T, a *App, want string) {
	t.Helper()
	picker, ok := a.stack[len(a.stack)-1].(*valuePickerScreen)
	if !ok {
		t.Fatalf("F1 未打开选值屏: %T", a.stack[len(a.stack)-1])
	}
	index := -1
	for i, choice := range picker.choices {
		if choice.value == want {
			index = i
			break
		}
	}
	if index < 0 {
		t.Fatalf("选值屏缺少 %q: %+v", want, picker.choices)
	}
	delta := index - picker.cursor
	if delta > 0 {
		for i := 0; i < delta; i++ {
			pressKey(a, "j")
		}
	} else {
		for i := 0; i < -delta; i++ {
			pressKey(a, "k")
		}
	}
	pressKey(a, "enter")
}

func TestEnumChoicesFromDeclaredSpec(t *testing.T) {
	flow := enumChoices(domain.VLESSOutboundSpec, "flow")
	if want := []string{"", "xtls-rprx-vision", "xtls-rprx-vision-udp443"}; !reflect.DeepEqual(flow, want) {
		t.Fatalf("flow 可选值 = %v，期望 %v", flow, want)
	}
	network := enumChoices(domain.StreamSettingsSpec, "network")
	for _, removed := range []string{"h2", "h3", "http", "quic"} {
		for _, value := range network {
			if value == removed {
				t.Errorf("network 不应展示已移除值 %q", removed)
			}
		}
	}
	if got := enumChoices(domain.SniffingSpec, "destOverride"); got != nil {
		t.Fatalf("ShapeRaw 字段不应提供单选: %v", got)
	}
	if got := enumChoices(domain.LogSpec, "notAField"); got != nil {
		t.Fatalf("未知字段不应提供可选值: %v", got)
	}
}

func TestProtocolFormEnumPickerWritesValue(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"shadowsocks","settings":{"method":"chacha20-ietf-poly1305","password":"x"}}],"outbounds":[]}`)
	want := ""
	for _, value := range enumChoices(domain.ShadowsocksInboundSpec, "method") {
		if value != "" && value != "chacha20-ietf-poly1305" {
			want = value
			break
		}
	}
	if want == "" {
		t.Fatal("Shadowsocks method 声明表缺少可选值")
	}
	focusFormKey(a, form.form, "settings.method")
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, want)
	if got := *form.values["settings.method"]; got != want {
		t.Fatalf("表单值 = %q，期望 %q", got, want)
	}
	pressKey(a, "ctrl+s")
	if got := string(a.session.Working.Inbounds[0].Settings.Shadowsocks.Cipher); got != want {
		t.Fatalf("提交后 method = %q", got)
	}
}

func TestScalarAndSegmentEnumPickers(t *testing.T) {
	session, err := (&apppkg.ConfigService{}).ParseSession([]byte(`{"log":{"loglevel":"warning"},"routing":{"domainStrategy":"AsIs"}}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	scalar := newScalarForm(a, "log", session.Working.Log, domain.LogSpec)
	a.stack = []Screen{scalar}
	focusFormKey(a, scalar.form, "logLevel")
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, "debug")
	pressKey(a, "esc")
	if got := string(session.Working.Log.LogLevel); got != "debug" {
		t.Fatalf("logLevel = %q", got)
	}

	segment := newSegmentForm(a, "routing", session.Working.Routing, domain.RoutingSpec, nil)
	a.stack = []Screen{segment}
	focusFormKey(a, segment.form, "domainStrategy")
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, "IPOnDemand")
	pressKey(a, "esc")
	if got, ok := session.Working.Routing.DomainStrategy.Value(); !ok || got != "IPOnDemand" {
		t.Fatalf("domainStrategy = %q, %v", got, ok)
	}
}

func TestStreamEnumPicker(t *testing.T) {
	session, err := (&apppkg.ConfigService{}).ParseSession([]byte(`{"inbounds":[{"protocol":"vless","settings":{},"streamSettings":{"network":"tcp"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	stream := newStreamScalarForm(a, domain.ProtocolInbound, 0, "network")
	a.stack = []Screen{stream}
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, "ws")
	pressKey(a, "esc")
	got := a.session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if got == nil {
		t.Fatal("streamSettings 未写入")
	}
	if text, ok := optionalStringFromValue(reflect.ValueOf(got).Elem().FieldByName("Network")); !ok || text != "ws" {
		t.Fatalf("network = %q, %v", text, ok)
	}
}

func TestEntryFormEnumPicker(t *testing.T) {
	a, _ := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","settings":{"users":[{"id":"aaaaaaaabbbbccccddddeeeeffff0000","flow":""}]}}],"outbounds":[]}`)
	pressCtrl(a, 'g')
	entryList, ok := a.stack[len(a.stack)-1].(*entryListScreen)
	if !ok {
		t.Fatalf("Ctrl+G 未打开条目列表: %T", a.stack[len(a.stack)-1])
	}
	_ = entryList
	pressKey(a, "enter")
	entryForm, ok := a.stack[len(a.stack)-1].(*entryFormScreen)
	if !ok {
		t.Fatalf("未打开条目表单: %T", a.stack[len(a.stack)-1])
	}
	focusFormKey(a, entryForm.form, "flow")
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	selectPickerValue(t, a, "xtls-rprx-vision")
	pressKey(a, "esc")
	if got := a.session.Working.Inbounds[0].Settings.VLESS.Users[0].Flow; got != "xtls-rprx-vision" {
		t.Fatalf("flow = %q", got)
	}
}

func TestEnumPickerNoChoicesKeepsValue(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","settings":{"auth":"noauth"}}],"outbounds":[]}`)
	focusFormKey(a, form.form, "tag")
	before := *form.values["tag"]
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	if !strings.Contains(a.message, "没有可选值") {
		t.Fatalf("提示不正确: %q", a.message)
	}
	if *form.values["tag"] != before {
		t.Fatal("无可选值字段不应修改值")
	}
	if _, ok := a.stack[len(a.stack)-1].(*inboundForm); !ok {
		t.Fatalf("不应打开选值屏: %T", a.stack[len(a.stack)-1])
	}
}
