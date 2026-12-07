package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
)

func TestRoutingRuleStructuredEditKeepsUnknownKeys(t *testing.T) {
	a := testApp(t)
	cfg := `{"outbounds":[{"protocol":"freedom","tag":"direct"}],
		"routing":{"rules":[{"outboundTag":"direct","domain":["example.com"],"unknownCondition":{"x":1}}]}}`
	parsed, err := (&app.ConfigService{}).ParseSession([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	a.session = parsed
	form := newRoutingRuleForm(a, 0)
	*form.values["domains"] = ""
	*form.values["ip"] = "geoip:cn\n10.0.0.0/8"
	*form.values["inboundTag"] = "vless-in"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	text, err := a.session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	assertJSONContains(t, string(text), `"unknownCondition"`)
	assertJSONContains(t, string(text), `"ip": [`)
	assertJSONContains(t, string(text), `"geoip:cn"`)
	assertJSONContains(t, string(text), `"inboundTag": [`)
}

func TestRoutingRuleNewEmptyIsDiscarded(t *testing.T) {
	a := testApp(t)
	if err := a.session.AddRoutingRule(`{}`); err != nil {
		t.Fatal(err)
	}
	before := len(a.session.RoutingRules())
	form := newRoutingRuleForm(a, 0)
	form.newlyAdded = true
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if len(a.session.RoutingRules()) != before-1 {
		t.Fatalf("空的新规则应删除，before=%d after=%d", before, len(a.session.RoutingRules()))
	}
}

func TestDNSServerStructuredEditAndStringServer(t *testing.T) {
	a := testApp(t)
	if err := a.session.AddDNSServer(`"https://1.1.1.1/dns-query"`); err != nil {
		t.Fatal(err)
	}
	form := newDNSServerForm(a, 0)
	if got := *form.values["address"]; got != "https://1.1.1.1/dns-query" {
		t.Fatalf("address=%q", got)
	}
	*form.values["tag"] = "dns-out"
	*form.values["domains"] = "geosite:cn"
	*form.values["skipFallback"] = "true"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	text, _ := a.session.JSON()
	assertJSONContains(t, string(text), `"address": "https://1.1.1.1/dns-query"`)
	assertJSONContains(t, string(text), `"tag": "dns-out"`)
	assertJSONContains(t, string(text), `"skipFallback": true`)
}

func TestDNSStringServerNoopStaysString(t *testing.T) {
	a := testApp(t)
	if err := a.session.AddDNSServer(`"https://1.1.1.1/dns-query"`); err != nil {
		t.Fatal(err)
	}
	form := newDNSServerForm(a, 0)
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	text, _ := a.session.JSON()
	assertJSONContains(t, string(text), `"servers": [
      "https://1.1.1.1/dns-query"
    ]`)
}

func TestPolicySystemRemainsAttached(t *testing.T) {
	a := testApp(t)
	cfg, err := (&app.ConfigService{}).ParseSession([]byte(`{"policy":{"system":{"statsInboundUplink":true}}}`))
	if err != nil {
		t.Fatal(err)
	}
	a.session = cfg
	a.openSegmentForm("policy")
	form := a.stack[len(a.stack)-1].(*segmentForm)
	if form.extra[0].values["statsInboundUplink"] == nil {
		t.Fatal("缺少 system 字段")
	}
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if a.session.Working.Policy == nil || a.session.Working.Policy.System == nil ||
		!a.session.Working.Policy.System.StatsInboundUplink {
		t.Fatal("已有 system 被摘除")
	}
}

func TestPolicyLevelsAndSystemForm(t *testing.T) {
	a := testApp(t)
	a.openSegmentForm("policy")
	form := a.stack[len(a.stack)-1].(*segmentForm)
	form.extra[0].values["statsInboundUplink"] = stringPtr("true")
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if a.session.Working.Policy == nil || a.session.Working.Policy.System == nil ||
		!a.session.Working.Policy.System.StatsInboundUplink {
		t.Fatal("system policy 未写回")
	}
	level := newPolicyLevelForm(a, "0")
	*level.values["connIdle"] = "300"
	*level.values["bufferSize"] = "-1"
	*level.values["statsUserUplink"] = "true"
	if err := level.commit(); err != nil {
		t.Fatal(err)
	}
	if got := len(a.session.PolicyLevels()); got != 1 {
		t.Fatalf("levels=%d", got)
	}
}

func TestSegmentNoopAndInvalidJSON(t *testing.T) {
	a := testApp(t)
	a.openSegmentForm("dns")
	form := a.stack[len(a.stack)-1].(*segmentForm)
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if a.session.Working.DNS != nil || a.session.Dirty {
		t.Fatal("未修改的新段不应挂载或置脏")
	}
	*form.values["hosts"] = `{"example.com":`
	if err := form.commit(); err == nil {
		t.Fatal("非法 JSON 应返回错误")
	}
}

func TestRoutingScriptIsMultilineString(t *testing.T) {
	a := testApp(t)
	a.openSegmentForm("routing")
	form := a.stack[len(a.stack)-1].(*segmentForm)
	*form.values["script"] = "function route() {}"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if a.session.Working.Routing.Script != "function route() {}" {
		t.Fatalf("script=%q", a.session.Working.Routing.Script)
	}
}

func TestBalancerEditAndJSON(t *testing.T) {
	a := testApp(t)
	if err := a.session.AddBalancer(`{"tag":"lb","selector":["direct"]}`); err != nil {
		t.Fatal(err)
	}
	form := newBalancerForm(a, 0)
	*form.values["strategy.type"] = "roundRobin"
	*form.values["selector"] = "direct\nother"
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	values := a.session.BalancerFormValues(0)
	if values["strategy.type"] != "roundRobin" {
		t.Fatalf("strategy=%q", values["strategy.type"])
	}
	if err := a.session.UpdateBalancerJSON(0, `{"tag":"lb2","selector":["direct"]}`); err != nil {
		t.Fatal(err)
	}
}

func TestSniffingAndStatsToggle(t *testing.T) {
	a := testApp(t)
	sniff := &domain.Sniffing{Enabled: true}
	a.session.Working.Inbounds[0].Sniffing.Set(sniff)
	screen := newSniffingListScreen(a)
	screen.cursor = 0
	screen.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatal("Enter 未进入 sniffing 表单")
	}
	a.session.SetStatsEnabled(true)
	if a.session.Working.Stats == nil {
		t.Fatal("stats 未启用")
	}
	a.session.SetStatsEnabled(false)
	if a.session.Working.Stats != nil {
		t.Fatal("空 stats 未停用")
	}
}

func TestProtocolAndStreamNoopDoNotDirty(t *testing.T) {
	a := testApp(t)
	a.openInbound(0)
	form := a.stack[len(a.stack)-1].(*inboundForm)
	if err := form.commit(); err != nil {
		t.Fatal(err)
	}
	if a.session.Dirty {
		t.Fatal("仅打开协议表单不应置脏")
	}
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	stream.cursor = 1
	stream.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	scalar := a.stack[len(a.stack)-1].(*streamScalarForm)
	scalar.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if a.session.Working.Inbounds[0].Stream.IsSet() || a.session.Dirty {
		t.Fatal("空 stream 字段直接返回不应创建 stream 或置脏")
	}
}

func TestInvalidSegmentBlocksGlobalSave(t *testing.T) {
	a := testApp(t)
	a.openSegmentForm("dns")
	form := a.stack[len(a.stack)-1].(*segmentForm)
	*form.values["hosts"] = `{"broken":`
	saved := false
	a.SetSaveFunc(func(*app.Session) error { saved = true; return nil })
	pressKey(a, "ctrl+s")
	if saved || a.message == "" || !containsText(a.message, "hosts") {
		t.Fatalf("非法 JSON 应阻止保存，saved=%v msg=%q", saved, a.message)
	}
}

func TestSectionColumnUsesTerminalWidth(t *testing.T) {
	if got := sectionColumn("配置", 8); lipgloss.Width(got) != 8 {
		t.Fatalf("中文列宽=%d text=%q", lipgloss.Width(got), got)
	}
	if got := sectionColumn("routing", 12); lipgloss.Width(got) != 12 {
		t.Fatalf("英文列宽=%d", lipgloss.Width(got))
	}
}

func TestListWindowFollowsCursor(t *testing.T) {
	start, end := listWindow(19, 100, 10)
	if start != 10 || end != 20 {
		t.Fatalf("window=%d:%d", start, end)
	}
	start, end = listWindow(99, 100, 10)
	if start != 90 || end != 100 {
		t.Fatalf("tail window=%d:%d", start, end)
	}
}

func TestWindowSizeReachesFormWithoutPanic(t *testing.T) {
	a := testApp(t)
	a.openInbound(0)
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if view := a.View().Content; view == "" {
		t.Fatal("表单视图为空")
	}
}

func TestCommaAndQuestionMarkTypedIntoForms(t *testing.T) {
	a := testApp(t)
	a.SetConfigService(&fakeConfigView{})
	a.openInbound(0)
	pressKey(a, ",")
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatal("输入逗号不应打开设置页")
	}
	pressKey(a, "?")
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatal("输入问号不应打开帮助")
	}
}

func TestPendingSwitchCancelClearsPending(t *testing.T) {
	a := testApp(t)
	a.session.MarkDirty()
	other := testSessionNamed("other")
	a.requestOpenSession(other)
	pressKey(a, "esc")
	if a.pending != nil {
		t.Fatal("取消切换后 pending 应清空")
	}
	pressKey(a, "ctrl+q")
	if a.stack[len(a.stack)-1].Kind() != screenExitConfirm {
		t.Fatal("之后的退出仍应提示")
	}
}

func stringPtr(v string) *string { return &v }

func assertJSONContains(t *testing.T, text, sub string) {
	t.Helper()
	if !containsText(text, sub) {
		t.Fatalf("JSON 缺少 %q:\n%s", sub, text)
	}
}
