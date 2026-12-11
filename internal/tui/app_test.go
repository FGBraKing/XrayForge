package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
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
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+q":
		return tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl}
	case "ctrl+s":
		return tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	case "ctrl+v":
		return tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}
	case "ctrl+k":
		return tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}
	case "ctrl+p":
		return tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	case "f2":
		return tea.KeyPressMsg{Code: tea.KeyF2}
	case "f4":
		return tea.KeyPressMsg{Code: tea.KeyF4}
	case "f5":
		return tea.KeyPressMsg{Code: tea.KeyF5}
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
		if !strings.Contains(view, "XrayForge") || !strings.Contains(view, "配置总览") {
			t.Errorf("%v 输出缺少标题或面包屑", size)
		}
		if !strings.Contains(view, "Ctrl+V") {
			t.Errorf("%v 输出缺少底部提示", size)
		}
		if lines := strings.Count(view, "\n") + 1; lines > size[1] {
			t.Errorf("%v 输出 %d 行，超过终端高度", size, lines)
		}
		for _, line := range strings.Split(view, "\n") {
			if lipgloss.Width(line) > size[0] {
				t.Errorf("%v 有超出宽度的行: %q", size, line)
				break
			}
		}
	}
	a.Update(tea.WindowSizeMsg{Width: 79, Height: 23})
	if !strings.Contains(a.View().Content, "终端过小") {
		t.Error("低于 80×24 应显示窄屏提示")
	}
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressKey(a, "enter")
	pressKey(a, "enter")
	if !strings.Contains(a.View().Content, "inbounds[0] · vless") {
		t.Error("表单标题缺失")
	}
}

func TestBreadcrumbShowsStackPath(t *testing.T) {
	a := testApp(t)
	if !strings.Contains(a.View().Content, "XrayForge") || !strings.Contains(a.View().Content, "配置总览") {
		t.Fatalf("根屏幕缺少面包屑: %s", a.View().Content)
	}
	pressKey(a, "enter")
	if !strings.Contains(a.View().Content, "配置总览 › inbounds") {
		t.Fatalf("进入段后面包屑错误: %s", a.View().Content)
	}
	pressKey(a, "enter")
	if !strings.Contains(a.View().Content, "inbounds[0] · vless") {
		t.Fatalf("表单面包屑缺少条目: %s", a.View().Content)
	}
}

func TestHelpPanelMatchesKeys(t *testing.T) {
	view := helpText()
	for _, h := range keyHints() {
		if !strings.Contains(view, h.label) || !strings.Contains(view, h.desc) {
			t.Errorf("帮助面板缺少按键 %s（%s）", h.label, h.desc)
		}
	}
	if !strings.Contains(footerIssues, "r 重新校验") {
		t.Errorf("校验面板提示与 r 绑定不一致: %q", footerIssues)
	}
}

