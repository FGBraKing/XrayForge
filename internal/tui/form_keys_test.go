package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

func updateAppWithCmds(a *App, msg tea.Msg) {
	_, cmd := a.Update(msg)
	if cmd == nil {
		return
	}
	next := cmd()
	if batch, ok := next.(tea.BatchMsg); ok {
		next = nil
		for _, sub := range batch {
			if sub == nil {
				continue
			}
			if candidate := sub(); candidate != nil {
				next = candidate
				break
			}
		}
	}
	if next != nil {
		_, _ = a.Update(next)
	}
}

func pressTab(a *App) {
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyTab})
}

func typeText(a *App, text string) {
	for _, r := range text {
		_, _ = a.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func TestProtocolFormTextInputAcceptsCharacterKeys(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":443,
		"settings":{"decryption":"none"}}],"outbounds":[]}`)
	if got := form.form.GetFocusedField().GetKey(); got != "listen" {
		t.Fatalf("初始焦点 = %q，期望 listen", got)
	}

	for i := 0; i < len("127.0.0.1"); i++ {
		pressKey(a, "backspace")
	}
	const typed = "new-endpoint"
	typeText(a, typed)
	if got := *form.values["listen"]; got != typed {
		t.Fatalf("listen = %q，期望逐字保留 %q", got, typed)
	}
	if len(a.stack) != 2 {
		t.Fatalf("输入字符导致屏幕跳转，栈深 = %d", len(a.stack))
	}

	// listen → port → protocol → tag；跨字段后字符仍不得触发屏幕快捷键。
	for i := 0; i < 3; i++ {
		pressTab(a)
	}
	if got := form.form.GetFocusedField().GetKey(); got != "tag" {
		t.Fatalf("焦点 = %q，期望 tag", got)
	}
	typeText(a, "ewndu")
	if got := *form.values["tag"]; got != "ewndu" {
		t.Fatalf("tag = %q，期望 ewndu", got)
	}
	if len(a.stack) != 2 || a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("字符键触发了非预期屏幕: %v", a.breadcrumb())
	}
}

func TestF4OpensSettingsJSONWhileInputFocused(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","listen":"127.0.0.1","port":1080,
		"tag":"before","settings":{"auth":"noauth"}}],"outbounds":[]}`)
	for i := 0; i < 3; i++ {
		pressTab(a)
	}
	typeText(a, "-edited")

	_, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyF4})
	if len(a.stack) != 3 || a.stack[len(a.stack)-1].Kind() != screenJSONEdit {
		t.Fatalf("F4 未打开 JSON 编辑屏，栈: %s", a.breadcrumb())
	}
	jsonScreen := a.stack[len(a.stack)-1].(*jsonEditScreen)
	if !strings.Contains(jsonScreen.value, `"auth"`) {
		t.Fatalf("settings JSON 内容异常: %s", jsonScreen.value)
	}

	pressKey(a, "esc")
	if got := *form.values["tag"]; got != "before-edited" {
		t.Fatalf("返回后 tag = %q，期望保留输入 before-edited", got)
	}
}

