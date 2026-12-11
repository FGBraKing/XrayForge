package tui

import (
	"fmt"
	"reflect"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

// entryListField 是协议 settings 中已展开为强类型元素的列表字段。
type entryListField struct {
	spec  domain.FieldSpec
	value reflect.Value
}

func listFieldFor(spec domain.FieldSpec, value reflect.Value) (entryListField, bool) {
	if !value.IsValid() || value.Kind() != reflect.Slice {
		return entryListField{}, false
	}
	elem := value.Type().Elem()
	if elem.Kind() != reflect.Pointer || elem.Elem().Kind() != reflect.Struct {
		return entryListField{}, false
	}
	if _, ok := domain.SpecOf(elem.Elem()); !ok {
		return entryListField{}, false
	}
	return entryListField{spec: spec, value: value}, true
}

// entryListScreen 按声明表编辑 users / clients / accounts 等条目列表。
type entryListScreen struct {
	app        *App
	form       *protocolForm
	lists      []entryListField
	fieldIndex int
	cursor     int
	confirm    bool
	reveal     bool
}

func newEntryListScreen(a *App, form *protocolForm, lists []entryListField) *entryListScreen {
	return newEntryListScreenAt(a, form, lists, 0)
}

func newEntryListScreenAt(a *App, form *protocolForm, lists []entryListField, index int) *entryListScreen {
	if index < 0 || index >= len(lists) {
		index = 0
	}
	return &entryListScreen{app: a, form: form, lists: lists, fieldIndex: index}
}

func (s *entryListScreen) Kind() screenKind { return screenSegment }
func (s *entryListScreen) Footer() string {
	return footerText(keyEnter, "n", "d", "J", "K", keyTab, keyRevealList, keyBack)
}

func (s *entryListScreen) field() entryListField { return s.lists[s.fieldIndex] }
func (s *entryListScreen) count() int            { return s.field().value.Len() }

func (s *entryListScreen) ensureItem(index int) reflect.Value {
	item := s.field().value.Index(index)
	if item.IsNil() {
		item.Set(reflect.New(item.Type().Elem()))
	}
	return item
}

func (s *entryListScreen) add() {
	elem := reflect.New(s.field().value.Type().Elem().Elem())
	form := newPendingEntryFormScreen(s.app, s, elem)
	if form == nil {
		return
	}
	s.app.push(form)
}

func (s *entryListScreen) remove(index int) {
	value := s.field().value
	value.Set(reflect.AppendSlice(value.Slice(0, index), value.Slice(index+1, value.Len())))
	if s.cursor >= s.count() {
		s.cursor = max(0, s.count()-1)
	}
	s.app.session.MarkDirty()
}

func (s *entryListScreen) move(index, delta int) {
	target := index + delta
	if target < 0 || target >= s.count() {
		return
	}
	value := s.field().value
	current := reflect.New(value.Type().Elem()).Elem()
	current.Set(value.Index(index))
	value.Index(index).Set(value.Index(target))
	value.Index(target).Set(current)
	s.cursor = target
	s.app.session.MarkDirty()
}

func (s *entryListScreen) open(index int) {
	s.app.push(newEntryFormScreen(s.app, s, index))
}

func (s *entryListScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || len(s.lists) == 0 {
		return s, nil
	}
	name := key.String()
	if s.confirm {
		switch name {
		case "y", keyEnter:
			s.remove(s.cursor)
			s.confirm = false
		case "n", keyBack:
			s.confirm = false
		}
		return s, nil
	}
	switch name {
	case keyBack:
		if s.form != nil {
			s.form.protocolFormRebuild()
		}
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < s.count()-1 {
			s.cursor++
		}
	case "J":
		s.move(s.cursor, 1)
	case "K":
		s.move(s.cursor, -1)
	case keyTab, keyShiftTab:
		delta := 1
		if name == keyShiftTab {
			delta = -1
		}
		s.fieldIndex = (s.fieldIndex + delta + len(s.lists)) % len(s.lists)
		s.cursor = 0
		s.confirm = false
	case keyEnter:
		if s.count() > 0 {
			s.open(s.cursor)
		}
	case "n":
		s.add()
	case "d":
		if s.count() > 0 {
			s.confirm = true
		}
	case keyRevealList:
		s.reveal = !s.reveal
	}
	return s, nil
}

func (s *entryListScreen) label(index int) string {
	item := s.field().value.Index(index)
	if item.IsNil() {
		return "（空条目）"
	}
	obj := item.Elem()
	spec, ok := domain.SpecOf(obj.Type())
	if !ok {
		return ""
	}
	for _, name := range []string{"email", "user", "method", "id", "password"} {
		field, ok := spec.Field(name)
		if !ok || !field.Verified || field.Shape != domain.ShapeScalar {
			continue
		}
		text := scalarDisplay(obj.FieldByName(field.GoName))
		if text == "" {
			continue
		}
		if field.Secret && !s.reveal {
			return strings.Repeat("*", len(text))
		}
		return text
	}
	return ""
}

func (s *entryListScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("settings." + s.field().spec.Name))
	if len(s.lists) > 1 {
		b.WriteString("  " + hintStyle.Render(fmt.Sprintf("Tab 切换 %d/%d", s.fieldIndex+1, len(s.lists))))
	}
	b.WriteString("\n\n")
	start, end := listWindow(s.cursor, s.count(), s.app.listLimit())
	for i := start; i < end; i++ {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%d  %s\n", marker, i+1, s.label(i))
	}
	if s.count() == 0 {
		b.WriteString("（空；按 n 新增）\n")
	}
	if s.confirm {
		b.WriteString("\n" + warnStyle.Render("确认删除该条目？ y/Enter 删除，n/Esc 取消") + "\n")
	}
	return b.String()
}

