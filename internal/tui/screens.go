package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/validation"
)

type overviewScreen struct{ app *App }

func newOverviewScreen(a *App) Screen      { return &overviewScreen{app: a} }
func (s *overviewScreen) Kind() screenKind { return screenOverview }
func (s *overviewScreen) Footer() string {
	if s.app.session == nil {
		return "Ctrl+Q 退出"
	}
	return footerOverview
}
func (s *overviewScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyEnter && s.app.session != nil {
		s.app.push(newInboundsScreen(s.app))
	}
	return s, nil
}
func (s *overviewScreen) View(width int) string {
	if s.app.session == nil {
		return "尚未打开配置。\n\nM0.5 切片通过启动参数导入：\n  xrayforge <config.jsonc>"
	}
	cfg := s.app.session.Working
	dirty := ""
	if s.app.session.Dirty {
		dirty = " *"
	}
	return fmt.Sprintf("当前配置%s\n\n入站 %d\n出站 %d\n\nEnter 查看入站列表\n",
		dirty, len(cfg.Inbounds), len(cfg.Outbounds))
}

type welcomeScreen struct{ app *App }

func (s *welcomeScreen) Kind() screenKind                 { return screenOverview }
func (s *welcomeScreen) Footer() string                   { return "? 帮助  Ctrl+Q 退出" }
func (s *welcomeScreen) Update(tea.Msg) (Screen, tea.Cmd) { return s, nil }
func (s *welcomeScreen) View(width int) string {
	return "XrayForge · M0.5 垂直切片\n\n请通过 `xrayforge <config.jsonc>` 导入配置。"
}

type inboundsScreen struct {
	app    *App
	cursor int
}

func newInboundsScreen(a *App) Screen      { return &inboundsScreen{app: a} }
func (s *inboundsScreen) Kind() screenKind { return screenInbounds }
func (s *inboundsScreen) Footer() string   { return footerInbounds }
func (s *inboundsScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || s.app.session == nil {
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
		if s.cursor < len(s.app.session.Working.Inbounds)-1 {
			s.cursor++
		}
	case keyEnter:
		s.app.openInbound(s.cursor)
	case keyRestore:
		if s.app.session.RestoreInbound(s.cursor) {
			s.app.message = "已还原本条目"
		} else {
			s.app.message = "没有可还原的进入时快照"
		}
	}
	return s, nil
}
func (s *inboundsScreen) View(width int) string {
	if s.app.session == nil {
		return "无配置"
	}
	var b strings.Builder
	b.WriteString("inbounds\n\n")
	for i, in := range s.app.session.Working.Inbounds {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		tag, _ := in.Tag.Value()
		listen, _ := in.Listen.Value()
		port := "<unset>"
		if p, ok := in.Port.Value(); ok {
			port = fmt.Sprintf("%v", p)
		}
		fmt.Fprintf(&b, "%s%s  %s  %s  %s\n", marker, in.Protocol, listen, port, tag)
	}
	if len(s.app.session.Working.Inbounds) == 0 {
		b.WriteString("（空）\n")
	}
	return b.String()
}

type issuesScreen struct {
	app    *App
	issues []validation.Issue
	cursor int
}

func (s *issuesScreen) Kind() screenKind { return screenIssues }
func (s *issuesScreen) Footer() string   { return footerIssues }
func (s *issuesScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
		if s.cursor < len(s.issues)-1 {
			s.cursor++
		}
	case keyEnter:
		if len(s.issues) > 0 {
			s.app.NavigateToIssue(s.issues[s.cursor].Path)
		}
	}
	return s, nil
}
func (s *issuesScreen) View(width int) string {
	var b strings.Builder
	errs, warns := 0, 0
	for _, is := range s.issues {
		switch is.Severity {
		case validation.SeverityError:
			errs++
		case validation.SeverityWarning:
			warns++
		}
	}
	fmt.Fprintf(&b, "校验结果：✗ %d  ⚠ %d\n\n", errs, warns)
	if len(s.issues) == 0 {
		b.WriteString(okStyle.Render("✓ 前四级校验未发现问题") + "\n")
	}
	for i, is := range s.issues {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		icon := "✗"
		style := errStyle
		switch is.Severity {
		case validation.SeverityWarning:
			icon, style = "⚠", warnStyle
		case validation.SeverityInfo:
			icon = "i"
		}
		fmt.Fprintf(&b, "%s%s %s  %s\n", marker, style.Render(icon), is.Path, is.Message)
		if is.Suggestion != "" {
			fmt.Fprintf(&b, "    %s\n", hintStyle.Render(is.Suggestion))
		}
	}
	return b.String()
}

type previewScreen struct {
	app  *App
	text string
}

func (s *previewScreen) Kind() screenKind { return screenPreview }
func (s *previewScreen) Footer() string   { return "Esc 返回  Ctrl+Q 退出" }
func (s *previewScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
	}
	return s, nil
}
func (s *previewScreen) View(width int) string {
	lines := strings.Split(s.text, "\n")
	if len(lines) > 200 {
		lines = lines[:200]
	}
	return hintStyle.Render(strings.Join(lines, "\n"))
}

type helpScreen struct{ app *App }

func (s *helpScreen) Kind() screenKind { return screenHelp }
func (s *helpScreen) Footer() string   { return "Esc 返回" }
func (s *helpScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
	}
	return s, nil
}
func (s *helpScreen) View(width int) string {
	return "按键帮助\n\n" +
		"Ctrl+S 保存当前配置\n" +
		"Ctrl+V 运行前四级校验\n" +
		"Ctrl+P 预览将写出的 JSON\n" +
		"Enter 进入 / 编辑\n" +
		"Esc 返回（表单修改保留）\n" +
		"u 还原本条目\n" +
		"Ctrl+Q 退出（有修改时三选一）\n"
}

type exitChoice int

const (
	exitSave exitChoice = iota
	exitDiscard
	exitCancel
)

type exitConfirmScreen struct {
	app    *App
	choice exitChoice
}

func (s *exitConfirmScreen) Kind() screenKind { return screenExitConfirm }
func (s *exitConfirmScreen) Footer() string   { return "←/→ 选择  Enter 确认  Esc 取消" }
func (s *exitConfirmScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyBack:
		s.app.pop()
	case "left", "h":
		if s.choice > exitSave {
			s.choice--
		}
	case "right", "l", "tab":
		if s.choice < exitCancel {
			s.choice++
		}
	case keyEnter:
		switch s.choice {
		case exitCancel:
			s.app.pop()
		case exitDiscard:
			s.app.quitting = true
			return s, tea.Quit
		case exitSave:
			if err := s.app.save(); err != nil {
				s.app.message = err.Error()
				s.app.pop()
				return s, nil
			}
			s.app.quitting = true
			return s, tea.Quit
		}
	}
	return s, nil
}
func (s *exitConfirmScreen) View(width int) string {
	labels := []string{"保存并继续", "放弃修改", "取消"}
	var b strings.Builder
	b.WriteString("有未保存的修改\n\n")
	for i, label := range labels {
		if exitChoice(i) == s.choice {
			b.WriteString(selStyle.Render("› [" + label + "]"))
		} else {
			b.WriteString("  " + label)
		}
		b.WriteString("    ")
	}
	return b.String()
}

func inboundIndexFromPath(path string) (int, bool) {
	const prefix = "$.inbounds["
	if !strings.HasPrefix(path, prefix) {
		return 0, false
	}
	rest := strings.TrimPrefix(path, prefix)
	end := strings.IndexByte(rest, ']')
	if end < 0 {
		return 0, false
	}
	n, err := strconv.Atoi(rest[:end])
	return n, err == nil
}
