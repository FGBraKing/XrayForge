package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

func newDNSScreenForTest(t *testing.T, cfg string) (*App, *dnsScreen) {
	t.Helper()
	session, err := (&app.ConfigService{}).ParseSession([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.push(newDNSScreen(a))
	return a, a.stack[len(a.stack)-1].(*dnsScreen)
}

const dnsTestConfig = `{"outbounds":[{"protocol":"freedom","tag":"direct"}],"dns":{"servers":[
	{"tag":"dns-a","address":"https://1.1.1.1/dns-query","domains":["geosite:cn","example.com"]},
	{"tag":"dns-b","address":"https://8.8.8.8/dns-query"}
]},"routing":{"rules":[
	{"ruleTag":"from-dns-a","inboundTag":["dns-a"],"outboundTag":"direct"},
	{"ruleTag":"from-other","inboundTag":["dns-a-extra"],"outboundTag":"direct"}
]}}`

func TestDNSListShowsTagDomainsAndReferenceCount(t *testing.T) {
	_, screen := newDNSScreenForTest(t, dnsTestConfig)
	view := screen.View(120)
	for _, want := range []string{"tag=dns-a", "domains=2", "关联规则=1", "tag=dns-b", "domains=0", "关联规则=0"} {
		if !strings.Contains(view, want) {
			t.Errorf("DNS 列表缺少 %q：\n%s", want, view)
		}
	}
}

func TestDNSRelatedRulesListsExactInboundTagReferences(t *testing.T) {
	a, _ := newDNSScreenForTest(t, dnsTestConfig)
	_, _ = a.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	refs := a.stack[len(a.stack)-1].(*dnsReferencesScreen)
	if len(refs.indexes) != 1 || refs.indexes[0] != 0 {
		t.Fatalf("关联规则下标 = %v，期望 [0]", refs.indexes)
	}
	view := refs.View(120)
	if !strings.Contains(view, "from-dns-a") || strings.Contains(view, "from-other") {
		t.Fatalf("关联列表未精确过滤：\n%s", view)
	}

	_, _ = a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if a.stack[len(a.stack)-1].Kind() != screenForm {
		t.Fatalf("Enter 未打开规则表单: %T", a.stack[len(a.stack)-1])
	}
	form := a.stack[len(a.stack)-1].(*routingRuleForm)
	if form.index != 0 {
		t.Fatalf("打开了规则 %d，期望 0", form.index)
	}
}

func TestNewRuleFromDNSInfoPrefillsInboundTagAndAppends(t *testing.T) {
	a, _ := newDNSScreenForTest(t, dnsTestConfig)
	_, _ = a.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	refs := a.stack[len(a.stack)-1].(*dnsReferencesScreen)
	before := len(a.session.RoutingRules())
	_, _ = refs.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if len(a.session.RoutingRules()) != before+1 {
		t.Fatalf("规则数 = %d，期望 %d", len(a.session.RoutingRules()), before+1)
	}
	rules := a.session.RoutingRules()
	newIndex := len(rules) - 1
	values := a.session.RoutingRuleValues(newIndex, []string{"inboundTag", "outboundTag", "balancerTag", "domain"})
	if values["inboundTag"] != "dns-a" || values["outboundTag"] != "" ||
		values["balancerTag"] != "" || values["domain"] != "" {
		t.Fatalf("新规则字段异常: %#v", values)
	}
	if a.stack[len(a.stack)-1].Kind() != screenPathInput {
		t.Fatalf("未打开目标选择器: %T", a.stack[len(a.stack)-1])
	}
}

func TestDNSWithoutTagCannotCreateEmptyReferenceRule(t *testing.T) {
	a, _ := newDNSScreenForTest(t, `{"dns":{"servers":[{"address":"1.1.1.1"}]}}`)
	_, _ = a.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	refs := a.stack[len(a.stack)-1].(*dnsReferencesScreen)
	before := len(a.session.RoutingRules())
	_, _ = refs.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if len(a.session.RoutingRules()) != before {
		t.Fatal("无 tag 时不应创建规则")
	}
	if !strings.Contains(refs.View(120), "未设置 tag") {
		t.Fatalf("缺少先设置 tag 的提示：\n%s", refs.View(120))
	}
}
