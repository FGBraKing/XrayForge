package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/jsonx"
)

const (
	jsonEditorMinLines = 5
	// jsonEditorChrome 预留标题、分隔线、行数提示与底部按键提示，避免编辑区把提示挤出屏幕。
	jsonEditorChrome = 9
)

// jsonEditorLines 按终端高度计算编辑区行数；窗口过小时保底 5 行。
func jsonEditorLines(height int) int {
	if height <= 0 {
		return 12
	}
	return max(height-jsonEditorChrome, jsonEditorMinLines)
}

// jsonEditScreen 用于 Raw 结构的整体 JSON 编辑；不做字段级猜测。
type jsonEditScreen struct {
	app     *App
	title   string
	value   string
	onSave  func(string) error
	form    *huh.Form
	text    *huh.Text
	lines   int
	message string
	// syntax 是最近一次语法检查结果；空串表示当前内容可解析。
	syntax string
	// successMessage 为保存成功后的提示；为空时使用通用文案。
	successMessage string
}

func newJSONEditScreen(a *App, title, initial string, onSave func(string) error) *jsonEditScreen {
	s := &jsonEditScreen{app: a, title: title, value: initial, onSave: onSave}
	s.text = standaloneText("json", title+"（JSONC；保存时检查语法）", &s.value).(*huh.Text)
	s.layout(a.height)
	return s
}

// layout 按窗口高度调整编辑区与 Group viewport；huh.Group 的 viewport 高度
// 只在创建时计算，必须显式同步，否则放大后会裁掉可见行。
func (s *jsonEditScreen) layout(height int) {
	s.lines = jsonEditorLines(height)
	if s.form == nil {
		s.form = huh.NewForm(huh.NewGroup(s.text)).
			WithShowHelp(false).WithShowErrors(true).WithKeyMap(standaloneTextKeyMap())
		_ = s.form.Init()
	}
	s.text.Lines(s.lines)
	s.form.WithHeight(s.lines + 2)
	refreshFormView(s.form)
}

func (s *jsonEditScreen) Kind() screenKind { return screenJSONEdit }
func (s *jsonEditScreen) Footer() string {
	return "Ctrl+S 应用  Esc 返回（不保留本次编辑）"
}

func (s *jsonEditScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		s.layout(size.Height)
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case keyBack:
			s.app.pop()
			return s, nil
		case keySave:
			if err := s.onSave(s.value); err != nil {
				s.message = err.Error()
				s.syntax = err.Error()
				return s, nil
			}
			s.app.message = s.successMessage
			if s.app.message == "" {
				s.app.message = "已应用 JSON 修改"
			}
			s.app.pop()
			return s, nil
		}
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	if _, ok := msg.(tea.KeyPressMsg); ok {
		s.checkSyntax()
	}
	return s, cmd
}

// checkSyntax 在每次编辑后更新语法状态；空内容允许（段表单用空串表示删除）。
func (s *jsonEditScreen) checkSyntax() {
	if strings.TrimSpace(s.value) == "" {
		s.syntax = "空内容（保存后删除该字段）"
		return
	}
	if _, err := jsonx.Parse([]byte(s.value)); err != nil {
		s.syntax = err.Error()
		return
	}
	s.syntax = ""
}

func (s *jsonEditScreen) View(width int) string {
	view := s.form.View()
	if s.syntax != "" {
		style := hintStyle
		if s.message != "" || !strings.HasPrefix(s.syntax, "空内容") {
			style = errStyle
		}
		view += "\n" + style.Render("语法："+s.syntax)
	} else {
		view += "\n" + okStyle.Render("语法：JSON/JSONC 可解析")
	}
	if s.message != "" {
		view += "\n" + errStyle.Render(s.message)
	}
	return view + "\n" + hintStyle.Render(s.lineHint())
}

// lineHint 显示总行数，内容超出可视区时提示滚动键。
func (s *jsonEditScreen) lineHint() string {
	total := strings.Count(s.value, "\n") + 1
	hint := fmt.Sprintf("共 %d 行", total)
	if total > s.lines {
		hint += "（超出可视区，PgUp/PgDn 滚动）"
	}
	return hint
}
