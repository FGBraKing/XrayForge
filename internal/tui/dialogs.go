package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/app"
)

type pathInputKind int

const (
	pathImport pathInputKind = iota
	pathRename
	pathCopy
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
	if (kind == pathRename || kind == pathCopy) && len(items) > 0 {
		s.item = items[0]
		s.value = s.item.Name
		title = "新的配置名称"
		if kind == pathCopy {
			s.value = s.item.Name + " 副本"
			title = "副本名称（原配置保持不变）"
		}
	}
	input := huh.NewInput().Key("path").Title(title).Value(&s.value)
	s.form = huh.NewForm(huh.NewGroup(input)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *pathInputScreen) Kind() screenKind { return screenPathInput }
func (s *pathInputScreen) Footer() string   { return "Enter 确认  Esc 取消" }

func (s *pathInputScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == keyBack {
			s.app.pop()
			return s, nil
		}
		if key.String() == keyEnter && strings.TrimSpace(s.value) == "" {
			s.app.message = "路径或名称不能为空"
			return s, nil
		}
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
		case pathCopy:
			if _, err := s.app.configs.Copy(s.item.ID, strings.TrimSpace(s.value)); err != nil {
				s.app.message = err.Error()
			}
		}
		s.app.pop()
		if list, ok := s.app.stack[len(s.app.stack)-1].(*configListScreen); ok {
			list.reload()
		}
	}
	return s, cmd
}

func (s *pathInputScreen) importPath(path string) {
	if path == "" || s.app.configs == nil {
		return
	}
	session, err := s.app.configs.ImportPath(path)
	if err != nil {
		s.app.message = err.Error()
		return
	}
	s.app.push(&importSummaryScreen{app: s.app, session: session, path: path})
}

func (s *pathInputScreen) View(width int) string { return s.form.View() }

type importSummaryScreen struct {
	app     *App
	session *app.Session
	path    string
}

func (s *importSummaryScreen) Kind() screenKind { return screenPathInput }
func (s *importSummaryScreen) Footer() string {
	return "Enter 确认导入并保存到配置库  Esc 取消"
}
func (s *importSummaryScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyEnter:
		stored, err := s.app.configs.ImportAndStore(s.path, "")
		if err != nil {
			s.app.message = err.Error()
			return s, nil
		}
		s.app.openSession(stored)
	}
	return s, nil
}
func (s *importSummaryScreen) View(width int) string {
	summary := s.session.ImportSummary()
	return "导入摘要\n\n" +
		fmt.Sprintf("入站 %d · 出站 %d · 路由规则 %d\n", summary.Inbounds, summary.Outbounds, summary.Rules) +
		fmt.Sprintf("注释段 %d · 未建模顶层段 %d\n\n", summary.Comments, summary.Unknown) +
		"注释、键顺序与原始字面量会原样保留。\n"
}

type confirmKind int

const (
	confirmDeleteConfig confirmKind = iota
	confirmDeleteItem
	confirmEmptyTrash
	confirmRestoreTrash
	confirmDeleteRawKey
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

func (a *App) pushConfirmWith(kind confirmKind, id, name string, action func() error) {
	a.push(&confirmScreen{app: a, kind: kind, id: id, name: name, action: action})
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
		} else if s.kind == confirmEmptyTrash && s.app.configs != nil {
			err = s.app.configs.EmptyTrash()
		}
		if err != nil {
			s.app.message = err.Error()
		}
		s.app.pop()
		// 确认动作可能改变回收站与配置库两处状态：恢复时栈顶是回收站，
		// 只刷新栈顶会漏掉下层的配置列表，因此统一刷新所有列表屏幕。
		s.app.reloadListScreens()
	}
	return s, nil
}

func (s *confirmScreen) View(width int) string {
	if s.kind == confirmEmptyTrash {
		return warnStyle.Render("确认清空回收站？") + "\n\n其中的配置与元数据将被永久删除，无法在应用内恢复。"
	}
	if s.kind == confirmRestoreTrash {
		return warnStyle.Render("确认恢复「"+s.name+"」？") + "\n\n恢复后将使用原配置 ID；若该 ID 已被占用则不会覆盖。"
	}
	if s.kind == confirmDeleteRawKey {
		return warnStyle.Render("确认删除「"+s.name+"」？") + "\n\n只删除该键，其余键、顺序与未知键保持不变。"
	}
	return warnStyle.Render("确认："+s.name+"？") + "\n\n该操作会移入回收站，可在存储目录中恢复。"
}

type trashScreen struct {
	app    *App
	items  []app.TrashItem
	cursor int
	msg    string
}

func newTrashScreen(a *App) *trashScreen {
	s := &trashScreen{app: a}
	s.reload()
	return s
}

func (s *trashScreen) reload() {
	items, err := s.app.configs.ListTrash()
	if err != nil {
		s.msg = err.Error()
		return
	}
	s.msg = ""
	s.items = items
	if s.cursor >= len(s.items) {
		s.cursor = max(0, len(s.items)-1)
	}
}

func (s *trashScreen) Kind() screenKind { return screenTrash }
func (s *trashScreen) Footer() string   { return "Enter 恢复  Esc 返回  T 清空回收站" }

func (s *trashScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
		if s.cursor < len(s.items)-1 {
			s.cursor++
		}
	case keyEnter:
		if len(s.items) == 0 {
			return s, nil
		}
		item := s.items[s.cursor]
		s.app.pushConfirmWith(confirmRestoreTrash, item.Key, item.Name, func() error {
			_, err := s.app.configs.RestoreFromTrash(item.Key)
			return err
		})
	case "T":
		s.app.pushConfirm(confirmEmptyTrash, "", "")
	case keyBack:
		s.app.pop()
	}
	return s, nil
}

func (s *trashScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("回收站") + "\n\n")
	if len(s.items) == 0 {
		b.WriteString("（回收站为空）\n")
	}
	start, end := listWindow(s.cursor, len(s.items), s.app.listLimit())
	for i := start; i < end; i++ {
		item := s.items[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%s  %s\n", marker, item.Name, hintStyle.Render(item.DeletedAt.Format(time.DateTime)))
	}
	if s.msg != "" {
		b.WriteString("\n" + warnStyle.Render(s.msg) + "\n")
	}
	return b.String()
}
