package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// dnsReferencesScreen 列出引用当前 DNS server tag 的 routing 规则。
type dnsReferencesScreen struct {
	app       *App
	tag       string
	indexes   []int
	cursor    int
	fromDNS   int
	emptyHint string
}

func newDNSReferencesScreen(a *App, serverIndex int) *dnsReferencesScreen {
	servers := a.session.DNSServers()
	s := &dnsReferencesScreen{app: a, fromDNS: serverIndex}
	if serverIndex >= 0 && serverIndex < len(servers) {
		s.tag = servers[serverIndex].Tag
	}
	s.reload()
	return s
}

func (s *dnsReferencesScreen) reload() {
	s.indexes = nil
	if s.tag != "" {
		s.indexes = s.app.session.RoutingRuleIndexesForInboundTag(s.tag)
	}
	if s.cursor >= len(s.indexes) {
		s.cursor = max(0, len(s.indexes)-1)
	}
}

func (s *dnsReferencesScreen) Kind() screenKind { return screenRouting }
func (s *dnsReferencesScreen) Footer() string {
	return "Enter 打开规则  n 新建引用规则  Esc 返回"
}

func (s *dnsReferencesScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(s.indexes)-1 {
			s.cursor++
		}
	case keyEnter:
		if s.cursor < len(s.indexes) {
			index := s.indexes[s.cursor]
			s.app.push(newRoutingRuleForm(s.app, index))
		}
	case "n":
		if s.tag == "" {
			s.emptyHint = "请先在 DNS server 表单设置 tag，再新建引用规则"
			return s, nil
		}
		index, err := s.app.session.AddRoutingRuleForDNS(s.tag)
		if err != nil {
			s.emptyHint = err.Error()
			return s, nil
		}
		s.app.push(newTagPickerScreen(s.app, index))
	}
	return s, nil
}

func (s *dnsReferencesScreen) View(width int) string {
	out := "DNS 关联 routing 规则 · tag=" + s.tag + "\n\n"
	if s.tag == "" {
		out += "（当前 DNS server 未设置 tag；请先按 Enter 编辑并填写 tag）\n"
	}
	for i, index := range s.indexes {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		rule := s.app.session.RoutingRuleValues(index, []string{"ruleTag", "outboundTag", "balancerTag"})
		target := rule["outboundTag"]
		if target == "" {
			target = rule["balancerTag"]
		}
		out += fmt.Sprintf("%srules[%d]  %s  → %s\n", marker, index, rule["ruleTag"], target)
	}
	if s.tag != "" && len(s.indexes) == 0 {
		out += "（尚无规则引用此 tag；按 n 新建）\n"
	}
	if s.emptyHint != "" {
		out += "\n" + warnStyle.Render(s.emptyHint) + "\n"
	}
	return out
}
