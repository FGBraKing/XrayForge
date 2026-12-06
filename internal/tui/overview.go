package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

type overviewScreen struct {
	app    *App
	cursor int
}

func overviewSections() []string {
	return []string{"inbounds", "outbounds", "routing", "dns", "log", "policy", "api"}
}

func newOverviewScreen(a *App) Screen      { return &overviewScreen{app: a} }
func (s *overviewScreen) Kind() screenKind { return screenOverview }
func (s *overviewScreen) Footer() string {
	if s.app.session == nil {
		return "Ctrl+Q 退出"
	}
	return "Enter 进入  Ctrl+V 校验  Ctrl+P JSON  Ctrl+S 保存  Esc 配置库  ? 帮助"
}

func (s *overviewScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || s.app.session == nil {
		return s, nil
	}
	sections := overviewSections()
	switch key.String() {
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(sections)-1 {
			s.cursor++
		}
	case keyEnter:
		switch sections[s.cursor] {
		case "inbounds":
			s.app.push(newInboundsScreen(s.app))
		case "outbounds":
			s.app.push(newOutboundsScreen(s.app))
		case "routing":
			s.app.push(newRoutingScreen(s.app))
		case "dns":
			s.app.push(newDNSScreen(s.app))
		case "log", "policy", "api":
			s.app.push(newSegmentScreen(s.app, sections[s.cursor]))
		}
	case keyBack:
		if s.app.configs != nil {
			s.app.push(newConfigListScreen(s.app))
		}
	}
	return s, nil
}

func (s *overviewScreen) View(width int) string {
	if s.app.session == nil {
		return "尚未打开配置。\n\n通过配置库导入，或使用 xrayforge <config.jsonc>。"
	}
	cfg := s.app.session.Working
	name := "当前配置"
	if s.app.session.ID != "" {
		name = s.app.session.ID
	}
	dirty := ""
	if s.app.session.Dirty {
		dirty = " *"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s    %s\n\n", titleStyle.Render(name), dirty, hintStyle.Render(s.app.xrayStatus))
	counts := map[string]string{
		"inbounds":  fmt.Sprintf("%d 项", len(cfg.Inbounds)),
		"outbounds": fmt.Sprintf("%d 项", len(cfg.Outbounds)),
		"routing":   routingSummary(s.app.session),
		"dns":       dnsSummary(s.app.session),
		"log":       presentSummary(cfg.Log != nil),
		"policy":    presentSummary(cfg.Policy != nil),
		"api":       presentSummary(cfg.API != nil),
	}
	for i, section := range overviewSections() {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%-12s %s\n", marker, section, counts[section])
	}
	for _, extra := range s.app.session.ExtraSegments() {
		state := hintStyle.Render("原样保留")
		switch extra.State {
		case "removed":
			state = errStyle.Render("已移除（会导致启动失败）")
		case "empty":
			state = hintStyle.Render("null/空对象（不生效）")
		}
		fmt.Fprintf(&b, "  %-12s %s\n", extra.Key, state)
	}
	if s.app.message != "" {
		b.WriteString("\n" + s.app.message + "\n")
	}
	return b.String()
}

func presentSummary(present bool) string {
	if present {
		return "已配置"
	}
	return "—"
}

func routingSummary(session *app.Session) string {
	cfg := session.Working
	if cfg.Routing == nil {
		return "—"
	}
	return fmt.Sprintf("%d 条规则 · %d 个 balancer", len(session.RoutingRules()), session.RoutingBalancerCount())
}

func dnsSummary(session *app.Session) string {
	if session.Working.DNS == nil {
		return "—"
	}
	if count := session.DNSserverCount(); count > 0 {
		return fmt.Sprintf("%d 个 server", count)
	}
	return "已配置"
}