// entryFormScreen 编辑列表中的单个条目；凭据字段默认掩码显示。
type entryFormScreen struct {
	app          *App
	list         *entryListScreen
	index        int
	item         reflect.Value
	spec         *domain.TypeSpec
	fields       []domain.FieldSpec
	values       map[string]*string
	initial      map[string]string
	form         *huh.Form
	formFields   []huh.Field
	reveal       bool
	pending      bool                  // 新增条目尚未挂载到列表；确认后才 append
	secretInputs map[string]*huh.Input // 凭据字段引用，用于原地切换掩码而不重建表单
}

func newEntryFormScreen(a *App, list *entryListScreen, index int) *entryFormScreen {
	s := &entryFormScreen{
		app: a, list: list, index: index, item: list.ensureItem(index),
		reveal: list.reveal, values: map[string]*string{}, initial: map[string]string{},
	}
	if !s.initFields() {
		return nil
	}
	return s
}

// newPendingEntryFormScreen 在临时对象上编辑新增条目，避免放弃时留下空元素。
func newPendingEntryFormScreen(a *App, list *entryListScreen, item reflect.Value) *entryFormScreen {
	s := &entryFormScreen{
		app: a, list: list, index: list.count(), item: item,
		reveal: list.reveal, values: map[string]*string{}, initial: map[string]string{},
		pending: true,
	}
	if !s.initFields() {
		return nil
	}
	return s
}

func (s *entryFormScreen) initFields() bool {
	spec, ok := domain.SpecOf(s.item.Elem().Type())
	if !ok {
		return false
	}
	s.spec = spec
	for _, field := range spec.Fields() {
		if field.Verified && field.Shape == domain.ShapeScalar {
			s.fields = append(s.fields, field)
		}
	}
	s.buildForm(nil)
	return true
}

func (s *entryFormScreen) buildForm(override map[string]string) {
	fields := make([]huh.Field, 0, len(s.fields)+1)
	s.values = map[string]*string{}
	s.initial = map[string]string{}
	s.secretInputs = map[string]*huh.Input{}
	obj := s.item.Elem()
	for _, field := range s.fields {
		value := scalarDisplay(obj.FieldByName(field.GoName))
		if typed, ok := override[field.Name]; ok {
			value = typed
		}
		input := huh.NewInput().Key(field.Name).Title(fieldTitle(field)).Description(fieldDescription(field)).Value(&value)
		if field.Secret {
			s.secretInputs[field.Name] = input
			if !s.reveal {
				input.EchoMode(huh.EchoModePassword)
			}
		}
		s.values[field.Name] = &value
		s.initial[field.Name] = value
		fields = append(fields, input)
	}
	if len(fields) == 0 {
		fields = append(fields, huh.NewNote().Title("该条目无已展开字段；未知键按 e 编辑 JSON"))
	}
	s.formFields = fields
	s.form = huh.NewForm(huh.NewGroup(fields...).
		Title(fmt.Sprintf("%s[%d]", s.list.field().spec.Name, s.index))).
		WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
}

