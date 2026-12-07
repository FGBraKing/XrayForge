package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/validation"
)

func testApp(t *testing.T) *App {
	t.Helper()
	svc := &app.ConfigService{}
	session, err := svc.ParseSession([]byte(`{
  "inbounds": [{"protocol":"vless","listen":"0.0.0.0","port":443,
    "settings":{"decryption":"none"},"tag":"vless-in"}],
  "outbounds": [{"protocol":"freedom","settings":{},"tag":"direct"}]
}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return a
}

func keyMsg(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "ctrl+q":
		return tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl}
	case "ctrl+s":
		return tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	case "ctrl+v":
		return tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}
	case "ctrl+p":
		return tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	default:
		return tea.KeyPressMsg{Code: rune(name[0]), Text: name}
	}
}

func pressKey(a *App, name string) { _, _ = a.Update(keyMsg(name)) }

func TestNavigationAndDraftPreservedOnEsc(t *testing.T) {
	a := testApp(t)
	pressKey(a, "enter") // overview -> inbounds
	if a.stack[len(a.stack)-1].Kind() != screenInbounds {
		t.Fatalf("未进入入站列表: %v", a.stack)
	}
	pressKey(a, "enter") // -> form
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("未进入表单")
	}
	form := a.stack[len(a.stack)-1].(*inboundForm)
	if len(form.values) < 4 {
		t.Fatalf("声明表生成的字段过少: %d", len(form.values))
	}
	*form.values["tag"] = "draft-tag"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	pressKey(a, "esc")
	if a.stack[len(a.stack)-1].Kind() != screenInbounds {
		t.Fatal("Esc 应返回列表")
	}
	tag, _ := a.session.Working.Inbounds[0].Tag.Value()
	if tag != "draft-tag" {
		t.Fatalf("Esc 后草稿丢失，tag=%q", tag)
	}
	pressKey(a, "enter")
	form = a.stack[len(a.stack)-1].(*inboundForm)
	if *form.values["tag"] != "draft-tag" {
		t.Fatalf("再次进入未看到草稿: %q", *form.values["tag"])
	}
	pressKey(a, "esc")
	t.Logf("before u: top=%v msg=%q", a.stack[len(a.stack)-1].Kind(), a.message)
	pressKey(a, "u")
	t.Logf("after u: msg=%q", a.message)
	tag, _ = a.session.Working.Inbounds[0].Tag.Value()
	if tag != "vless-in" {
		t.Fatalf("u 未还原: %q", tag)
	}
}

func TestIssueListJumpToInbound(t *testing.T) {
	a := testApp(t)
	a.pushIssues([]validation.Issue{{
		Severity: validation.SeverityError, Code: "field.required",
		Path: "$.inbounds[0].settings.decryption", Message: "缺少 decryption",
	}})
	pressKey(a, "enter")
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("Enter 未跳到表单，栈顶 %v", a.stack[len(a.stack)-1].Kind())
	}
}

func TestExitThreeWayChoices(t *testing.T) {
	a := testApp(t)
	a.session.MarkDirty()
	pressKey(a, "ctrl+q")
	if a.stack[len(a.stack)-1].Kind() != screenExitConfirm {
		t.Fatal("有修改时 Ctrl+Q 应弹三选一")
	}
	pressKey(a, "esc")
	if a.stack[len(a.stack)-1].Kind() == screenExitConfirm {
		t.Fatal("取消应关闭确认框")
	}
	pressKey(a, "ctrl+q")
	pressKey(a, "right") // 放弃修改
	pressKey(a, "enter")
	if !a.quitting {
		t.Fatal("放弃修改应退出")
	}
}

func TestSaveUsesInjectedService(t *testing.T) {
	a := testApp(t)
	called := false
	a.SetSaveFunc(func(*app.Session) error { called = true; return nil })
	pressKey(a, "ctrl+s")
	if !called || a.message != "已保存" {
		t.Fatalf("save called=%v message=%q", called, a.message)
	}
}

func TestResizeAndChineseLabels(t *testing.T) {
	a := testApp(t)
	for _, size := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		a.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := a.View().Content
		if !strings.Contains(view, "XrayForge") {
			t.Errorf("%v 输出缺少标题", size)
		}
	}
	pressKey(a, "enter")
	pressKey(a, "enter")
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	view := a.View().Content
	if !strings.Contains(view, "inbounds[0]") {
		t.Errorf("表单标题缺失:\n%s", view)
	}
}
