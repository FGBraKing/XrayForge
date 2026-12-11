package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
	"XrayForge/internal/validation"
)

type overviewScreen struct {
	app    *App
	cursor int
}

func overviewSections() []string {
	return []string{"inbounds", "outbounds", "routing", "dns", "sniffing", "log", "policy", "api", "stats"}
}

func newOverviewScreen(a *App) Screen      { return &overviewScreen{app: a} }
func (s *overviewScreen) Kind() screenKind { return screenOverview }
func (s *overviewScreen) Footer() string {
	if s.app.session == nil {
		return "Ctrl+Q 退出"
	}
	return "Enter 进入  F3 字段  Ctrl+V 校验  Ctrl+P JSON  Ctrl+S 保存  Esc 配置库  ? 帮助"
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
			s.app.openSegmentForm(sections[s.cursor])
		case "sniffing":
			s.app.push(newSniffingListScreen(s.app))
		case "stats":
			s.app.session.SetStatsEnabled(s.app.session.StatsState() == "—")
			s.app.message = "stats 是空对象开关；统计项请在 policy 中配置，API services 添加 statsservice"
		}
	case keyFieldNav:
		if nav := newRootFieldNavScreen(s.app); nav != nil {
			s.app.push(nav)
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
		"sniffing":  s.app.session.SniffingSummary(),
		"log":       presentSummary(cfg.Log != nil),
		"policy":    presentSummary(cfg.Policy != nil),
		"api":       presentSummary(cfg.API != nil),
		"stats":     s.app.session.StatsState(),
	}
	issueCounts := sectionIssueCounts(s.app.session.ValidateLocal())
	unverified := sectionUnverifiedCounts(cfg)
	sections := overviewSections()
	start, end := listWindow(s.cursor, len(sections), s.app.listLimit()-len(s.app.session.ExtraSegments()))
	for i := start; i < end; i++ {
		section := sections[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		state := counts[section]
		if count := issueCounts[section]; count > 0 {
			state += "  " + warnStyle.Render(fmt.Sprintf("⚠ %d", count))
		}
		if count := unverified[section]; count > 0 {
			state += "  " + hintStyle.Render(fmt.Sprintf("未核实 %d", count))
		}
		b.WriteString(marker + sectionColumn(section, 12) + " " + state + "\n")
	}
	for _, extra := range s.app.session.ExtraSegments() {
		state := hintStyle.Render("原样保留")
		switch extra.State {
		case "removed":
			state = errStyle.Render("已移除（会导致启动失败）")
		case "empty":
			state = hintStyle.Render("null/空对象（不生效）")
		}
		b.WriteString("  " + sectionColumn(extra.Key, 12) + " " + state + "\n")
	}
	if s.app.message != "" {
		b.WriteString("\n" + s.app.message + "\n")
	}
	return b.String()
}

func sectionColumn(text string, width int) string {
	padding := max(width-lipgloss.Width(text), 0)
	return text + strings.Repeat(" ", padding)
}

// sectionUnverifiedCounts 从当前条目的声明表统计未核实字段，不手写常量。
func sectionUnverifiedCounts(cfg *domain.Config) map[string]int {
	counts := map[string]int{}
	countSpec := func(spec *domain.TypeSpec) int {
		n := 0
		if spec == nil {
			return n
		}
		for _, field := range spec.Fields() {
			if !field.Verified {
				n++
			}
		}
		return n
	}
	for _, in := range cfg.Inbounds {
		spec, _ := protocolFormSpec(domain.ProtocolInbound, in.Protocol, inboundProtocolSettings(in))
		counts["inbounds"] += countSpec(spec)
	}
	for _, out := range cfg.Outbounds {
		spec, _ := protocolFormSpec(domain.ProtocolOutbound, out.Protocol, outboundProtocolSettings(out))
		counts["outbounds"] += countSpec(spec)
	}
	return counts
}

func sectionIssueCounts(issues []validation.Issue) map[string]int {
	counts := map[string]int{}
	for _, issue := range issues {
		path := strings.TrimPrefix(issue.Path, "$.")
		section := path
		if i := strings.IndexAny(path, "[."); i >= 0 {
			section = path[:i]
		}
		switch section {
		case "log", "api", "inbounds", "outbounds", "routing", "dns", "policy", "stats":
			counts[section]++
		}
	}
	return counts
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
