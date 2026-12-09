package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type targetKind int

const (
	targetOutbound targetKind = iota
	targetBalancer
)

type targetOption struct {
	label  string
	value  string
	kind   targetKind
	action string // manual / clear / tag
}

// tagPickerScreen 为一条 routing 规则选择 outboundTag 或 balancerTag。
type tagPickerScreen struct {
	app        *App
	ruleIndex  int
	options    []targetOption
	cursor     int
	manual     bool
	manualKind targetKind
	value      string
	form       *huh.Form
	message    string
}

func newTagPickerScreen(a *App, ruleIndex int) *tagPickerScreen {
	s := &tagPickerScreen{app: a, ruleIndex: ruleIndex}
	s.options = append(s.options,
		targetOption{label: "手动输入 outbound tag（允许尚未创建的标签）", action: "manual-outbound", kind: targetOutbound},
		targetOption{label: "手动输入 balancer tag（允许尚未创建的标签）", action: "manual-balancer", kind: targetBalancer},
		targetOption{label: "清除 outboundTag / balancerTag", action: "clear"},
	)
	for _, tag := range a.session.OutboundTags() {
		s.options = append(s.options, targetOption{label: "出站  " + tag, value: tag, kind: targetOutbound})
	}
	for _, balancer := range a.session.Balancers() {
		if balancer.Tag != "" {
			s.options = append(s.options, targetOption{label: "balancer  " + balancer.Tag, value: balancer.Tag, kind: targetBalancer})
		}
	}
	return s
}

func (s *tagPickerScreen) Kind() screenKind { return screenPathInput }
func (s *tagPickerScreen) Footer() string {
	if s.manual {
		return "Enter 应用  Esc 返回选项"
	}
	return "↑/↓ 选择  Enter 应用  Esc 取消"
}

func (s *tagPickerScreen) startManual(kind targetKind) {
	s.manual = true
	s.manualKind = kind
	input := huh.NewInput().Key("tag").Title("手动输入目标 tag").Value(&s.value)
	s.form = huh.NewForm(huh.NewGroup(input)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
}

func (s *tagPickerScreen) apply(option targetOption) error {
	switch option.action {
	case "manual-outbound", "manual-balancer":
		s.startManual(option.kind)
		return nil
	case "clear":
		return s.app.session.UpdateRoutingTarget(s.ruleIndex, "outbound", "")
	}
	target := "outbound"
	if option.kind == targetBalancer {
		target = "balancer"
	}
	return s.app.session.UpdateRoutingTarget(s.ruleIndex, target, option.value)
}

func (s *tagPickerScreen) closeWithMessage(err error) {
	if err != nil {
		s.message = err.Error()
		return
	}
	s.app.message = "已更新规则目标"
	s.app.pop()
}

func (s *tagPickerScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, isKey := msg.(tea.KeyPressMsg)
	if s.manual {
		if isKey && key.String() == keyBack {
			s.manual = false
			return s, nil
		}
		model, cmd := s.form.Update(msg)
		if updated, ok := model.(*huh.Form); ok {
			s.form = updated
		}
		if s.form.State == huh.StateCompleted {
			if s.value == "" {
				s.message = "tag 不能为空；如需清除请选择「清除目标」"
				s.manual = false
				return s, nil
			}
			target := "outbound"
			if s.manualKind == targetBalancer {
				target = "balancer"
			}
			s.closeWithMessage(s.app.session.UpdateRoutingTarget(s.ruleIndex, target, s.value))
		}
		return s, cmd
	}
	if !isKey {
		return s, nil
	}
	name := key.String()

	switch name {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(s.options)-1 {
			s.cursor++
		}
	case keyEnter:
		option := s.options[s.cursor]
		if option.action == "manual-outbound" || option.action == "manual-balancer" {
			s.startManual(option.kind)
			return s, nil
		}
		s.closeWithMessage(s.apply(option))
	}
	return s, nil
}

func (s *tagPickerScreen) View(width int) string {
	if s.manual {
		view := s.form.View()
		if s.message != "" {
			view += "\n" + errStyle.Render(s.message)
		}
		return view
	}
	out := "选择规则目标 · routing.rules[" + fmt.Sprintf("%d", s.ruleIndex) + "]\n\n"
	start, end := listWindow(s.cursor, len(s.options), s.app.listLimit()-3)
	for i := start; i < end; i++ {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		out += marker + s.options[i].label + "\n"
	}
	if s.message != "" {
		out += "\n" + errStyle.Render(s.message)
	}
	return out
}
