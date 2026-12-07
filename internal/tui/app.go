package tui

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/validation"
)

type screenKind int

const (
	screenOverview screenKind = iota
	screenInbounds
	screenForm
	screenIssues
	screenPreview
	screenHelp
	screenExitConfirm
	screenConfigList
	screenOutbounds
	screenSegment
	screenRouting
	screenStream
	screenDNS
	screenSettings
	screenPathInput
	screenConfirm
	screenExport
	screenJSONEdit
	screenSniffing
)

// App 是根模型，持有屏幕栈并统一拦截全局按键。
type App struct {
	session    *app.Session
	stack      []Screen
	width      int
	height     int
	message    string
	quitting   bool
	saveFunc   SaveFunc
	configs    app.ConfigServiceView
	settings   app.SettingsServiceView
	xrayStatus string
	pending    *app.Session
}

// Screen 由所有子屏幕实现。
type Screen interface {
	Kind() screenKind
	Update(tea.Msg) (Screen, tea.Cmd)
	View(width int) string
	Footer() string
}

func NewApp(session *app.Session) *App {
	a := &App{session: session, width: 100, height: 30, xrayStatus: "未知"}
	a.stack = []Screen{newOverviewScreen(a)}
	return a
}

// NewEmptyApp 启动到配置列表；没有库时仍可通过启动参数导入。
func NewEmptyApp() *App {
	a := &App{width: 100, height: 30, xrayStatus: "未知"}
	a.stack = []Screen{newConfigListScreen(a)}
	return a
}

// SetConfigService 注入配置用例；TUI 只依赖这里的窄接口。
func (a *App) SetConfigService(svc app.ConfigServiceView) { a.configs = svc }

func (a *App) SetSettingsService(svc app.SettingsServiceView) { a.settings = svc }

func (a *App) SetXrayStatus(status string) { a.xrayStatus = status }

func (a *App) Init() tea.Cmd { return nil }

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		for _, s := range a.stack {
			// huh 表单监听 WindowSizeMsg 来限高和计算宽度；其他屏幕按需处理。
			_, _ = s.Update(msg)
		}
	case validationDoneMsg:
		if msg.err != nil {
			a.message = msg.err.Error()
		} else {
			if a.configs != nil && a.session != nil && a.session.ID != "" && !a.session.Dirty {
				if err := a.configs.RecordValidation(a.session.ID, msg.issues); err != nil {
					a.message = "校验结果保存失败：" + err.Error()
				}
			}
			a.pushIssues(msg.issues)
		}
		return a, nil
	case tea.KeyPressMsg:
		key := msg.String()
		if key == keyQuit {
			if !a.commitTopForm() {
				return a, nil
			}
			if a.session != nil && a.session.Dirty && !a.confirmingExit() {
				a.pushExitConfirm()
				return a, nil
			}
			a.quitting = true
			return a, tea.Quit
		}
		// 模态编辑器先消费自己的 Ctrl+S；其余屏幕才是保存整个配置。
		if key == keySave {
			switch top := a.stack[len(a.stack)-1].(type) {
			case *jsonEditScreen:
				_, cmd := top.Update(msg)
				return a, cmd
			case *settingsScreen:
				return a, top.save()
			}
			if a.session != nil {
				if !a.commitTopForm() {
					return a, nil
				}
				if err := a.save(); err != nil {
					a.message = err.Error()
				} else {
					a.message = "已保存"
				}
				return a, nil
			}
		}
		if key == keyValidate && a.session != nil {
			if !a.commitTopForm() {
				return a, nil
			}
			return a, a.runValidation()
		}
		if key == keyPreview && a.session != nil {
			if !a.commitTopForm() {
				return a, nil
			}
			text, err := a.session.JSON()
			if err != nil {
				a.message = err.Error()
			} else {
				a.push(&previewScreen{app: a, text: string(text)})
			}
			return a, nil
		}
		if key == keyExport && a.session != nil {
			if !a.commitTopForm() {
				return a, nil
			}
			a.push(newExportScreen(a))
			return a, nil
		}
		if key == keySettings && a.configs != nil && !a.topCapturesText() {
			a.push(newSettingsScreen(a))
			return a, nil
		}
		if key == keyHelp && !a.topCapturesText() {
			a.push(&helpScreen{app: a})
			return a, nil
		}
		if key == keyLevels && a.session != nil {
			if form, ok := a.stack[len(a.stack)-1].(*segmentForm); ok && form.title == "policy" {
				if err := form.commit(); err != nil {
					a.message = err.Error()
					return a, nil
				}
				a.push(newPolicyLevelsScreen(a))
				return a, nil
			}
		}
	}
	if len(a.stack) == 0 {
		return a, tea.Quit
	}
	top := a.stack[len(a.stack)-1]
	_, cmd := top.Update(msg)
	// 屏幕是有状态指针；Update 原地修改，栈本身由 push/pop 管理。
	return a, cmd
}

