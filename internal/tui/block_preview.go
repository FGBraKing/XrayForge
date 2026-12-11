package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

// blockPreviewScreen 预览当前编辑块的键值。
// 结构体与数组只显示折叠摘要（如「3 个键」），不嵌套展开：
// 这个屏用于快速核对「这一块有哪些键」，需要全文时用 Ctrl+P。
type blockPreviewScreen struct {
	app     *App
	title   string
	entries []app.BlockPreviewEntry
	cursor  int
}

func newBlockPreviewScreen(a *App, title string, entries []app.BlockPreviewEntry) *blockPreviewScreen {
	return &blockPreviewScreen{app: a, title: title, entries: entries}
}

func (s *blockPreviewScreen) Kind() screenKind { return screenPreview }
func (s *blockPreviewScreen) Footer() string {
	return "↑↓/j k 滚动  Esc 返回"
}

func (s *blockPreviewScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
		if s.cursor < len(s.entries)-1 {
			s.cursor++
		}
	case keyPageUp:
		s.cursor = max(0, s.cursor-s.app.listLimit())
	case keyPageDown:
		s.cursor = min(len(s.entries)-1, s.cursor+s.app.listLimit())
	case keyBack:
		s.app.pop()
	}
	return s, nil
}

func (s *blockPreviewScreen) View(width int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n\n", titleStyle.Render(s.title),
		hintStyle.Render(fmt.Sprintf("%d 个键（结构体与数组已折叠）", len(s.entries))))
	if len(s.entries) == 0 {
		b.WriteString(hintStyle.Render("（该块没有键值）") + "\n")
		return b.String()
	}
	start, end := listWindow(s.cursor, len(s.entries), s.app.listLimit())
	for i := start; i < end; i++ {
		entry := s.entries[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		value := entry.Value
		if entry.Folded {
			// 折叠值用省略符号标记，一眼能看出这里还有结构没展开。
			value = "… " + value
		}
		fmt.Fprintf(&b, "%s%s  %s  %s\n", marker,
			sectionColumn(entry.Key, 22), sectionColumn(entry.Kind, 8), value)
	}
	return b.String()
}
