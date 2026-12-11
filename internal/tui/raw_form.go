package tui

import (
	"fmt"
	"reflect"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

type rawField struct {
	name      string
	goName    string
	multiline bool
}

// segmentForm 同时编辑已建模标量与 Raw 顶层字段；Raw 字段使用多行 JSON。
type segmentForm struct {
	app      *App
	title    string
	target   any
	spec     *domain.TypeSpec
	scalar   *scalarForm
	extra    []*scalarForm
	raw      []rawField
	values   map[string]*string
	initial  map[string]string
	onCommit func()
	form     *huh.Form
	fields   []huh.Field
}

func newSegmentForm(a *App, title string, target any, spec *domain.TypeSpec, rawNames []string, extraTargets ...any) *segmentForm {
	s := &segmentForm{
		app: a, title: title, target: target, spec: spec,
		values: map[string]*string{}, initial: map[string]string{},
	}
	scalar := newScalarForm(a, title, target, spec, rawNames...)
	s.scalar = scalar
	fields := append([]huh.Field{}, scalar.fields...)
	for _, extra := range extraTargets {
		var extraSpec *domain.TypeSpec
		switch extra.(type) {
		case *domain.SystemPolicy:
			extraSpec = domain.SystemSpec
		case *domain.Sniffing:
			extraSpec = domain.SniffingSpec
		default:
			continue
		}
		child := newScalarForm(a, title, extra, extraSpec)
		s.extra = append(s.extra, child)
		fields = append(fields, child.fields...)
	}
	for _, name := range rawNames {
		if name == "levels" {
			continue // policy.levels 有专用列表与逐级别表单。
		}
		field, ok := spec.Field(name)
		if !ok {
			continue
		}
		value := a.session.RawFieldJSON(target, field.GoName)
		multiline := true
		title := fieldTitle(field) + " · JSON（留空删除）"
		if field.Shape == domain.ShapeScalar {
			multiline = false
			if field.GoName == "Script" {
				value = reflect.ValueOf(target).Elem().FieldByName(field.GoName).String()
				multiline = true
				title = fieldTitle(field) + " · 多行脚本（语法由 Xray 原生校验）"
			}
		}
		s.raw = append(s.raw, rawField{name: field.Name, goName: field.GoName, multiline: multiline})
		s.initial[field.Name] = value
		s.values[field.Name] = &value
		if multiline {
			fields = append(fields, multilineText(field.Name, title, &value, 5))
		} else {
			fields = append(fields, huh.NewInput().Key(field.Name).Title(title).Value(&value))
		}
	}
	s.fields = fields
	if len(fields) == 0 {
		return s
	}
	s.form = huh.NewForm(huh.NewGroup(fields...).Title(title)).
		WithShowHelp(false).WithShowErrors(true).WithKeyMap(textNewlineKeyMap())
	_ = s.form.Init()
	return s
}

func (s *segmentForm) Kind() screenKind { return screenForm }
func (s *segmentForm) Footer() string {
	footer := "Tab 切换字段  Esc 返回（保留修改）"
	if specHasEnum(s.spec) {
		footer += "  F1 选择可选值"
	}
	for _, child := range s.extra {
		if specHasEnum(child.spec) {
			footer += "  F1 选择可选值"
			break
		}
	}
	return footer
}

func (s *segmentForm) specFor(name string) *domain.TypeSpec {
	if _, ok := s.spec.Field(name); ok {
		return s.spec
	}
	for _, child := range s.extra {
		if _, ok := child.spec.Field(name); ok {
			return child.spec
		}
	}
	return nil
}

func (s *segmentForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
		if ptr == nil {
			ptr = s.scalar.values[name]
		}
		if ptr == nil {
			for _, child := range s.extra {
				if child.values[name] != nil {
					ptr = child.values[name]
					break
				}
			}
		}
		result := func(value string) {
			*ptr = value
			syncFocusedInput(s.form, name, ptr)
		}
		if ptr == nil || !pushEnumPicker(s.app, name, name, s.specFor(name), *ptr, result) {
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

func (s *segmentForm) changed() bool {
	if s.scalar.changed() {
		return true
	}
	for _, child := range s.extra {
		if child.changed() {
			return true
		}
	}
	for name, ptr := range s.values {
		if *ptr != s.initial[name] {
			return true
		}
	}
	return false
}

func (s *segmentForm) commit() error {
	if !s.changed() {
		return nil
	}
	if err := s.scalar.commit(); err != nil {
		return err
	}
	for _, child := range s.extra {
		if err := child.commit(); err != nil {
			return err
		}
	}
	for _, raw := range s.raw {
		structField, _ := reflect.TypeOf(s.target).Elem().FieldByName(raw.goName)
		if raw.multiline && structField.Type.Kind() == reflect.String {
			if err := s.app.session.SetStringField(s.target, raw.goName, *s.values[raw.name]); err != nil {
				return err
			}
			continue
		}
		if err := s.app.session.SetRawField(s.target, raw.goName, *s.values[raw.name]); err != nil {
			return fmt.Errorf("%s: %w", raw.name, err)
		}
	}
	if s.onCommit != nil {
		s.onCommit()
	}
	s.app.session.MarkDirty()
	return nil
}

func (s *segmentForm) View(width int) string {
	view := ""
	if s.form != nil {
		view = s.form.View()
	}
	if s.title == "policy" {
		view += "\n按 Ctrl+L 进入 levels 级别列表"
	}
	return view
}
