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
func (s *routingScreen) Footer() string   { return "Enter 查看规则 JSON  J/K 排序  Esc 返回" }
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
			rule := rules[s.cursor]
			s.app.push(&segmentDetailScreen{app: s.app, title: fmt.Sprintf("routing.rules[%d]", rule.Index), text: rule.JSON})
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
	for i, rule := range s.app.session.RoutingRules() {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%2d  → %s\n", marker, rule.Index, rule.Target)
	}
	fmt.Fprintf(&b, "\nbalancers: %d\n", s.app.session.RoutingBalancerCount())
	return b.String()
}

type dnsScreen struct{ app *App }

func newDNSScreen(a *App) Screen      { return &dnsScreen{app: a} }
func (s *dnsScreen) Kind() screenKind { return screenDNS }
func (s *dnsScreen) Footer() string   { return "Esc 返回" }
func (s *dnsScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
	}
	return s, nil
}
func (s *dnsScreen) View(width int) string {
	if s.app.session.Working.DNS == nil {
		return "dns：未配置\n"
	}
	return "dns\n\n" + s.app.session.DNSJSON()
}

type segmentScreen struct {
	app  *App
	name string
}

func newSegmentScreen(a *App, name string) Screen {
	return &segmentScreen{app: a, name: name}
}
func (s *segmentScreen) Kind() screenKind { return screenSegment }
func (s *segmentScreen) Footer() string   { return "Esc 返回" }
func (s *segmentScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
	}
	return s, nil
}
func (s *segmentScreen) View(width int) string {
	cfg := s.app.session.Working
	present := false
	switch s.name {
	case "log":
		present = cfg.Log != nil
	case "policy":
		present = cfg.Policy != nil
	case "api":
		present = cfg.API != nil
	}
	if !present {
		return s.name + "：未配置\n"
	}
	return s.name + "：已配置；完整内容请使用 Ctrl+P 查看 JSON。\n"
}

type segmentDetailScreen struct {
	app   *App
	title string
	text  string
}

func (s *segmentDetailScreen) Kind() screenKind { return screenSegment }
func (s *segmentDetailScreen) Footer() string   { return "Esc 返回" }
func (s *segmentDetailScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
	}
	return s, nil
}
func (s *segmentDetailScreen) View(width int) string { return s.title + "\n\n" + s.text }
