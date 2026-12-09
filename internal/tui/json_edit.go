package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// jsonEditScreen 用于 Raw 结构的整体 JSON 编辑；不做字段级猜测。
type jsonEditScreen struct {
	app     *App
	title   string
	value   string
	onSave  func(string) error
	form    *huh.Form
	message string
	// successMessage 为保存成功后的提示；为空时使用通用文案。
	successMessage string
}

func newJSONEditScreen(a *App, title, initial string, onSave func(string) error) *jsonEditScreen {
	s := &jsonEditScreen{app: a, title: title, value: initial, onSave: onSave}
	text := huh.NewText().Key("json").Title(title + "（JSONC；保存时检查语法）").Value(&s.value)
	s.form = huh.NewForm(huh.NewGroup(text)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *jsonEditScreen) Kind() screenKind { return screenJSONEdit }
func (s *jsonEditScreen) Footer() string {
	return "Ctrl+S 应用  Esc 返回（不保留本次编辑）"
}

func (s *jsonEditScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case keyBack:
			s.app.pop()
			return s, nil
		case keySave, keyEnter:
			// Text 中 Enter 用于换行；Ctrl+S 才提交。
			if key.String() == keySave {
				if err := s.onSave(s.value); err != nil {
					s.message = err.Error()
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
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	return s, cmd
}

func (s *jsonEditScreen) View(width int) string {
	view := s.form.View()
	if s.message != "" {
		view += "\n" + errStyle.Render(s.message)
	}
	return view
}
