package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// templateScreen 在配置库 n 新建时提供空白配置与内置模板选择。
type templateScreen struct {
	app     *App
	choices []templateChoice
	cursor  int
	message string
}

type templateChoice struct {
	id          string
	name        string
	description string
}

func newTemplateScreen(a *App) *templateScreen {
	s := &templateScreen{app: a}
	s.choices = append(s.choices, templateChoice{
		id: "", name: "空白配置", description: "只有 inbounds / outbounds 空数组",
	})
	if a.configs != nil {
		for _, tpl := range a.configs.ListTemplates() {
			s.choices = append(s.choices, templateChoice{
				id: tpl.ID, name: tpl.Name, description: tpl.Description + "；来源 " + tpl.Source,
			})
		}
	} else {
		s.message = "配置库未连接"
	}
	return s
}

func (s *templateScreen) Kind() screenKind { return screenTemplate }
func (s *templateScreen) Footer() string {
	footer := "↑↓/j k 选择  Enter 新建  Esc 返回"
	if len(s.choices) > s.visibleChoices() {
		footer += fmt.Sprintf("  第 %d/%d 项", s.cursor+1, len(s.choices))
	}
	return footer
}

// visibleChoices 返回当前终端高度下能完整显示的模板条数。
// 每条模板占两行（名称 + 说明），标题与空行占两行，因此按剩余行数折半并至少保留一条。
func (s *templateScreen) visibleChoices() int {
	lines := s.app.listLimit() - 2
	if lines < 1 {
		lines = 1
	}
	visible := lines / 2
	if visible < 1 {
		visible = 1
	}
	if visible > len(s.choices) {
		visible = len(s.choices)
	}
	return visible
}

func (s *templateScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(s.choices)-1 {
			s.cursor++
		}
	case keyEnter:
		s.createCurrent()
	case keyBack:
		s.app.pop()
	}
	s.clampCursor()
	return s, nil
}

// clampCursor 保证光标始终落在可选项范围内，避免列表变化后越界。
func (s *templateScreen) clampCursor() {
	if len(s.choices) == 0 {
		s.cursor = 0
		return
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
	if s.cursor > len(s.choices)-1 {
		s.cursor = len(s.choices) - 1
	}
}

func (s *templateScreen) createCurrent() {
	if s.app.configs == nil || len(s.choices) == 0 {
		s.message = "配置库未连接"
		return
	}
	choice := s.choices[s.cursor]
	name := choice.name
	if choice.id == "" {
		name = "未命名配置"
	}
	session, err := s.app.configs.CreateFromTemplate(name, choice.id)
	if err != nil {
		s.message = err.Error()
		return
	}
	s.app.openSession(session)
}

func (s *templateScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("新建配置"))
	b.WriteString("\n\n")
	// 模板项占两行（名称 + 说明），窗口按行数折算为条目数，
	// 否则指针会随列表增长滚出终端可视区。
	start, end := listWindow(s.cursor, len(s.choices), s.visibleChoices())
	for i := start; i < end; i++ {
		choice := s.choices[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%s\n", marker, choice.name)
		b.WriteString("    " + hintStyle.Render(choice.description) + "\n")
	}
	if s.message != "" {
		b.WriteString("\n" + warnStyle.Render(s.message) + "\n")
	}
	return b.String()
}
