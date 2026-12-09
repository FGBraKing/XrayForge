package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/jsonx"
)

func newRoutingScreenForTest(t *testing.T, cfg string) (*App, *routingScreen) {
	t.Helper()
	session, err := (&app.ConfigService{}).ParseSession([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.push(newRoutingScreen(a))
	return a, a.stack[len(a.stack)-1].(*routingScreen)
}

func choosePickerOption(t *testing.T, a *App, picker *tagPickerScreen, value string) {
	t.Helper()
	for i, option := range picker.options {
		if option.value == value {
			picker.cursor = i
			_, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			return
		}
	}
	t.Fatalf("选项 %q 不存在", value)
}

func TestRoutingTargetPickerSetsOutboundAndClearsBalancer(t *testing.T) {
	a, routing := newRoutingScreenForTest(t, `{"outbounds":[{"protocol":"freedom","tag":"direct"}],
		"routing":{"rules":[{"balancerTag":"pool","domain":["example.com"]}],"balancers":[{"tag":"pool","selector":["direct"]}]}}`)
	_, _ = a.Update(tea.KeyPressMsg{Code: 't', Text: "t"})
	picker := a.stack[len(a.stack)-1].(*tagPickerScreen)
	choosePickerOption(t, a, picker, "direct")

	rule := a.session.RoutingRules()[0]
	if !strings.Contains(rule.Target, "direct") {
		t.Fatalf("目标 = %q", rule.Target)
	}
	values := a.session.RoutingRuleValues(0, []string{"outboundTag", "balancerTag", "domain"})
	if values["outboundTag"] != "direct" || values["balancerTag"] != "" {
		t.Fatalf("目标未互斥: %#v", values)
	}
	if values["domain"] != "example.com" {
		t.Fatalf("匹配条件被清除: %#v", values)
	}
	if len(a.stack) != 2 || a.stack[len(a.stack)-1] != routing {
		t.Fatalf("选择后未返回规则列表: %s", a.breadcrumb())
	}
}

func TestRoutingTargetPickerSetsBalancerAndClearsOutbound(t *testing.T) {
	a, _ := newRoutingScreenForTest(t, `{"outbounds":[{"protocol":"freedom","tag":"direct"}],
		"routing":{"rules":[{"outboundTag":"direct","inboundTag":["in-a"]}],"balancers":[{"tag":"pool","selector":["direct"]}]}}`)
	_, _ = a.Update(tea.KeyPressMsg{Code: 't', Text: "t"})
	picker := a.stack[len(a.stack)-1].(*tagPickerScreen)
	choosePickerOption(t, a, picker, "pool")
	values := a.session.RoutingRuleValues(0, []string{"outboundTag", "balancerTag", "inboundTag"})
	if values["balancerTag"] != "pool" || values["outboundTag"] != "" {
		t.Fatalf("目标未互斥: %#v", values)
	}
	if values["inboundTag"] != "in-a" {
		t.Fatalf("inboundTag 被清除: %#v", values)
	}
}

func TestRoutingTargetPickerManualAndClearPreserveMatchFields(t *testing.T) {
	a, _ := newRoutingScreenForTest(t, `{"routing":{"rules":[{"outboundTag":"direct","domain":["keep.example"],"ruleTag":"keep-rule"}]}}`)
	_, _ = a.Update(tea.KeyPressMsg{Code: 't', Text: "t"})
	picker := a.stack[len(a.stack)-1].(*tagPickerScreen)
	picker.cursor = 0 // 手动输入 outbound
	_, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !picker.manual {
		t.Fatal("未进入手动输入")
	}
	typeText(a, "future-out")
	updateAppWithCmds(a, tea.KeyPressMsg{Code: tea.KeyEnter})
	// 单字段 huh 表单在 nextGroup 阶段标记完成；直接推进当前 picker，避免空按键被当成新输入。
	picker.form.NextGroup()
	_, _ = picker.Update(tea.KeyPressMsg{})
	values := a.session.RoutingRuleValues(0, []string{"outboundTag", "domain", "ruleTag"})
	if values["outboundTag"] != "future-out" || values["domain"] != "keep.example" || values["ruleTag"] != "keep-rule" {
		t.Fatalf("手输目标或匹配字段异常: %#v", values)
	}

	_, _ = a.Update(tea.KeyPressMsg{Code: 't', Text: "t"})
	picker = a.stack[len(a.stack)-1].(*tagPickerScreen)
	picker.cursor = 2 // 清除目标
	_, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	values = a.session.RoutingRuleValues(0, []string{"outboundTag", "balancerTag", "domain", "ruleTag"})
	if values["outboundTag"] != "" || values["balancerTag"] != "" ||
		values["domain"] != "keep.example" || values["ruleTag"] != "keep-rule" {
		t.Fatalf("清除目标误删其他字段: %#v", values)
	}
}

func TestDuplicateRoutingRuleInsertsAfterSource(t *testing.T) {
	a, routing := newRoutingScreenForTest(t, `{"routing":{"rules":[
		{"ruleTag":"first","domain":["a.example"],"outboundTag":"direct","x-unknown":{"keep":true}},
		{"ruleTag":"second","domain":["b.example"],"outboundTag":"other"}
	]}}`)
	_, _ = a.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	rules := a.session.RoutingRules()
	if len(rules) != 3 || routing.cursor != 1 {
		t.Fatalf("复制后 rules=%d cursor=%d", len(rules), routing.cursor)
	}
	values := a.session.RoutingRuleValues(1, []string{"ruleTag", "domain", "outboundTag"})
	if values["ruleTag"] != "first" || values["domain"] != "a.example" || values["outboundTag"] != "direct" {
		t.Fatalf("副本内容不完整: %#v", values)
	}
	second := a.session.RoutingRuleValues(2, []string{"ruleTag"})
	if second["ruleTag"] != "second" {
		t.Fatalf("源规则之后的原规则未后移: %#v", second)
	}
	if !strings.Contains(a.session.RoutingRuleJSON(1), "x-unknown") {
		t.Fatalf("副本丢失未知键: %s", a.session.RoutingRuleJSON(1))
	}
}

func TestRoutingRuleOrderingStillControlsExportOrder(t *testing.T) {
	session, err := (&app.ConfigService{}).ParseSession([]byte(`{"routing":{"rules":[
		{"ruleTag":"first","outboundTag":"a"},{"ruleTag":"second","outboundTag":"b"}
	]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !session.MoveRoutingRule(0, 1) {
		t.Fatal("移动失败")
	}
	textBytes, err := session.JSON()
	if err != nil {
		t.Fatal(err)
	}
	text := string(textBytes)
	if strings.Index(text, `"second"`) > strings.Index(text, `"first"`) {
		t.Fatalf("导出顺序未随移动改变: %s", text)
	}
	rules, ok := session.Working.Routing.Rules.(*jsonx.Array)
	if !ok || len(rules.Items) != 2 {
		t.Fatalf("规则数组异常: %#v", session.Working.Routing.Rules)
	}
}
