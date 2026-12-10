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
func (s *templateScreen) Footer() string   { return "↑↓/j k 选择  Enter 新建  Esc 返回" }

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
	return s, nil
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
	for i, choice := range s.choices {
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
