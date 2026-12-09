package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// routingScreen 以规则顺序展示 Raw rules；精确编辑由 JSON 预览/原生校验兜底。
type routingScreen struct {
	app    *App
	cursor int
}

func newRoutingScreen(a *App) Screen      { return &routingScreen{app: a} }
func (s *routingScreen) Kind() screenKind { return screenRouting }
func (s *routingScreen) Footer() string {
	return "Enter 编辑规则  t 目标  c 复制  e 完整 JSON  n 新增  d 删除  J/K 排序  b balancers  f 段设置  Esc 返回"
}
func (s *routingScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || s.app.session == nil {
		return s, nil
	}
	rules := s.app.session.RoutingRules()
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(rules)-1 {
			s.cursor++
		}
	case "J":
		if s.app.session.MoveRoutingRule(s.cursor, 1) {
			s.cursor++
		}
	case "K":
		if s.app.session.MoveRoutingRule(s.cursor, -1) {
			s.cursor--
		}
	case keyEnter:
		if s.cursor < len(rules) {
			s.app.push(newRoutingRuleForm(s.app, rules[s.cursor].Index))
		}
	case "t":
		if s.cursor < len(rules) {
			s.app.push(newTagPickerScreen(s.app, rules[s.cursor].Index))
		}
	case "c":
		if s.cursor < len(rules) {
			index := rules[s.cursor].Index
			newIndex, err := s.app.session.DuplicateRoutingRule(index)
			if err != nil {
				s.app.message = err.Error()
				return s, nil
			}
			s.cursor = newIndex
			s.app.message = "已复制规则；顺序即匹配顺序，可用 J/K 调整"
		}
	case "e":
		if s.cursor < len(rules) {
			rule := rules[s.cursor]
			index := rule.Index
			s.app.push(newJSONEditScreen(s.app, fmt.Sprintf("routing.rules[%d]", index), rule.JSON,
				func(raw string) error { return s.app.session.UpdateRoutingRule(index, raw) }))
		}
	case "f":
		s.app.openSegmentForm("routing")
	case "b":
		s.app.push(newBalancerListScreen(s.app))
	case "n":
		if err := s.app.session.AddRoutingRule(`{}`); err != nil {
			s.app.message = err.Error()
			return s, nil
		}
		s.cursor = len(s.app.session.RoutingRules()) - 1
		form := newRoutingRuleForm(s.app, s.cursor)
		form.newlyAdded = true
		s.app.push(form)
	case "d":
		if s.cursor < len(rules) {
			index := s.cursor
			s.app.pushConfirm(confirmDeleteItem, "", fmt.Sprintf("routing.rules[%d]", index))
			if confirm := s.app.stack[len(s.app.stack)-1].(*confirmScreen); confirm != nil {
				confirm.action = func() error {
					s.app.session.DeleteRoutingRule(index)
					if s.cursor > 0 {
						s.cursor--
					}
					return nil
				}
			}
		}
	}
	return s, nil
}
func (s *routingScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("routing") + "\n\n")
	if s.app.session.Working.Routing == nil {
		b.WriteString("未配置 routing 段\n")
		return b.String()
	}
	rules := s.app.session.RoutingRules()
	start, end := listWindow(s.cursor, len(rules), s.app.listLimit())
	for i := start; i < end; i++ {
		rule := rules[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%2d  → %s\n", marker, rule.Index, rule.Target)
	}
	fmt.Fprintf(&b, "\nbalancers: %d\n", s.app.session.RoutingBalancerCount())
	return b.String()
}

func displayTag(tag string) string {
	if tag == "" {
		return "未设置"
	}
	return tag
}

type dnsScreen struct {
	app    *App
	cursor int
}

func newDNSScreen(a *App) Screen      { return &dnsScreen{app: a} }
func (s *dnsScreen) Kind() screenKind { return screenDNS }
func (s *dnsScreen) Footer() string {
	return "Enter 编辑 server  R 关联规则  e 完整 JSON  n 新增  d 删除  f 顶层字段  Esc 返回"
}
func (s *dnsScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	count := s.app.session.DNSserverCount()
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < count-1 {
			s.cursor++
		}
	case keyEnter:
		if s.cursor < count {
			s.app.push(newDNSServerForm(s.app, s.cursor))
		}
	case "R":
		if s.cursor < count {
			s.app.push(newDNSReferencesScreen(s.app, s.cursor))
		}
	case "e":
		if s.cursor < count {
			index := s.cursor
			s.app.push(newJSONEditScreen(s.app, fmt.Sprintf("dns.servers[%d]", index),
				s.app.session.DNSServerJSON(index),
				func(raw string) error { return s.app.session.UpdateDNSServer(index, raw) }))
		}
	case "f":
		s.app.openSegmentForm("dns")
	case "n":
		if err := s.app.session.AddDNSServer(`{"address":"https://1.1.1.1/dns-query"}`); err != nil {
			s.app.message = err.Error()
			return s, nil
		}
		s.cursor = s.app.session.DNSserverCount() - 1
		s.app.push(newDNSServerForm(s.app, s.cursor))
	case "d":
		if s.cursor < count {
			index := s.cursor
			s.app.pushConfirm(confirmDeleteItem, "", fmt.Sprintf("dns.servers[%d]", index))
			confirm := s.app.stack[len(s.app.stack)-1].(*confirmScreen)
			confirm.action = func() error {
				s.app.session.DeleteDNSServer(index)
				if s.cursor > 0 {
					s.cursor--
				}
				return nil
			}
		}
	}
	return s, nil
}
func (s *dnsScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("dns servers") + "\n\n")
	servers := s.app.session.DNSServers()
	start, end := listWindow(s.cursor, len(servers), s.app.listLimit())
	for i := start; i < end; i++ {
		server := servers[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%2d  %s  tag=%s  domains=%d  关联规则=%d\n",
			marker, server.Index, server.Address, displayTag(server.Tag), server.Domains, server.References)
	}
	if len(servers) == 0 {
		b.WriteString("（无 server；按 n 新增，按 f 编辑顶层字段）\n")
	}
	return b.String()
}
