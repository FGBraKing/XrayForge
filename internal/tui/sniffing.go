package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/domain"
)

// sniffingListScreen 选择入站后编辑其 sniffing；不虚构出站 sniffing。
type sniffingListScreen struct {
	app    *App
	cursor int
}

func newSniffingListScreen(a *App) *sniffingListScreen {
	return &sniffingListScreen{app: a}
}

func (s *sniffingListScreen) Kind() screenKind { return screenSniffing }
func (s *sniffingListScreen) Footer() string {
	return "Enter 编辑该入站的 sniffing  Esc 返回"
}

func (s *sniffingListScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || s.app.session == nil {
		return s, nil
	}
	count := len(s.app.session.Working.Inbounds)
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
		if s.cursor >= count {
			return s, nil
		}
		in := s.app.session.Working.Inbounds[s.cursor]
		sniff, ok := in.Sniffing.Value()
		if !ok || sniff == nil {
			sniff = &domain.Sniffing{}
			in.Sniffing.Set(sniff)
			s.app.session.MarkDirty()
		}
		s.app.push(newSegmentForm(s.app,
			fmt.Sprintf("inbounds[%d].sniffing", s.cursor), sniff, domain.SniffingSpec,
			[]string{"destOverride", "domainsExcluded", "ipsExcluded"}))
	}
	return s, nil
}

func (s *sniffingListScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("sniffing · 入站") + "\n\n")
	inbounds := s.app.session.Working.Inbounds
	start, end := listWindow(s.cursor, len(inbounds), s.app.listLimit())
	for i := start; i < end; i++ {
		in := inbounds[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		state := "未配置"
		if sniff, ok := in.Sniffing.Value(); ok && sniff != nil {
			state = "enabled=false"
			if sniff.Enabled {
				state = "enabled=true"
			}
		}
		fmt.Fprintf(&b, "%s%2d  %-16s %s\n", marker, i, in.Protocol, state)
	}
	if len(s.app.session.Working.Inbounds) == 0 {
		b.WriteString("（没有入站条目）\n")
	}
	return b.String()
}
