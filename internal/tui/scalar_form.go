package tui

import (
	"fmt"
	"reflect"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

// scalarForm 编辑 Log/API/DNS/Policy system 等已建模结构的标量字段。
type scalarForm struct {
	app      *App
	title    string
	target   any
	spec     *domain.TypeSpec
	form     *huh.Form
	fields   []huh.Field
	values   map[string]*string
	initial  map[string]string
	onCommit func()
}

func newScalarForm(a *App, title string, target any, spec *domain.TypeSpec, excluded ...string) *scalarForm {
	s := &scalarForm{
		app: a, title: title, target: target, spec: spec,
		values: map[string]*string{}, initial: map[string]string{},
	}
	fields := []huh.Field{}
	value := reflect.ValueOf(target).Elem()
	for _, field := range spec.Fields() {
		if !field.Verified || field.Shape != domain.ShapeScalar || containsString(excluded, field.Name) {
			continue
		}
		v := scalarDisplay(value.FieldByName(field.GoName))
		s.initial[field.Name] = v
		s.values[field.Name] = &v
		input := huh.NewInput().Key(field.Name).Title(fieldTitle(field)).Description(fieldDescription(field)).Value(&v)
		if field.Secret {
			input = input.EchoMode(huh.EchoModePassword)
		}
		fields = append(fields, input)
	}
	s.fields = fields
	if len(fields) == 0 {
		return s
	}
	s.form = huh.NewForm(huh.NewGroup(fields...).Title(title)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *scalarForm) Kind() screenKind { return screenForm }
func (s *scalarForm) Footer() string {
	if specHasEnum(s.spec) {
		return footerText(keyProtocols, keyTab, keyBack, keySave)
	}
	return footerForm
}
func (s *scalarForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if s.form == nil {
		return s, nil
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if handled, cmd := wrapFormTab(s.form, s.fields, key); handled {
			return s, cmd
		}
	}
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyProtocols {
		name := focusedFieldKey(s.form)
		ptr := s.values[name]
		result := func(value string) {
			*ptr = value
			syncFocusedInput(s.form, name, ptr)
		}
		if ptr == nil || !pushEnumPicker(s.app, name, name, s.spec, *ptr, result) {
			s.app.message = "当前字段没有可选值"
		}
		return s, nil
	}
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyEnter {
		if enterOnLastField(s.form, s.fields, key) {
			if err := s.commit(); err != nil {
				s.app.message = err.Error()
				return s, nil
			}
			s.app.pop()
			return s, nil
		}
	}
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		if err := s.commit(); err != nil {
			s.app.message = err.Error()
			return s, nil
		}
		s.app.pop()
		return s, nil
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	return s, cmd
}
func (s *scalarForm) changed() bool {
	for name, ptr := range s.values {
		if *ptr != s.initial[name] {
			return true
		}
	}
	return false
}

func (s *scalarForm) commit() error {
	if !s.changed() {
		return nil
	}
	value := reflect.ValueOf(s.target).Elem()
	for _, field := range s.spec.Fields() {
		ptr := s.values[field.Name]
		if ptr == nil {
			continue
		}
		if err := setScalarFromString(value.FieldByName(field.GoName), *ptr); err != nil {
			return fmt.Errorf("%s: %w", field.Name, err)
		}
	}
	if s.onCommit != nil {
		s.onCommit()
	}
	s.app.session.MarkDirty()
	return nil
}
func (s *scalarForm) View(width int) string {
	if s.form == nil {
		return ""
	}
	return s.form.View()
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func (a *App) openSegmentForm(name string) {
	cfg := a.session.Working
	switch name {
	case "log":
		target := cfg.Log
		if target == nil {
			target = &domain.LogConfig{}
		}
		form := newScalarForm(a, "log", target, domain.LogSpec)
		form.onCommit = func() { cfg.Log = target }
		a.push(form)
	case "api":
		target := cfg.API
		if target == nil {
			target = &domain.APIConfig{}
		}
		form := newSegmentForm(a, "api", target, domain.APISpec, []string{"services"})
		form.scalar.onCommit = func() { cfg.API = target }
		form.onCommit = func() { cfg.API = target }
		a.push(form)
	case "dns":
		target := cfg.DNS
		if target == nil {
			target = &domain.DNSConfig{}
		}
		form := newSegmentForm(a, "dns", target, domain.DNSSpec,
			[]string{"script", "hosts", "clientIp"})
		form.onCommit = func() { cfg.DNS = target }
		a.push(form)
	case "routing":
		target := cfg.Routing
		if target == nil {
			target = &domain.RoutingConfig{}
		}
		form := newSegmentForm(a, "routing", target, domain.RoutingSpec,
			[]string{"balancers", "script"})
		form.onCommit = func() { cfg.Routing = target }
		a.push(form)
	case "policy":
		target := cfg.Policy
		if target == nil {
			target = &domain.PolicyConfig{}
		}
		system := target.System
		if system == nil {
			system = &domain.SystemPolicy{}
		}
		form := newSegmentForm(a, "policy", target, domain.PolicySpec,
			[]string{"levels"}, system)
		form.extra[0].onCommit = func() {
			if cfg.Policy == nil {
				cfg.Policy = target
			}
			cfg.Policy.System = system
		}
		form.onCommit = func() { cfg.Policy = target }
		a.push(form)
	}
}
