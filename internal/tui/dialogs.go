package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type pathInputKind int

const (
	pathImport pathInputKind = iota
	pathRename
)

type pathInputScreen struct {
	app   *App
	kind  pathInputKind
	item  ConfigSummary
	form  *huh.Form
	value string
}

func newPathInputScreen(a *App, kind pathInputKind, items ...ConfigSummary) *pathInputScreen {
	s := &pathInputScreen{app: a, kind: kind}
	title := "导入 JSON/JSONC 文件路径"
	if kind == pathRename && len(items) > 0 {
		s.item = items[0]
		s.value = s.item.Name
		title = "新的配置名称"
	}
	input := huh.NewInput().Key("path").Title(title).Value(&s.value)
	s.form = huh.NewForm(huh.NewGroup(input)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *pathInputScreen) Kind() screenKind { return screenPathInput }
func (s *pathInputScreen) Footer() string   { return "Enter 确认  Esc 取消" }

func (s *pathInputScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
		return s, nil
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	if s.form.State == huh.StateCompleted {
		switch s.kind {
		case pathImport:
			s.importPath(strings.TrimSpace(s.value))
		case pathRename:
			if err := s.app.configs.Rename(s.item.ID, strings.TrimSpace(s.value)); err != nil {
				s.app.message = err.Error()
			}
		}
		s.app.pop()
	}
	return s, cmd
}

func (s *pathInputScreen) importPath(path string) {
	if path == "" || s.app.configs == nil {
		return
	}
	session, err := s.app.configs.ImportAndStore(path, "")
	if err != nil {
		s.app.message = err.Error()
		return
	}
	s.app.openSession(session)
}

func (s *pathInputScreen) View(width int) string { return s.form.View() }

type confirmKind int

const (
	confirmDeleteConfig confirmKind = iota
	confirmDeleteItem
)

type confirmScreen struct {
	app    *App
	kind   confirmKind
	id     string
	name   string
	action func() error
}

func (a *App) pushConfirm(kind confirmKind, id, name string) {
	a.push(&confirmScreen{app: a, kind: kind, id: id, name: name})
}

func (s *confirmScreen) Kind() screenKind { return screenConfirm }
func (s *confirmScreen) Footer() string   { return "y/Enter 确认  n/Esc 取消" }

func (s *confirmScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyBack, "n":
		s.app.pop()
	case "y", keyEnter:
		var err error
		if s.action != nil {
			err = s.action()
		} else if s.kind == confirmDeleteConfig && s.app.configs != nil {
			err = s.app.configs.MoveToTrash(s.id)
		}
		if err != nil {
			s.app.message = err.Error()
		}
		s.app.pop()
		if list, ok := s.app.stack[len(s.app.stack)-1].(*configListScreen); ok {
			list.reload()
		}
	}
	return s, nil
}

func (s *confirmScreen) View(width int) string {
	return warnStyle.Render("确认："+s.name+"？") + "\n\n该操作会移入回收站，可在存储目录中恢复。"
}
