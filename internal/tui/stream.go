package tui

import (
	"fmt"
	"reflect"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

func streamEditableFields() []string {
	return []string{
		"network", "security", "tlsSettings", "realitySettings", "rawSettings", "tcpSettings",
		"xhttpSettings", "splithttpSettings", "kcpSettings", "grpcSettings", "wsSettings",
		"httpupgradeSettings", "hysteriaSettings", "masqueSettings", "xdriveSettings", "sockopt",
	}
}

type streamScreen struct {
	app    *App
	kind   domain.ProtocolKind
	index  int
	cursor int
}

func newStreamScreen(a *App, kind domain.ProtocolKind, index int) *streamScreen {
	return &streamScreen{app: a, kind: kind, index: index}
}

func (s *streamScreen) Kind() screenKind { return screenStream }
func (s *streamScreen) Footer() string   { return "Enter 编辑  Esc 返回" }
func (s *streamScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(streamEditableFields())-1 {
			s.cursor++
		}
	case keyEnter:
		name := streamEditableFields()[s.cursor]
		spec, _ := domain.StreamSettingsSpec.Field(name)
		if spec.Shape != domain.ShapeRaw {
			s.app.push(newStreamScalarForm(s.app, s.kind, s.index, name))
			return s, nil
		}
		initial := s.app.session.StreamRaw(s.kind, s.index, name)
		if initial == "" {
			initial = "{}"
		}
		s.app.push(newJSONEditScreen(s.app, "streamSettings."+name, initial,
			func(raw string) error {
				return s.app.session.SetStreamRaw(s.kind, s.index, name, raw)
			}))
	}
	return s, nil
}
func (s *streamScreen) View(width int) string {
	network, security := "", ""
	if stream := s.app.session.ExistingStreamSettings(s.kind, s.index); stream != nil {
		network, _ = stream.Network.Value()
		security, _ = stream.Security.Value()
	}
	return fmt.Sprintf("streamSettings · network=%s security=%s\n\n↑/↓ 选择字段，Enter 编辑\n", network, security)
}

// streamScalarForm 只编辑一个 Optional[string] 标量。
type streamScalarForm struct {
	app   *App
	kind  domain.ProtocolKind
	index int
	field domain.FieldSpec
	value string
	form  *huh.Form
}

func newStreamScalarForm(a *App, kind domain.ProtocolKind, index int, name string) *streamScalarForm {
	field, _ := domain.StreamSettingsSpec.Field(name)
	stream := a.session.ExistingStreamSettings(kind, index)
	value := ""
	if stream == nil {
		s := &streamScalarForm{app: a, kind: kind, index: index, field: field, value: value}
		s.rebuildForm(name)
		return s
	}
	raw := reflect.ValueOf(stream).Elem().FieldByName(field.GoName)
	if raw.IsValid() {
		optional := raw
		if text, ok := optionalStringFromValue(optional); ok {
			value = text
		}
	}
	s := &streamScalarForm{app: a, kind: kind, index: index, field: field, value: value}
	s.rebuildForm(name)
	return s
}

func (s *streamScalarForm) rebuildForm(name string) {
	input := huh.NewInput().Key(name).Title(fieldTitle(s.field)).Description(fieldDescription(s.field)).Value(&s.value)
	s.form = huh.NewForm(huh.NewGroup(input).Title("streamSettings." + name)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
}

func optionalStringFromValue(v reflect.Value) (string, bool) {
	if v.Kind() != reflect.Struct || !v.Addr().MethodByName("IsSet").Call(nil)[0].Bool() ||
		v.Addr().MethodByName("IsNull").Call(nil)[0].Bool() {
		return "", false
	}
	value := v.Addr().MethodByName("Value").Call(nil)[0]
	if value.Kind() == reflect.String {
		return value.String(), true
	}
	return "", false
}

func (s *streamScalarForm) Kind() screenKind { return screenForm }
func (s *streamScalarForm) Footer() string {
	if len(enumValues(s.field)) > 0 {
		return footerText(keyProtocols, keyBack)
	}
	return footerForm
}
func (s *streamScalarForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyProtocols {
		choices := enumFieldChoices(s.field, s.value)
		if len(choices) == 0 {
			s.app.message = "当前字段没有可选值"
			return s, nil
		}
		s.app.push(newValuePicker(s.app, fieldTitle(s.field), choices, s.value, func(value string) {
			s.value = value
			syncFocusedInput(s.form, s.field.Name, &s.value)
		}))
		return s, nil
	}
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		if stream := s.app.session.ExistingStreamSettings(s.kind, s.index); stream == nil && s.value == "" {
			s.app.pop()
			return s, nil
		}
		stream := s.app.session.StreamSettings(s.kind, s.index)
		field := reflect.ValueOf(stream).Elem().FieldByName(s.field.GoName)
		setOptionalStringReflect(field, s.value)
		s.app.session.MarkDirty()
		s.app.pop()
		return s, nil
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	return s, cmd
}
func (s *streamScalarForm) View(width int) string { return s.form.View() }

func setOptionalStringReflect(v reflect.Value, text string) {
	if text == "" {
		v.Addr().MethodByName("Unset").Call(nil)
		return
	}
	inner := reflect.New(v.FieldByName("value").Type()).Elem()
	inner.SetString(text)
	v.Addr().MethodByName("Set").Call([]reflect.Value{inner})
}
