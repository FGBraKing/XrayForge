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
	limit := max(s.app.height-6, 5)
	if len(lines) > limit {
		lines = lines[:limit]
		lines = append(lines, "…（仅显示前 "+strconv.Itoa(limit)+" 行；导出可查看完整文件）")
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
		"Ctrl+E 导出文件\n" +
		", Xray 设置\n" +
		"J/K 调整条目或规则顺序\n" +
		"n 新建 / 添加，d 删除（需确认）\n" +
		"Enter 编辑；e 完整 JSON；b balancers；f 段设置\n" +
		"协议表单：Ctrl+T 传输，e 编辑 settings；policy：Ctrl+L 级别\n" +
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