func (a *App) View() tea.View {
	if a.quitting {
		return tea.NewView("")
	}
	if a.width < 80 || a.height < 24 {
		v := tea.NewView("终端过小：请至少使用 80×24（当前 " +
			strconv.Itoa(a.width) + "×" + strconv.Itoa(a.height) + "）")
		v.AltScreen = true
		return v
	}
	top := a.stack[len(a.stack)-1]
	body := top.View(a.width)
	footer := top.Footer()
	if a.message != "" {
		footer = a.message
	}
	content := titleStyle.Render("XrayForge "+app.Version) + "\n" + strings.Repeat("─", max(a.width-2, 20)) + "\n" + body
	if a.height > 0 {
		lines := strings.Count(content, "\n") + 1
		if lines < a.height-2 {
			content += strings.Repeat("\n", a.height-2-lines)
		}
	}
	content += "\n" + hintStyle.Render(footer)
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (a *App) push(s Screen) { a.stack = append(a.stack, s) }

func (a *App) pop() {
	if len(a.stack) > 1 {
		a.stack = a.stack[:len(a.stack)-1]
	}
}

func (a *App) pushIssues(issues []validation.Issue) {
	a.push(&issuesScreen{app: a, issues: issues})
}

func (a *App) confirmingExit() bool {
	return len(a.stack) > 0 && a.stack[len(a.stack)-1].Kind() == screenExitConfirm
}

func (a *App) pushExitConfirm() {
	a.push(&exitConfirmScreen{app: a})
}

func (a *App) save() error {
	// ConfigService 由 main 注入到 session 的保存函数；测试可替换。
	if a.saveFunc == nil {
		return nil
	}
	return a.saveFunc(a.session)
}

// SaveFunc 由入口装配，避免 TUI 直接依赖 storage。
type SaveFunc func(*app.Session) error

func (a *App) SetSaveFunc(f SaveFunc) { a.saveFunc = f }

// NavigateToIssue 解析路径并打开对应入站表单。
func (a *App) NavigateToIssue(path string) {
	if a.session == nil {
		a.message = "无法自动定位该问题"
		return
	}
	if index, ok := sectionIndexFromPath(path, "inbounds"); ok && index < len(a.session.Working.Inbounds) {
		a.popToSection(screenInbounds)
		a.openInbound(index)
		return
	}
	if index, ok := sectionIndexFromPath(path, "outbounds"); ok && index < len(a.session.Working.Outbounds) {
		a.popToSection(screenOutbounds)
		a.session.SnapshotOutbound(index)
		a.openOutbound(index)
		return
	}
	if strings.HasPrefix(path, "$.routing") {
		a.popToSection(screenRouting)
		a.push(newRoutingScreen(a))
		return
	}
	if strings.HasPrefix(path, "$.dns") {
		a.popToSection(screenDNS)
		a.push(newDNSScreen(a))
		return
	}
	a.message = "无法自动定位该问题；请使用 Ctrl+P 查看 JSON"
}

func (a *App) popToSection(kind screenKind) {
	for len(a.stack) > 1 {
		top := a.stack[len(a.stack)-1].Kind()
		if top == kind || top == screenOverview {
			return
		}
		a.pop()
	}
}

func (a *App) openInbound(index int) {
	if index < 0 || index >= len(a.session.Working.Inbounds) {
		return
	}
	a.session.SnapshotInbound(index)
	a.push(newInboundForm(a, index))
}

func (a *App) listLimit() int {
	if a.height <= 0 {
		return 20
	}
	return max(a.height-8, 3)
}

func listWindow(cursor, total, limit int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if limit <= 0 || total <= limit {
		return 0, total
	}
	start := max(0, cursor-limit+1)
	start = min(start, total-limit)
	return start, start + limit
}

type validationDoneMsg struct {
	issues []validation.Issue
	err    error
}

func (a *App) runValidation() tea.Cmd {
	session := a.session
	return func() tea.Msg {
		issues, err := session.ValidateAll(context.Background())
		return validationDoneMsg{issues: issues, err: err}
	}
}

// topCapturesText 表示当前屏幕的普通字符应进入输入框，而不是触发全局字符快捷键。
func (a *App) topCapturesText() bool {
	if len(a.stack) == 0 {
		return false
	}
	switch a.stack[len(a.stack)-1].(type) {
	case *inboundForm, *protocolForm, *scalarForm, *segmentForm, *routingRuleForm,
		*dnsServerForm, *balancerForm, *policyLevelForm, *streamScalarForm, *entryFormScreen,
		*jsonEditScreen, *pathInputScreen, *exportScreen, *settingsScreen:
		return true
	default:
		return false
	}
}

// commitTopForm 在全局动作前应用当前表单；返回 false 表示校验/解析失败，动作应中止。
func (a *App) commitTopForm() bool {
	if len(a.stack) == 0 {
		return true
	}
	var err error
	switch form := a.stack[len(a.stack)-1].(type) {
	case *inboundForm:
		err = form.commit()
	case *protocolForm:
		err = form.commit()
	case *scalarForm:
		err = form.commit()
	case *segmentForm:
		err = form.commit()
	case *routingRuleForm:
		err = form.commit()
	case *dnsServerForm:
		err = form.commit()
	case *balancerForm:
		err = form.commit()
	case *policyLevelForm:
		err = form.commit()
	case *entryFormScreen:
		err = form.commit()
	}
	if err != nil {
		a.message = err.Error()
		return false
	}
	return true
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	hintStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	warnStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	selStyle   = lipgloss.NewStyle().Bold(true)
)