func TestItemListShortcutsStillWorkOutsideTextInputs(t *testing.T) {
	session, err := (&app.ConfigService{}).ParseSession([]byte(`{"inbounds":[
		{"protocol":"socks","tag":"one","port":1080},
		{"protocol":"http","tag":"two","port":8080}],"outbounds":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.push(newInboundsScreen(a))
	list, ok := a.stack[len(a.stack)-1].(*itemListScreen)
	if !ok {
		t.Fatalf("未打开条目列表: %T", a.stack[len(a.stack)-1])
	}

	before := list.tag(0)
	_, _ = a.Update(tea.KeyPressMsg{Code: 'J', Text: "J"})
	if list.cursor != 1 || list.tag(1) != before {
		t.Fatalf("J 未下移：cursor=%d，tag(1)=%q", list.cursor, list.tag(1))
	}
	_, _ = a.Update(tea.KeyPressMsg{Code: 'K', Text: "K"})
	if list.cursor != 0 {
		t.Fatalf("K 未上移：cursor=%d", list.cursor)
	}

	_, _ = a.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if !list.confirm {
		t.Fatal("列表 d 未进入删除确认")
	}
	_, _ = a.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})

	_, _ = a.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if len(a.session.Working.Inbounds) != 3 {
		t.Fatalf("列表 n 未新增条目，数量 = %d", len(a.session.Working.Inbounds))
	}
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("新增后未进入表单: %T", a.stack[len(a.stack)-1])
	}
}

func TestRoutingListEOpensJSONOutsideTextInputs(t *testing.T) {
	session, err := (&app.ConfigService{}).ParseSession([]byte(`{"routing":{"rules":[{"outboundTag":"direct"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.push(newRoutingScreen(a))
	_, _ = a.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if a.stack[len(a.stack)-1].Kind() != screenJSONEdit {
		t.Fatalf("路由列表 e 未打开完整 JSON: %T", a.stack[len(a.stack)-1])
	}
}

func TestFormFocusesTextInput(t *testing.T) {
	_, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","port":1,"settings":{}}],"outbounds":[]}`)
	if !formFocusesTextInput(form.form) {
		t.Fatal("Input 聚焦时应判定为文本输入")
	}
	if formFocusesTextInput(nil) {
		t.Fatal("nil 表单不应判定为文本输入")
	}
}

func TestFormTabWrapsToFirstField(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","listen":"127.0.0.1","port":1080,
		"settings":{"auth":"noauth"}}],"outbounds":[]}`)
	var first, last = form.fields[0], form.fields[0]
	for _, field := range form.fields {
		if !field.Skip() {
			last = field
		}
	}
	for i := 0; i < len(form.fields) && form.form.GetFocusedField() != last; i++ {
		pressTab(a)
	}
	if got := form.form.GetFocusedField(); got != last {
		t.Fatalf("未到达末字段: %q", got.GetKey())
	}
	pressTab(a)
	if got := form.form.GetFocusedField(); got != first {
		t.Fatalf("末字段 Tab 未循环回首字段: %q", got.GetKey())
	}
}

func TestProtocolFieldF1OpensProtocolList(t *testing.T) {
	a, form := openProtocolForm(t, `{"inbounds":[{"protocol":"socks","listen":"127.0.0.1","port":1080,
		"settings":{"auth":"noauth"}}],"outbounds":[]}`)
	if !strings.Contains(form.View(100), "F1 查看支持的协议") {
		t.Fatalf("协议字段缺少 F1 提示:\n%s", form.View(100))
	}
	for i := 0; i < 2; i++ {
		pressTab(a)
	}
	if got := form.form.GetFocusedField().GetKey(); got != "protocol" {
		t.Fatalf("焦点 = %q，期望 protocol", got)
	}
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyF1})
	list, ok := a.stack[len(a.stack)-1].(*protocolListScreen)
	if !ok {
		t.Fatalf("F1 未打开协议清单: %T", a.stack[len(a.stack)-1])
	}
	view := list.View(100)
	for _, want := range []string{"vless", "wireguard", "支持（有表单）", "Xray 清单存在，未支持"} {
		if !strings.Contains(view, want) {
			t.Errorf("协议清单缺少 %q:\n%s", want, view)
		}
	}
	pressKey(a, "esc")
	if len(a.stack) != 2 || a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("Esc 未返回协议表单: %s", a.breadcrumb())
	}
}

func TestCtrlGWithoutListsKeepsFooterAndMessage(t *testing.T) {
	session, err := (&app.ConfigService{}).ParseSession([]byte(`{"inbounds":[],"outbounds":[{"protocol":"freedom","settings":{}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.openOutbound(0)
	form := a.stack[len(a.stack)-1].(*protocolForm)
	if len(form.lists) != 0 {
		t.Fatalf("freedom 不应有可编辑列表: %d", len(form.lists))
	}
	pressCtrl(a, 'g')
	if a.message != "该协议没有可编辑的条目列表" {
		t.Fatalf("提示 = %q", a.message)
	}
	lines := normalizedLines(a.View().Content)
	view := strings.Join(lines, "\n")
	if !strings.Contains(view, form.Footer()) || !strings.Contains(view, "Ctrl+G 条目列表") {
		t.Fatalf("消息替换了操作提示:\n%s", view)
	}
	if got := lines[len(lines)-1]; got != a.message {
		t.Fatalf("末行 = %q，期望消息 %q", got, a.message)
	}
}
