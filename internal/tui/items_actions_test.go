package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

func newItemListForTest(t *testing.T, cfg string, kind int) (*App, *itemListScreen) {
	t.Helper()
	session, err := (&app.ConfigService{}).ParseSession([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if kind == 0 {
		a.push(newInboundsScreen(a))
	} else {
		a.push(newOutboundsScreen(a))
	}
	return a, a.stack[len(a.stack)-1].(*itemListScreen)
}

func TestDuplicateOutboundFromListOpensCloneAndWarnsBalancer(t *testing.T) {
	a, list := newItemListForTest(t, `{"outbounds":[
		{"protocol":"vless","tag":"proxy-a","settings":{"address":"example.com","port":443,"id":"`+testUUIDA+`","encryption":"none"}}
	],"routing":{"balancers":[{"tag":"b1","selector":["proxy-"]}]}}`, 1)

	_, _ = a.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	if len(a.session.Working.Outbounds) != 2 || list.cursor != 1 {
		t.Fatalf("复制后数量=%d，光标=%d", len(a.session.Working.Outbounds), list.cursor)
	}
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("复制后未打开副本表单: %T", a.stack[len(a.stack)-1])
	}
	if tag, _ := a.session.Working.Outbounds[1].Tag.Value(); tag != "proxy-a-copy" {
		t.Fatalf("副本 tag = %q", tag)
	}
	if !strings.Contains(a.appMessageForTest(), "b1") {
		t.Fatalf("缺少前缀 balancer 警告: %q", a.appMessageForTest())
	}
}

func TestDeleteOutboundConfirmationListsReferences(t *testing.T) {
	a, list := newItemListForTest(t, `{"outbounds":[
		{"protocol":"vless","tag":"proxy-a","settings":{}},
		{"protocol":"freedom","tag":"direct"}
	],"routing":{"rules":[{"ruleTag":"to-proxy","outboundTag":"proxy-a"}],"balancers":[
		{"tag":"pool","selector":["proxy-"]},{"tag":"fallback","selector":["none-"],"fallbackTag":"proxy-a"}
	]}}`, 1)

	_, _ = a.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if !list.confirm {
		t.Fatal("未进入删除确认")
	}
	view := list.View(120)
	for _, want := range []string{"routing.rules[0]", "to-proxy", "pool", "fallback", "以下本地引用将悬空"} {
		if !strings.Contains(view, want) {
			t.Errorf("确认框缺少 %q：\n%s", want, view)
		}
	}

	_, _ = a.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if len(a.session.Working.Outbounds) != 1 {
		t.Fatalf("确认后 outbound 数量 = %d", len(a.session.Working.Outbounds))
	}
	issues := a.session.ValidateLocal()
	found := false
	for _, issue := range issues {
		if issue.Code == "reference.unknown_outbound_tag" && strings.Contains(issue.Path, "routing.rules[0]") {
			found = true
		}
	}
	if !found {
		t.Fatalf("删除后未出现预期悬空引用: %#v", issues)
	}
}

func TestDeleteInboundConfirmationListsInboundRulesOnly(t *testing.T) {
	_, list := newItemListForTest(t, `{"inbounds":[{"protocol":"socks","tag":"in-a","port":1080}],
		"outbounds":[{"protocol":"freedom","tag":"direct"}],
		"routing":{"rules":[{"inboundTag":["in-a"],"outboundTag":"direct"}],"balancers":[{"tag":"b","selector":["direct"]}]}}`, 0)
	_, _ = list.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	view := list.View(120)
	if !strings.Contains(view, "routing.rules[0]") {
		t.Fatalf("缺少 inbound 规则引用：\n%s", view)
	}
	if strings.Contains(view, "balancer b") {
		t.Fatalf("inbound 不应显示 balancer 引用：\n%s", view)
	}
}

func TestVLESSOutboundShowsSingleUserNote(t *testing.T) {
	session, err := (&app.ConfigService{}).ParseSession([]byte(`{"outbounds":[{"protocol":"vless","tag":"out","settings":{"id":"` + testUUIDA + `"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.openOutbound(0)
	form := a.stack[len(a.stack)-1].(*protocolForm)
	if len(form.lists) != 0 {
		t.Fatalf("VLESS outbound 不应出现 clients 列表: %#v", form.lists)
	}
	if !strings.Contains(form.View(120), "VLESS 出站为单用户") {
		t.Fatalf("缺少单用户说明：\n%s", form.View(120))
	}
}

func TestVLESSClientsOverrideNoteShownForEmptyClients(t *testing.T) {
	_, form := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","tag":"in","settings":{
		"decryption":"none","users":[{"id":"`+testUUIDA+`"}],"clients":[]}}],"outbounds":[]}`)
	if !strings.Contains(form.View(120), "clients 当前覆盖 users") {
		t.Fatalf("空 clients 也应提示覆盖：\n%s", form.View(120))
	}
}

// appMessageForTest 读取根模型消息；测试包与 App 同包，避免扩大生产接口。
func (a *App) appMessageForTest() string { return a.message }