func TestGlobalKeyBindingsConsistent(t *testing.T) {
	a := testApp(t)
	screens := []Screen{
		newOverviewScreen(a), newInboundsScreen(a), newOutboundsScreen(a),
		newRoutingScreen(a), newDNSScreen(a), newSniffingListScreen(a),
		newConfigListScreen(a), newSettingsScreen(a), newExportScreen(a),
		newPolicyLevelsScreen(a), newBalancerListScreen(a),
		newUnknownFieldsScreen(a, []string{"demo"}),
		&issuesScreen{app: a}, &previewScreen{app: a}, &helpScreen{app: a},
		&exitConfirmScreen{app: a},
	}
	for _, s := range screens {
		label := screenLabel(s.Kind())
		if label == "" || label == "屏幕" {
			t.Errorf("%T 的面包屑标签未登记", s)
		}
		if strings.TrimSpace(s.Footer()) == "" {
			t.Errorf("%T 没有底部提示", s)
		}
	}
	for _, k := range []string{keyQuit, keySave, keyValidate, keyPreview, keyExport, keyHelp, keyBack} {
		found := false
		for _, h := range keyHints() {
			if h.key == k {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("全局按键 %s 未登记到 keyHints", k)
		}
	}
}

func TestUnknownFieldViewerReadOnly(t *testing.T) {
	a := testApp(t)
	if err := a.session.SetProtocolSettingsJSON(domain.ProtocolInbound, 0,
		`{"decryption":"none","futureKey":1}`); err != nil {
		t.Fatal(err)
	}
	pressKey(a, "enter")
	pressKey(a, "enter")
	form := a.stack[len(a.stack)-1].(*inboundForm)
	found := false
	for _, k := range form.unknown {
		if k == "futureKey" {
			found = true
		}
	}
	if !found {
		t.Fatalf("未知键未进入表单: %v", form.unknown)
	}
	if !strings.Contains(form.Footer(), "F2") {
		t.Fatalf("表单未提供 F2 入口: %s", form.Footer())
	}
	pressKey(a, "f2")
	if _, ok := a.stack[len(a.stack)-1].(*unknownFieldsScreen); !ok {
		t.Fatalf("F2 未打开未支持字段查看器: %T", a.stack[len(a.stack)-1])
	}
	viewer := a.View().Content
	if !strings.Contains(viewer, "futureKey") || !strings.Contains(viewer, "只读") {
		t.Fatalf("查看器内容不正确: %s", viewer)
	}
	if strings.Contains(viewer, "编辑") || strings.Contains(viewer, "保存") {
		t.Fatalf("查看器不应提供写回入口: %s", viewer)
	}
}

func TestDefaultHintOnlyWhenVerified(t *testing.T) {
	if got := fieldDescription(domain.FieldSpec{Verified: true, Default: "noauth"}); got != "Xray 默认值：noauth" {
		t.Fatalf("已核实默认值提示错误: %q", got)
	}
	if got := fieldDescription(domain.FieldSpec{Verified: false, Default: "guess"}); got != "" {
		t.Fatalf("未核实字段不应展示默认值: %q", got)
	}
	svc := &app.ConfigService{}
	session, err := svc.ParseSession([]byte(`{"inbounds":[{"protocol":"socks","listen":"127.0.0.1","port":1080,"settings":{"auth":"noauth"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	pressKey(a, "enter")
	pressKey(a, "enter")
	if !strings.Contains(a.View().Content, "Xray 默认值：noauth") {
		t.Fatalf("socks.auth 未显示已核实默认值: %s", a.View().Content)
	}
}

func TestOverviewOmitsUnverifiedCountWhenAllVerified(t *testing.T) {
	a := testApp(t)
	if strings.Contains(a.View().Content, "未核实 ") {
		t.Fatalf("全部字段已核实时总览不应显示未核实计数: %s", a.View().Content)
	}
}

func TestPreviewSearchAndScroll(t *testing.T) {
	a := testApp(t)
	pv := &previewScreen{app: a, text: strings.TrimSuffix(strings.Repeat("line\n", 40), "\n")}
	a.push(pv)
	pressKey(a, "down")
	if pv.offset != 1 {
		t.Fatalf("下移后 offset=%d", pv.offset)
	}
	pressKey(a, "pgdown")
	if pv.offset <= 1 {
		t.Fatalf("翻页后 offset=%d", pv.offset)
	}
	pressKey(a, "/")
	if !pv.searching {
		t.Fatal("/ 未进入搜索")
	}
	for _, r := range "line" {
		pressKey(a, string(r))
	}
	pressKey(a, "enter")
	if pv.searching || pv.query != "line" {
		t.Fatalf("搜索状态错误: query=%q searching=%v", pv.query, pv.searching)
	}
	if got := pv.matchCount(); got != 40 {
		t.Fatalf("匹配数=%d", got)
	}
	if !strings.Contains(pv.View(100), "共 40 行") {
		t.Fatalf("预览未显示行号: %s", pv.View(100))
	}
}

func TestIssuesRRevalidates(t *testing.T) {
	a := testApp(t)
	issues := &issuesScreen{app: a}
	_, cmd := issues.Update(keyMsg("r"))
	if cmd == nil {
		t.Fatal("r 未触发重新校验")
	}
	if len(a.stack) != 1 {
		t.Fatalf("重新校验前应先退出校验面板，栈深=%d", len(a.stack))
	}
}

func TestNavigateToIssueCoversAllSegments(t *testing.T) {
	cases := []struct {
		path string
		kind screenKind
	}{
		{"$.log.level", screenForm},
		{"$.policy.levels[0]", screenForm},
		{"$.api.tag", screenForm},
		{"$.sniffing.destOverride", screenSniffing},
		{"$.inbounds[0].streamSettings.network", screenStream},
		{"$.outbounds[0].streamSettings.security", screenStream},
	}
	for _, tc := range cases {
		a := testApp(t)
		a.NavigateToIssue(tc.path)
		if strings.Contains(a.message, "无法自动定位") {
			t.Errorf("%s 仍无法定位", tc.path)
			continue
		}
		if got := a.stack[len(a.stack)-1].Kind(); got != tc.kind {
			t.Errorf("%s 跳到 %v，期望 %v", tc.path, got, tc.kind)
		}
	}
	a := testApp(t)
	a.NavigateToIssue("$.stats")
	if strings.Contains(a.message, "无法自动定位") {
		t.Fatal("stats 仍无法定位")
	}
	if got := a.stack[len(a.stack)-1].Kind(); got != screenOverview {
		t.Fatalf("stats 应停在总览，实际 %v", got)
	}
}

// 120×40 下帮助正文应被裁剪并可滚动到靠后的配置库按键。
func TestHelpPanelScrollsWithinHeight(t *testing.T) {
	a := testApp(t)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	pressKey(a, "?")
	help, ok := a.stack[len(a.stack)-1].(*helpScreen)
	if !ok {
		t.Fatalf("未打开帮助: %T", a.stack[len(a.stack)-1])
	}
	limit := a.listLimit()
	renderedLines := func() int { return strings.Count(help.View(120), "\n") + 1 }
	if got := renderedLines(); got > limit {
		t.Fatalf("初始帮助渲染 %d 行，超过可用高度 %d", got, limit)
	}
	// 帮助正文是定高窗口，新增按键会改变末屏内容；
	// 因此断言的是「滚动过程中能到达这些按键」，而不是「它们恰好落在末屏」。
	targets := []string{"打开回收站", "清空回收站", "引导生成条目"}
	found := map[string]bool{}
	for i := 0; i < 200; i++ {
		view := help.View(120)
		for _, want := range targets {
			if strings.Contains(view, want) {
				found[want] = true
			}
		}
		if got := renderedLines(); got > limit {
			t.Fatalf("滚动中帮助渲染 %d 行，超过可用高度 %d", got, limit)
		}
		pressKey(a, "j")
	}
	for _, want := range targets {
		if !found[want] {
			t.Errorf("滚动过程中未到达 %q", want)
		}
	}
	for i := 0; i < 80; i++ {
		pressKey(a, "k")
	}
	if help.offset != 0 {
		t.Errorf("滚回顶部 offset=%d, want 0", help.offset)
	}
	// 缩放后偏移必须夹紧，不留下越界空屏。
	help.offset = 9999
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	limit = a.listLimit()
	total := len(strings.Split(helpText(), "\n"))
	if maxOffset := max(total-limit, 0); help.offset > maxOffset {
		t.Errorf("缩放后 offset=%d 超过上限 %d", help.offset, maxOffset)
	}
}
