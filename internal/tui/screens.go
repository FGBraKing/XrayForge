package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/validation"
)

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
	case keyRevalidate:
		s.app.pop()
		return s, s.app.runValidation()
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
		b.WriteString(okStyle.Render("✓ 未发现问题（原生校验结果以 Ctrl+V 为准）") + "\n")
	}
	for _, is := range s.issues {
		if is.Downgraded {
			b.WriteString(hintStyle.Render("部分规则因二进制版本不一致已降级为 warning") + "\n")
			break
		}
	}
	start, end := listWindow(s.cursor, len(s.issues), s.app.listLimit()-3)
	for i := start; i < end; i++ {
		is := s.issues[i]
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
	app       *App
	text      string
	offset    int
	query     string
	searching bool
}

func (s *previewScreen) Kind() screenKind { return screenPreview }

func (s *previewScreen) Footer() string {
	footer := footerText(keyBack, keySearch, keyUp, keyDown)
	if s.query != "" {
		footer += "  " + fmt.Sprintf("匹配 %d", s.matchCount())
	}
	if s.searching {
		footer = "搜索：" + s.query + "  Enter 定位  Esc 取消"
	}
	return footer
}

func (s *previewScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	name := key.String()
	if s.searching {
		switch name {
		case keyEnter:
			s.searching = false
			if i := s.findMatch(s.offset); i >= 0 {
				s.offset = i
			}
		case keyBack:
			s.searching = false
		case "backspace":
			if len(s.query) > 0 {
				s.query = s.query[:len(s.query)-1]
			}
		default:
			if len(name) == 1 && name[0] >= 32 {
				s.query += name
				if i := s.findMatch(0); i >= 0 {
					s.offset = i
				}
			}
		}
		return s, nil
	}
	switch name {
	case keyBack:
		s.app.pop()
	case keySearch:
		s.query, s.searching = "", true
	case keyUp:
		if s.offset > 0 {
			s.offset--
		}
	case keyDown:
		s.offset++
	case keyPageUp:
		s.offset -= max(s.app.height-6, 5)
	case keyPageDown:
		s.offset += max(s.app.height-6, 5)
	}
	return s, nil
}

func (s *previewScreen) lines() []string { return strings.Split(s.text, "\n") }

func (s *previewScreen) matchCount() int {
	if s.query == "" {
		return 0
	}
	n := 0
	for _, line := range s.lines() {
		if strings.Contains(strings.ToLower(line), strings.ToLower(s.query)) {
			n++
		}
	}
	return n
}

func (s *previewScreen) findMatch(from int) int {
	if s.query == "" {
		return -1
	}
	lines := s.lines()
	for i := max(from, 0); i < len(lines); i++ {
		if strings.Contains(strings.ToLower(lines[i]), strings.ToLower(s.query)) {
			return i
		}
	}
	return -1
}

func (s *previewScreen) View(width int) string {
	lines := s.lines()
	limit := max(s.app.height-6, 5)
	total := len(lines)
	start := min(max(s.offset, 0), max(total-limit, 0))
	end := min(start+limit, total)
	body := lines[start:end]
	var b strings.Builder
	fmt.Fprintf(&b, "预览（第 %d–%d 行 / 共 %d 行）\n", start+1, end, total)
	b.WriteString(hintStyle.Render(strings.Join(body, "\n")))
	return b.String()
}

type helpScreen struct {
	app    *App
	offset int
}

func (s *helpScreen) Kind() screenKind { return screenHelp }
func (s *helpScreen) Footer() string   { return "j/k 滚动  PgUp/PgDn 翻页  Esc 返回" }

func (s *helpScreen) lines() []string { return strings.Split(helpText(), "\n") }

func (s *helpScreen) pageSize() int { return max(s.app.listLimit()-1, 1) }

// clampOffset 保证滚动偏移在可用高度内，缩放后调用可避免越界空屏。
func (s *helpScreen) clampOffset() {
	total := len(s.lines())
	s.offset = min(max(s.offset, 0), max(total-s.app.listLimit(), 0))
}

func (s *helpScreen) scrollBy(delta int) {
	s.offset += delta
	s.clampOffset()
}

func (s *helpScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		s.clampOffset()
	case tea.KeyPressMsg:
		switch m.String() {
		case keyBack:
			s.app.pop()
		case keyUp, "k":
			s.scrollBy(-1)
		case keyDown, "j":
			s.scrollBy(1)
		case keyPageUp:
			s.scrollBy(-s.pageSize())
		case keyPageDown:
			s.scrollBy(s.pageSize())
		}
	}
	return s, nil
}

// View 按可用高度裁剪帮助正文，避免长内容把底部提示推出屏幕。
func (s *helpScreen) View(width int) string {
	lines := s.lines()
	limit := max(s.app.listLimit(), 1)
	s.clampOffset()
	end := min(s.offset+limit, len(lines))
	return strings.Join(lines[s.offset:end], "\n")
}

// unknownFieldsScreen 只读列出当前 settings 的未知键，不提供任何写回入口。
type unknownFieldsScreen struct {
	app  *App
	keys []string
}

func newUnknownFieldsScreen(a *App, keys []string) Screen {
	return &unknownFieldsScreen{app: a, keys: keys}
}

func (s *unknownFieldsScreen) Kind() screenKind { return screenSegment }
func (s *unknownFieldsScreen) Footer() string   { return footerText(keyBack) }

func (s *unknownFieldsScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
	}
	return s, nil
}

func (s *unknownFieldsScreen) View(width int) string {
	var b strings.Builder
	b.WriteString("未支持字段（只读；原值原样保留）\n\n")
	for _, key := range s.keys {
		fmt.Fprintf(&b, "  %s\n", key)
	}
	return b.String()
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
		s.app.pending = nil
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
			if s.app.pending != nil {
				pending := s.app.pending
				s.app.pending = nil
				s.app.pop()
				s.app.openSession(pending)
				return s, nil
			}
			s.app.quitting = true
			return s, tea.Quit
		case exitSave:
			if err := s.app.save(); err != nil {
				s.app.message = err.Error()
				s.app.pop()
				return s, nil
			}
			if s.app.pending != nil {
				pending := s.app.pending
				s.app.pending = nil
				s.app.pop()
				s.app.openSession(pending)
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

func sectionIndexFromPath(path, section string) (int, bool) {
	prefix := "$." + section + "["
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
