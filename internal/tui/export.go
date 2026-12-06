package tui

import (
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type exportStep int

const (
	exportPathStep exportStep = iota
	exportConfirmStep
)

type exportScreen struct {
	app       *App
	form      *huh.Form
	value     string
	step      exportStep
	overwrite bool
	message   string
}

func newExportScreen(a *App) *exportScreen {
	s := &exportScreen{app: a}
	s.value = "xray-config.json"
	if a.session != nil && a.session.SourcePath() != "" {
		s.value = a.session.SourcePath()
	}
	s.rebuild()
	return s
}

func (s *exportScreen) rebuild() {
	input := huh.NewInput().Key("path").Title("导出到（自动补 .json）").Value(&s.value)
	s.form = huh.NewForm(huh.NewGroup(input)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
}

func (s *exportScreen) Kind() screenKind { return screenExport }
func (s *exportScreen) Footer() string {
	if s.step == exportConfirmStep {
		return "y/Enter 覆盖  n/Esc 取消"
	}
	return "Enter 导出  Esc 返回"
}

func (s *exportScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if ok && key.String() == keyBack {
		if s.step == exportConfirmStep {
			s.step = exportPathStep
			return s, nil
		}
		s.app.pop()
		return s, nil
	}
	if s.step == exportConfirmStep {
		switch key.String() {
		case "y", keyEnter:
			s.doExport(true)
		case "n":
			s.step = exportPathStep
		}
		return s, nil
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	if s.form.State == huh.StateCompleted {
		s.value = strings.TrimSpace(s.value)
		if filepath.Ext(s.value) == "" {
			s.value += ".json"
		}
		if s.hasErrors() && !s.overwrite {
			s.message = "当前仍有 error；Enter 再次确认仍然导出，Esc 返回修改"
			s.overwrite = true
			return s, nil
		}
		s.doExport(false)
	}
	return s, cmd
}

func (s *exportScreen) hasErrors() bool {
	for _, issue := range s.app.session.ValidateLocal() {
		if issue.Severity == 0 {
			return true
		}
	}
	return false
}

func (s *exportScreen) doExport(overwrite bool) {
	if s.app.configs == nil {
		s.message = "配置库未连接，无法导出"
		return
	}
	result, err := s.app.configs.ExportView(s.app.session, s.value, overwrite)
	if IsExportConfirmation(err) {
		s.step = exportConfirmStep
		s.message = "目标已存在且内容不同；确认覆盖？旧文件会保存为 .bak"
		return
	}
	if err != nil {
		s.message = err.Error()
		return
	}
	switch {
	case result.Unchanged:
		s.message = "目标内容相同，未写入"
	case result.BackedUp:
		s.message = "已覆盖，旧文件备份为 " + s.value + ".bak"
	default:
		s.message = "已导出到 " + s.value
	}
	s.app.message = s.message
	s.app.pop()
}

func (s *exportScreen) View(width int) string {
	if s.step == exportConfirmStep || s.message != "" {
		return warnStyle.Render(s.message) + "\n"
	}
	return s.form.View()
}
