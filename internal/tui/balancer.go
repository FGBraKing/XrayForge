package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type balancerListScreen struct {
	app    *App
	cursor int
}

func newBalancerListScreen(a *App) *balancerListScreen { return &balancerListScreen{app: a} }
func (s *balancerListScreen) Kind() screenKind         { return screenSegment }
func (s *balancerListScreen) Footer() string {
	return "Enter 编辑  e 完整 JSON  n 新增  d 删除  Esc 返回"
}

func (s *balancerListScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	items := s.app.session.Balancers()
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(items)-1 {
			s.cursor++
		}
	case keyEnter:
		if s.cursor < len(items) {
			s.app.push(newBalancerForm(s.app, s.cursor))
		}
	case "e":
		if s.cursor < len(items) {
			index := s.cursor
			s.app.push(newJSONEditScreen(s.app, "routing.balancers["+strconv.Itoa(index)+"]",
				s.app.session.BalancerJSON(index), func(raw string) error {
					return s.app.session.UpdateBalancerJSON(index, raw)
				}))
		}
	case "n":
		if err := s.app.session.AddBalancer(`{"tag":"balancer","selector":[]}`); err != nil {
			s.app.message = err.Error()
			return s, nil
		}
		s.cursor = len(s.app.session.Balancers()) - 1
		s.app.push(newBalancerForm(s.app, s.cursor))
	case "d":
		if s.cursor < len(items) {
			index := s.cursor
			s.app.pushConfirm(confirmDeleteItem, "", "routing.balancers["+strconv.Itoa(index)+"]")
			confirm := s.app.stack[len(s.app.stack)-1].(*confirmScreen)
			confirm.action = func() error {
				s.app.session.DeleteBalancer(index)
				if s.cursor > 0 {
					s.cursor--
				}
				return nil
			}
		}
	}
	return s, nil
}

func (s *balancerListScreen) View(width int) string {
	out := "routing.balancers\n\n"
	items := s.app.session.Balancers()
	start, end := listWindow(s.cursor, len(items), s.app.listLimit())
	for i := start; i < end; i++ {
		item := items[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		out += marker + strconv.Itoa(item.Index) + "  " + item.Tag + "\n"
	}
	if len(s.app.session.Balancers()) == 0 {
		out += "（无 balancer；按 n 新增）\n"
	}
	return out
}

type balancerForm struct {
	app    *App
	index  int
	values map[string]*string
	form   *huh.Form
	fields []huh.Field
}

func newBalancerForm(a *App, index int) *balancerForm {
	s := &balancerForm{app: a, index: index, values: map[string]*string{}}
	existing := a.session.BalancerFormValues(index)
	defs := []dnsServerFieldDef{
		{name: "tag", title: "balancer tag（必填）"},
		{name: "selector", title: "出站标签前缀，每行一个（必填）", multiline: true},
		{name: "strategy.type", title: "策略：random / roundRobin / leastPing / leastLoad"},
		{name: "strategy.settings", title: "策略设置 JSON 对象", multiline: true},
		{name: "fallbackTag", title: "fallbackTag（可选）"},
	}
	fields := make([]huh.Field, 0, len(defs))
	tags := a.session.OutboundTags()
	for _, def := range defs {
		v := existing[def.name]
		if def.multiline {
			fields = append(fields, multilineText(def.name, def.title, &v, 4))
		} else {
			input := huh.NewInput().Key(def.name).Title(def.title).Value(&v)
			if def.name == "selector" && len(tags) > 0 {
				input = input.Suggestions(tags)
			}
			fields = append(fields, input)
		}
		s.values[def.name] = &v
	}
	s.fields = fields
	s.form = huh.NewForm(huh.NewGroup(fields...).Title("routing.balancers[" + strconv.Itoa(index) + "]")).
		WithShowHelp(false).WithShowErrors(true).WithKeyMap(textNewlineKeyMap())
	_ = s.form.Init()
	return s
}

func (s *balancerForm) Kind() screenKind { return screenForm }
func (s *balancerForm) Footer() string   { return "Esc 返回（自动应用）" }

func (s *balancerForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if handled, cmd := wrapFormTab(s.form, s.fields, key); handled {
			return s, cmd
		}
		if key.String() == keyEnter && enterOnLastField(s.form, s.fields, key) {
			if err := s.commit(); err != nil {
				s.app.message = err.Error()
				return s, nil
			}
			s.app.pop()
			return s, nil
		}
		if key.String() == keyBack {
			if err := s.commit(); err != nil {
				s.app.message = err.Error()
				return s, nil
			}
			s.app.pop()
			return s, nil
		}
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	return s, cmd
}

func (s *balancerForm) commit() error {
	values := map[string]string{}
	for name, ptr := range s.values {
		values[name] = *ptr
	}
	return s.app.session.UpdateBalancerValues(s.index, values)
}

func (s *balancerForm) View(width int) string { return s.form.View() }
