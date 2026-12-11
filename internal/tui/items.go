package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
)

// itemListScreen 同时服务入站与出站，避免两套排序/删除逻辑漂移。
type itemListScreen struct {
	app      *App
	kind     domain.ProtocolKind
	cursor   int
	confirm  bool
	issueMap map[int]int
	refs     app.TagReferences
}

func newInboundsScreen(a *App) Screen {
	return &itemListScreen{app: a, kind: domain.ProtocolInbound, issueMap: map[int]int{}}
}

func newOutboundsScreen(a *App) Screen {
	return &itemListScreen{app: a, kind: domain.ProtocolOutbound, issueMap: map[int]int{}}
}

func (s *itemListScreen) Kind() screenKind {
	if s.kind == domain.ProtocolInbound {
		return screenInbounds
	}
	return screenOutbounds
}

func (s *itemListScreen) Footer() string {
	return "Enter 编辑  n 添加  c 复制  w 向导  d 删除  J/K 排序  u 还原  F5 块预览  Esc 返回"
}

func (s *itemListScreen) count() int {
	if s.app.session == nil {
		return 0
	}
	if s.kind == domain.ProtocolInbound {
		return len(s.app.session.Working.Inbounds)
	}
	return len(s.app.session.Working.Outbounds)
}

func (s *itemListScreen) protocol(index int) string {
	if s.kind == domain.ProtocolInbound {
		return s.app.session.Working.Inbounds[index].Protocol
	}
	return s.app.session.Working.Outbounds[index].Protocol
}

func (s *itemListScreen) tag(index int) string {
	if s.kind == domain.ProtocolInbound {
		tag, _ := s.app.session.Working.Inbounds[index].Tag.Value()
		return tag
	}
	tag, _ := s.app.session.Working.Outbounds[index].Tag.Value()
	return tag
}

func (s *itemListScreen) remove(index int) {
	cfg := s.app.session.Working
	if s.kind == domain.ProtocolInbound {
		cfg.Inbounds = append(cfg.Inbounds[:index], cfg.Inbounds[index+1:]...)
	} else {
		cfg.Outbounds = append(cfg.Outbounds[:index], cfg.Outbounds[index+1:]...)
	}
	s.app.session.MarkDirty()
}

func (s *itemListScreen) move(index, delta int) {
	target := index + delta
	n := s.count()
	if target < 0 || target >= n {
		return
	}
	if s.kind == domain.ProtocolInbound {
		items := s.app.session.Working.Inbounds
		items[index], items[target] = items[target], items[index]
	} else {
		items := s.app.session.Working.Outbounds
		items[index], items[target] = items[target], items[index]
	}
	s.app.session.MarkDirty()
	s.cursor = target
}

func (s *itemListScreen) add() {
	protocol := "freedom"
	if s.kind == domain.ProtocolInbound {
		protocol = "socks"
	}
	if s.kind == domain.ProtocolInbound {
		s.app.session.Working.Inbounds = append(s.app.session.Working.Inbounds, &domain.Inbound{Protocol: protocol})
	} else {
		s.app.session.Working.Outbounds = append(s.app.session.Working.Outbounds, &domain.Outbound{Protocol: protocol})
	}
	s.app.session.MarkDirty()
	s.cursor = s.count() - 1
	s.open(s.cursor)
}

func (s *itemListScreen) open(index int) {
	if s.kind == domain.ProtocolInbound {
		s.app.openInbound(index)
	} else {
		s.app.session.SnapshotOutbound(index)
		s.app.openOutbound(index)
	}
}

func (s *itemListScreen) restore(index int) {
	restored := false
	if s.kind == domain.ProtocolInbound {
		restored = s.app.session.RestoreInbound(index)
	} else {
		restored = s.app.session.RestoreOutbound(index)
	}
	if restored {
		s.app.message = "已还原本条目"
	} else {
		s.app.message = "没有可还原的进入时快照"
	}
}

func (s *itemListScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || s.app.session == nil {
		return s, nil
	}
	name := key.String()
	if s.confirm {
		switch name {
		case "y", "enter":
			s.remove(s.cursor)
			s.confirm = false
			if s.cursor >= s.count() {
				s.cursor = max(0, s.count()-1)
			}
		case "n", "esc":
			s.confirm = false
		}
		return s, nil
	}
	switch name {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < s.count()-1 {
			s.cursor++
		}
	case "J":
		s.move(s.cursor, 1)
	case "K":
		s.move(s.cursor, -1)
	case keyEnter:
		if s.cursor < s.count() {
			s.open(s.cursor)
		}
	case "n":
		s.add()
	case "w":
		s.app.push(newWizardScreen(s.app, s.kind))
	case "c":
		if s.kind == domain.ProtocolOutbound && s.cursor >= 0 && s.cursor < s.count() {
			newIndex, err := s.app.session.DuplicateOutbound(s.cursor)
			if err != nil {
				s.app.message = err.Error()
				return s, nil
			}
			s.cursor = newIndex
			warnings := s.app.session.PrefixBalancersForTag(s.tag(newIndex))
			s.open(newIndex)
			if len(warnings) > 0 {
				s.app.message = "副本可能已被 balancer 前缀 selector 纳入：" + strings.Join(warnings, ", ")
			}
		}
	case "d":
		if s.cursor < s.count() {
			s.refs = s.app.session.ReferencesToTag(s.kind, s.tag(s.cursor))
			s.confirm = true
		}
	case keyRestore:
		s.restore(s.cursor)
	case keyBlockPreview:
		s.openBlockPreview()
	}
	return s, nil
}

// openBlockPreview 预览光标所在条目的键值；结构体与数组折叠为摘要。
func (s *itemListScreen) openBlockPreview() {
	if s.cursor < 0 || s.cursor >= s.count() {
		s.app.message = "没有可预览的条目"
		return
	}
	entries, err := s.app.session.BlockPreview(s.kind, s.cursor)
	if err != nil {
		s.app.message = err.Error()
		return
	}
	title := fmt.Sprintf("%s[%d] · 块预览", kindName(s.kind), s.cursor)
	s.app.push(newBlockPreviewScreen(s.app, title, entries))
}

func (s *itemListScreen) View(width int) string {
	if s.app.session == nil {
		return "无配置"
	}
	title := "inbounds"
	if s.kind == domain.ProtocolOutbound {
		title = "outbounds"
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n\n")
	start, end := listWindow(s.cursor, s.count(), s.app.listLimit())
	for i := start; i < end; i++ {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		protocol := s.protocol(i)
		if info, ok := domain.ProtocolInfoFor(s.kind, protocol); !ok {
			protocol = "(未知协议) " + protocol
		} else if !info.Supported {
			protocol = "(未支持) " + protocol
		}
		b.WriteString(marker + sectionColumn(protocol, 24) + " " + s.tag(i) + "\n")
	}
	if s.count() == 0 {
		b.WriteString("（空；按 n 添加）\n")
	}
	if s.confirm {
		b.WriteString("\n" + warnStyle.Render("确认删除该条目？ y/Enter 删除，n/Esc 取消") + "\n")
		if !s.refs.Empty() {
			b.WriteString(warnStyle.Render("以下本地引用将悬空：") + "\n")
			for _, ref := range s.refs.Rules {
				b.WriteString("  规则 " + ref + "\n")
			}
			for _, ref := range s.refs.Balancers {
				b.WriteString("  balancer " + ref + "\n")
			}
		}
	}
	if s.app.message != "" {
		b.WriteString("\n" + s.app.message + "\n")
	}
	return b.String()
}
