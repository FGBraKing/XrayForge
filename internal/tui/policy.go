package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

func policyLevelFieldDefs() []dnsServerFieldDef {
	return []dnsServerFieldDef{
		{name: "handshake", title: "握手超时秒数（留空不写）"},
		{name: "connIdle", title: "连接空闲秒数"},
		{name: "uplinkOnly", title: "仅上行秒数"},
		{name: "downlinkOnly", title: "仅下行秒数"},
		{name: "statsUserUplink", title: "statsUserUplink：true / false"},
		{name: "statsUserDownlink", title: "statsUserDownlink：true / false"},
		{name: "statsUserOnline", title: "statsUserOnline：true / false"},
		{name: "bufferSize", title: "缓冲区大小（KB；-1 表示不缓冲）"},
	}
}

type policyLevelsScreen struct {
	app    *App
	cursor int
}

func newPolicyLevelsScreen(a *App) *policyLevelsScreen { return &policyLevelsScreen{app: a} }
func (s *policyLevelsScreen) Kind() screenKind         { return screenSegment }
func (s *policyLevelsScreen) Footer() string {
	return "Enter 编辑  n 新增级别  d 删除  Esc 返回"
}

func (s *policyLevelsScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	levels := s.app.session.PolicyLevels()
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(levels)-1 {
			s.cursor++
		}
	case keyEnter:
		if s.cursor < len(levels) {
			s.app.push(newPolicyLevelForm(s.app, levels[s.cursor].Key))
		}
	case "n":
		key := strconv.Itoa(len(levels))
		s.app.push(newPolicyLevelForm(s.app, key))
	case "d":
		if s.cursor < len(levels) {
			level := levels[s.cursor]
			s.app.pushConfirm(confirmDeleteItem, "", "policy.levels["+level.Key+"]")
			confirm := s.app.stack[len(s.app.stack)-1].(*confirmScreen)
			confirm.action = func() error {
				s.app.session.DeletePolicyLevel(level.Key)
				if s.cursor > 0 {
					s.cursor--
				}
				return nil
			}
		}
	}
	return s, nil
}

func (s *policyLevelsScreen) View(width int) string {
	levels := s.app.session.PolicyLevels()
	out := "policy.levels\n\n"
	start, end := listWindow(s.cursor, len(levels), s.app.listLimit())
	for i := start; i < end; i++ {
		level := levels[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		out += marker + level.Key + "  " + level.JSON + "\n"
	}
	if len(levels) == 0 {
		out += "（无级别；按 n 新增）\n"
	}
	return out
}

type policyLevelForm struct {
	app    *App
	key    string
	values map[string]*string
	form   *huh.Form
	fields []huh.Field
}

func newPolicyLevelForm(a *App, key string) *policyLevelForm {
	s := &policyLevelForm{app: a, key: key, values: map[string]*string{}}
	defs := policyLevelFieldDefs()
	names := make([]string, 0, len(defs))
	for _, def := range defs {
		names = append(names, def.name)
	}
	existing := a.session.PolicyLevelValues(key, names)
	fields := make([]huh.Field, 0, len(defs))
	for _, def := range defs {
		v := existing[def.name]
		fields = append(fields, huh.NewInput().Key(def.name).Title(def.title).Value(&v))
		s.values[def.name] = &v
	}
	s.fields = fields
	s.form = huh.NewForm(huh.NewGroup(fields...).Title("policy.levels[" + key + "]")).
		WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *policyLevelForm) Kind() screenKind { return screenForm }
func (s *policyLevelForm) Footer() string   { return "Esc 返回（自动应用）" }

func (s *policyLevelForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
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

func (s *policyLevelForm) commit() error {
	values := map[string]string{}
	for name, ptr := range s.values {
		values[name] = *ptr
	}
	return s.app.session.UpdatePolicyLevel(s.key, values)
}

func (s *policyLevelForm) View(width int) string { return s.form.View() }
