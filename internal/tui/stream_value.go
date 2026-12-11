package tui

import (
	"fmt"
	"reflect"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

// streamValueForm 处理 address / port 两个非 Optional[string] 标量。
// address 是 Optional[jsonx.Value]，port 是 uint16，不能复用 streamScalarForm。
type streamValueForm struct {
	app     *App
	kind    domain.ProtocolKind
	index   int
	name    string
	value   string
	initial string
	parent  *streamScreen
	form    *huh.Form
	fields  []huh.Field
}

func newStreamValueForm(a *App, kind domain.ProtocolKind, index int, name string, parent *streamScreen) *streamValueForm {
	s := &streamValueForm{app: a, kind: kind, index: index, name: name, parent: parent}
	if parent != nil {
		s.value = parent.scalarValue(name)
	}
	s.initial = s.value
	title := "address（可选）"
	description := "传输目标地址；留空表示未设置。支持域名、IP，特殊形态可用完整 JSON 编辑。"
	if name == "port" {
		title = "port（可选）"
		description = "传输目标端口，0 或留空表示未设置。"
	}
	input := huh.NewInput().Key(name).Title(title).Description(description).Value(&s.value)
	s.fields = []huh.Field{input}
	s.form = huh.NewForm(huh.NewGroup(input).Title("streamSettings." + name)).
		WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *streamValueForm) Kind() screenKind { return screenForm }
func (s *streamValueForm) Footer() string   { return footerForm }

func (s *streamValueForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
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

func (s *streamValueForm) commit() error {
	if s.value == s.initial {
		return nil
	}
	stream := s.app.session.StreamSettings(s.kind, s.index)
	value := reflect.ValueOf(stream).Elem()
	switch s.name {
	case "address":
		field := value.FieldByName("Address")
		text := s.value
		if text == "" {
			field.Addr().MethodByName("Unset").Call(nil)
		} else {
			set := field.Addr().MethodByName("Set")
			inner := reflect.ValueOf(domain.NewRawString(text))
			set.Call([]reflect.Value{inner})
		}
	case "port":
		field := value.FieldByName("Port")
		if s.value == "" {
			field.SetUint(0)
			break
		}
		// 端口必须是 0..65535 的整数，不接受字母或端口区间。
		if err := domain.ValidateValue("streamSettings.port",
			domain.ValueRule{Kind: domain.ValuePort}, s.value); err != nil {
			return err
		}
		port, err := strconv.ParseUint(s.value, 10, 16)
		if err != nil {
			return fmt.Errorf("port 必须是 0..65535 的整数：%w", err)
		}
		field.SetUint(port)
	default:
		return fmt.Errorf("不支持的字段 %s", s.name)
	}
	s.app.session.MarkDirty()
	return nil
}

func (s *streamValueForm) View(width int) string { return s.form.View() }
