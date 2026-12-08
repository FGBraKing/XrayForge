package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

type configListScreen struct {
	app     *App
	items   []ConfigSummary
	cursor  int
	message string
}

func newConfigListScreen(a *App) *configListScreen {
	s := &configListScreen{app: a}
	s.reload()
	return s
}

func (s *configListScreen) Kind() screenKind { return screenConfigList }
func (s *configListScreen) Footer() string {
	return "Enter 打开  n 新建  i 导入  r 重命名  c 复制  d 删除  t 回收站  T 清空回收站  , 设置  ? 帮助  Ctrl+Q 退出"
}

func (s *configListScreen) reload() {
	if s.app.configs == nil {
		s.message = "配置库未连接；可通过启动参数导入"
		return
	}
	items, err := s.app.configs.ListSummaries()
	if err != nil {
		s.message = err.Error()
		return
	}
	s.message = ""
	s.items = items
	if s.cursor >= len(items) {
		s.cursor = max(0, len(items)-1)
	}
}

func (s *configListScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
		s.openCurrent()
	case "n":
		if s.app.configs == nil {
			s.message = "配置库未连接"
			return s, nil
		}
		session, err := s.app.configs.Create("未命名配置")
		if err != nil {
			s.message = err.Error()
			return s, nil
		}
		s.app.openSession(session)
	case "i":
		s.app.push(newPathInputScreen(s.app, pathImport))
	case "r":
		if len(s.items) > 0 {
			s.app.push(newPathInputScreen(s.app, pathRename, s.items[s.cursor]))
		}
	case "c":
		if len(s.items) > 0 && s.app.configs != nil {
			s.app.push(newPathInputScreen(s.app, pathCopy, s.items[s.cursor]))
		}
	case "d":
		if len(s.items) > 0 {
			s.app.pushConfirm(confirmDeleteConfig, s.items[s.cursor].ID, s.items[s.cursor].Name)
		}
	case "t":
		if s.app.configs != nil {
			s.app.push(newTrashScreen(s.app))
		}
	case "T":
		if s.app.configs != nil {
			s.app.pushConfirm(confirmEmptyTrash, "", "")
		}
	case ",":
		s.app.push(newSettingsScreen(s.app))
	case keyBack:
		if len(s.app.stack) == 1 {
			s.app.quitting = true
			return s, tea.Quit
		}
		s.app.pop()
	}
	return s, nil
}

func (s *configListScreen) openCurrent() {
	if len(s.items) == 0 || s.app.configs == nil {
		return
	}
	item := s.items[s.cursor]
	session, err := s.app.configs.Load(item.ID)
	if err != nil {
		s.message = err.Error()
		return
	}
	s.app.requestOpenSession(session)
}

func (s *configListScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("配置库"))
	b.WriteString("    " + hintStyle.Render(s.app.xrayStatus) + "\n\n")
	if len(s.items) == 0 {
		b.WriteString("（暂无配置；按 n 新建，按 i 导入 JSON/JSONC）\n")
	}
	start, end := listWindow(s.cursor, len(s.items), s.app.listLimit())
	for i := start; i < end; i++ {
		item := s.items[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		issues := hintStyle.Render("未校验")
		if item.Validated {
			issues = okStyle.Render("✓ 0")
			if item.Errors > 0 {
				issues = errStyle.Render(fmt.Sprintf("✗ %d", item.Errors))
			} else if item.Warnings > 0 {
				issues = warnStyle.Render(fmt.Sprintf("⚠ %d", item.Warnings))
			}
		}
		fmt.Fprintf(&b, "%s%s  %s  ↑%d ↓%d  %s\n", marker, item.Name,
			hintStyle.Render(item.Modified.Format(time.DateTime)), item.Inbounds, item.Outbounds, issues)
	}
	if s.message != "" {
		b.WriteString("\n" + warnStyle.Render(s.message) + "\n")
	}
	if s.app.message != "" {
		b.WriteString("\n" + s.app.message + "\n")
	}
	return b.String()
}

func (a *App) openSession(session *app.Session) {
	if a.settings != nil {
		a.settings.PrepareSession(session)
	}
	a.session = session
	a.stack = []Screen{newOverviewScreen(a)}
	a.message = ""
	a.pending = nil
}

func (a *App) requestOpenSession(session *app.Session) {
	if a.session != nil && a.session.Dirty {
		a.pending = session
		a.pushExitConfirm()
		return
	}
	a.openSession(session)
}
