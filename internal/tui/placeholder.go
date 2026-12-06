package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	hintStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

// Placeholder 是 M0 的根模型占位实现；M6 由屏幕栈替换。
type Placeholder struct {
	width  int
	height int
}

func NewPlaceholder() Placeholder {
	return Placeholder{width: 80, height: 24}
}

func (m Placeholder) Init() tea.Cmd { return nil }

func (m Placeholder) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+q" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Placeholder) View() tea.View {
	content := titleStyle.Render("XrayForge") + "\n\n" +
		"Xray 配置管理工具\n\n" +
		hintStyle.Render("Ctrl+Q 退出")
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}