// applyReveal 原地切换凭据掩码；重建表单会丢失当前聚焦字段。
func (s *entryFormScreen) applyReveal() {
	mode := huh.EchoModePassword
	if s.reveal {
		mode = huh.EchoModeNormal
	}
	for _, input := range s.secretInputs {
		input.EchoMode(mode)
	}
	// huh 的 Group 在 Update 时才重建 viewport；空按键无副作用，只触发重绘。
	s.form.Update(tea.KeyPressMsg{})
}

func (s *entryFormScreen) Kind() screenKind { return screenForm }
func (s *entryFormScreen) Footer() string {
	keys := []string{keyTab, keyReveal, keyBack, keySave}
	hasEnum, hasGenerator := false, false
	for _, field := range s.fields {
		hasEnum = hasEnum || len(enumValues(field)) > 0
		hasGenerator = hasGenerator || generatorKind(field) != ""
	}
	if hasEnum {
		keys = append([]string{keyProtocols}, keys...)
	}
	if hasGenerator {
		keys = append([]string{keyGenerate}, keys...)
	}
	return footerText(keys...)
}

func (s *entryFormScreen) changed() bool {
	for name, ptr := range s.values {
		if *ptr != s.initial[name] {
			return true
		}
	}
	return false
}

func (s *entryFormScreen) commit() error {
	if !s.changed() {
		return nil
	}
	if s.pending {
		for _, field := range s.fields {
			if field.Required && strings.TrimSpace(*s.values[field.Name]) == "" {
				return fmt.Errorf("%s[%d].%s: 必填字段未填写", s.list.field().spec.Name, s.index, field.Name)
			}
		}
	}
	obj := s.item.Elem()
	for _, field := range s.fields {
		ptr := s.values[field.Name]
		if ptr == nil {
			continue
		}
		if err := setScalarFromString(obj.FieldByName(field.GoName), *ptr); err != nil {
			return fmt.Errorf("%s[%d].%s: %w", s.list.field().spec.Name, s.index, field.Name, err)
		}
	}
	if s.pending {
		value := s.list.field().value
		value.Set(reflect.Append(value, s.item))
		s.list.cursor = s.index
		s.pending = false
	}
	s.app.session.MarkDirty()
	return nil
}

func (s *entryFormScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if handled, cmd := wrapFormTab(s.form, s.formFields, key); handled {
			return s, cmd
		}
		switch key.String() {
		case keyEnter:
			if enterOnLastField(s.form, s.formFields, key) {
				if err := s.commit(); err != nil {
					s.app.message = err.Error()
					return s, nil
				}
				s.app.pop()
				return s, nil
			}
		case keyProtocols:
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
		case keyGenerate:
			s.generateFocusedValue()
			return s, nil
		case keyReveal:
			s.reveal = !s.reveal
			s.applyReveal()
			return s, nil
		case keyBack:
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

// generateFocusedValue 用 Xray 生成当前聚焦字段的值。Xray 不可用时只给出提示，
// 不改动字段，用户仍可手工输入。
func (s *entryFormScreen) generateFocusedValue() {
	name := focusedFieldKey(s.form)
	ptr := s.values[name]
	field, ok := s.spec.Field(name)
	if ptr == nil || !ok {
		s.app.message = "当前字段不支持生成；可手工填写"
		return
	}
	kind := generatorKind(field)
	if kind == "" {
		s.app.message = "当前字段没有已核实的生成方式；可手工填写"
		return
	}
	if s.app.settings == nil {
		s.app.message = "尚未设置 Xray；按 , 配置路径，或手工填写 " + field.Name
		return
	}
	value, err := s.app.settings.Generate(kind)
	if err != nil {
		s.app.message = err.Error()
		return
	}
	*ptr = value
	syncFocusedInput(s.form, name, ptr)
	s.app.message = "已用 xray 生成 " + field.Name + "；按 Esc 返回时写回"
}

func (s *entryFormScreen) View(width int) string { return s.form.View() }
