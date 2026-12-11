package tui

import (
	"fmt"
	"reflect"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
)

// fieldNavKind 决定基础字段的交互入口；Raw 与非强类型列表只读展示。
type fieldNavKind int

const (
	fieldNavScalar fieldNavKind = iota
	fieldNavObject
	fieldNavList
	fieldNavRaw
)

type fieldNavEntry struct {
	spec  domain.FieldSpec
	value reflect.Value
	kind  fieldNavKind
}

// fieldNavScreen 按声明表逐层展开配置结构。value 始终指向工作副本中的可写值。
type fieldNavScreen struct {
	app     *App
	title   string
	path    string
	spec    *domain.TypeSpec
	value   reflect.Value
	entries []fieldNavEntry
	cursor  int
	reveal  bool
	onDirty func()
}

func newFieldNavScreen(a *App, title, path string, value reflect.Value, spec *domain.TypeSpec, onDirty func()) *fieldNavScreen {
	s := &fieldNavScreen{app: a, title: title, path: path, spec: spec, onDirty: onDirty}
	s.value = navAddressable(value)
	s.rebuild()
	return s
}

func newRootFieldNavScreen(a *App) *fieldNavScreen {
	if a == nil || a.session == nil {
		return nil
	}
	value := reflect.ValueOf(a.session.Working).Elem()
	return newFieldNavScreen(a, "配置字段", "$", value, domain.ConfigSpec, func() {
		a.session.MarkDirty()
	})
}

func navAddressable(value reflect.Value) reflect.Value {
	if !value.IsValid() {
		return value
	}
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Value{}
		}
		value = value.Elem()
	}
	if value.Kind() == reflect.Struct && value.CanAddr() {
		return value
	}
	return value
}

// navUnwrap 解包 Optional / 指针；返回无效值表示显式 null 或未设置。
func navUnwrap(value reflect.Value) reflect.Value {
	if !value.IsValid() {
		return value
	}
	if isOptionalValue(value) {
		if !value.Addr().MethodByName("IsSet").Call(nil)[0].Bool() ||
			value.Addr().MethodByName("IsNull").Call(nil)[0].Bool() {
			return reflect.Value{}
		}
		value = value.FieldByName("value")
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Value{}
		}
		value = value.Elem()
	}
	return value
}

func (s *fieldNavScreen) rebuild() {
	s.entries = nil
	if !s.value.IsValid() || s.spec == nil {
		return
	}
	for _, field := range s.spec.Fields() {
		if !field.Verified && field.Kind != domain.FieldKindDispatch {
			continue
		}
		value := s.value.FieldByName(field.GoName)
		if !value.IsValid() {
			continue
		}
		kind := fieldNavScalar
		switch field.Shape {
		case domain.ShapeRaw:
			kind = fieldNavRaw
		case domain.ShapeObject, domain.ShapeSettings, domain.ShapeAuto:
			if _, ok := navObjectSpec(value); ok {
				kind = fieldNavObject
			} else if field.Shape != domain.ShapeScalar {
				kind = fieldNavRaw
			}
		case domain.ShapeArray:
			if _, ok := listSpecFor(value); ok {
				kind = fieldNavList
			} else {
				kind = fieldNavRaw
			}
		}
		s.entries = append(s.entries, fieldNavEntry{spec: field, value: value, kind: kind})
	}
	if s.cursor >= len(s.entries) {
		s.cursor = max(0, len(s.entries)-1)
	}
}

// navObjectSpec 从不依赖当前值是否已设置，取字段声明类型的对象规范。
func navObjectSpec(value reflect.Value) (*domain.TypeSpec, bool) {
	if !value.IsValid() {
		return nil, false
	}
	t := value.Type()
	if isOptionalValue(value) {
		t = value.FieldByName("value").Type()
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, false
	}
	return domain.SpecOf(t)
}

func listSpecFor(value reflect.Value) (*domain.TypeSpec, bool) {
	if value.Kind() == reflect.Slice && !value.IsNil() {
		elem := value.Type().Elem()
		if elem.Kind() == reflect.Pointer && elem.Elem().Kind() == reflect.Struct {
			return domain.SpecOf(elem.Elem())
		}
	}
	if value.Kind() == reflect.Slice {
		elem := value.Type().Elem()
		if elem.Kind() == reflect.Pointer && elem.Elem().Kind() == reflect.Struct {
			return domain.SpecOf(elem.Elem())
		}
	}
	return nil, false
}

func (s *fieldNavScreen) Kind() screenKind { return screenFieldNav }
func (s *fieldNavScreen) Footer() string {
	return footerText(keyUp, keyDown, keyEnter, keyProtocols, keyFieldNav, keyGenerate, keyRevealList, keyBack)
}

func (s *fieldNavScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	s.rebuild()
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || len(s.entries) == 0 {
		return s, nil
	}
	switch key.String() {
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(s.entries)-1 {
			s.cursor++
		}
	case keyRevealList:
		s.reveal = !s.reveal
	case keyFieldNav:
		s.app.push(newFieldInfoScreen(s.app, s.currentPath(), s.entries[s.cursor].spec))
	case keyProtocols:
		s.openPicker()
	case keyGenerate:
		s.generate()
	case keyEnter:
		s.openCurrent()
	case "n":
		s.createCurrentObject()
	case keyBack:
		s.app.pop()
	}
	return s, nil
}

func (s *fieldNavScreen) currentPath() string {
	if s.cursor < 0 || s.cursor >= len(s.entries) {
		return s.path
	}
	return s.path + "." + s.entries[s.cursor].spec.Name
}

func (s *fieldNavScreen) openCurrent() {
	entry := s.entries[s.cursor]
	switch entry.kind {
	case fieldNavScalar:
		s.app.push(newFieldScalarForm(s.app, s, entry))
	case fieldNavObject:
		spec, ok := navObjectSpec(entry.value)
		if !ok {
			s.app.message = "该对象没有可展开的字段声明"
			return
		}
		value := navUnwrap(entry.value)
		if !value.IsValid() {
			s.app.message = "该对象未设置；按 n 新建后再展开"
			return
		}
		s.app.push(newFieldNavScreen(s.app, entry.spec.Name, s.currentPath(), value, spec, s.dirty))
	case fieldNavList:
		spec, ok := listSpecFor(entry.value)
		if !ok {
			s.app.message = "该列表没有可编辑的强类型元素"
			return
		}
		s.app.push(newFieldListScreen(s.app, entry.spec, entry.value, spec, s.currentPath(), s.dirty))
	case fieldNavRaw:
		s.app.message = "该字段原样保留；请在对应表单按 F4 编辑完整 JSON"
	}
}

func (s *fieldNavScreen) dirty() {
	if s.app.session != nil {
		s.app.session.MarkDirty()
	}
	if s.onDirty != nil {
		s.onDirty()
	}
}

func (s *fieldNavScreen) openPicker() {
	entry := s.entries[s.cursor]
	if entry.kind != fieldNavScalar {
		s.app.message = "当前字段不是可枚举标量"
		return
	}
	current := scalarDisplay(entry.value)
	choices := enumFieldChoices(entry.spec, current)
	if len(choices) == 0 {
		s.app.message = "当前字段没有已声明的可选值"
		return
	}
	picker := newValuePicker(s.app, fieldTitle(entry.spec), choices, current, func(value string) {
		if err := setScalarFromString(entry.value, value); err != nil {
			s.app.message = err.Error()
			return
		}
		s.dirty()
	})
	s.app.push(picker)
}

func (s *fieldNavScreen) generate() {
	entry := s.entries[s.cursor]
	if entry.kind != fieldNavScalar || s.app.settings == nil {
		s.app.message = "当前字段不支持生成；按 , 设置 Xray 二进制后重试"
		return
	}
	kind := generatorKind(entry.spec)
	if kind == "" {
		s.app.message = "当前字段没有已核实的生成方式；可手工填写"
		return
	}
	value, err := s.app.settings.Generate(kind)
	if err != nil {
		s.app.message = err.Error()
		return
	}
	if err := setScalarFromString(entry.value, value); err != nil {
		s.app.message = err.Error()
		return
	}
	s.dirty()
	s.app.message = "已用 xray 生成并写入 " + entry.spec.Name
}

func generatorKind(spec domain.FieldSpec) app.GenerateKind {
	if spec.Pattern == "xray-uuid" {
		return app.GenerateUUID
	}
	if !spec.Verified || spec.Shape != domain.ShapeScalar {
		return ""
	}
	switch strings.ToLower(spec.Name) {
	case "privatekey":
		return app.GenerateX25519Private
	case "publickey":
		return app.GenerateX25519Public
	case "decryption":
		return app.GenerateVLESSDecryption
	case "encryption":
		return app.GenerateVLESSEncryption
	}
	return ""
}

// createCurrentObject 仅在用户显式按 n 时才创建未设置的对象，避免浏览改变三态。
func (s *fieldNavScreen) createCurrentObject() {
	entry := s.entries[s.cursor]
	if entry.kind != fieldNavObject || navUnwrap(entry.value).IsValid() {
		return
	}
	target := entry.value
	if isOptionalValue(target) {
		target = target.FieldByName("value")
	}
	if target.Kind() != reflect.Pointer || !target.CanSet() {
		s.app.message = "该对象不能新建；请用对应表单填写"
		return
	}
	created := reflect.New(target.Type().Elem())
	target.Set(created)
	s.dirty()
	s.rebuild()
	s.app.message = "已新建对象；按 Enter 继续填写字段"
}

func (s *fieldNavScreen) View(width int) string {
	s.rebuild()
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s\n\n", titleStyle.Render(s.title), hintStyle.Render(s.path))
	start, end := listWindow(s.cursor, len(s.entries), s.app.listLimit())
	for i := start; i < end; i++ {
		entry := s.entries[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		line := marker + sectionColumn(entry.spec.Name, 20) + s.entrySummary(entry)
		b.WriteString(line + "\n")
	}
	if s.app.message != "" {
		b.WriteString("\n" + s.app.message + "\n")
	}
	return b.String()
}

func (s *fieldNavScreen) entrySummary(entry fieldNavEntry) string {
	switch entry.kind {
	case fieldNavRaw:
		return hintStyle.Render("原样 JSON · 用 F4 编辑")
	case fieldNavList:
		return fmt.Sprintf("列表 · %d 项  Enter 编辑", entry.value.Len())
	case fieldNavObject:
		if !navUnwrap(entry.value).IsValid() {
			return hintStyle.Render("未设置  n 新建")
		}
		return "对象  Enter 展开"
	case fieldNavScalar:
		text := scalarDisplay(entry.value)
		if entry.spec.Secret && !s.reveal && text != "" {
			text = strings.Repeat("*", len(text))
		}
		if text == "" {
			text = hintStyle.Render("未设置")
		}
		if len(enumValues(entry.spec)) > 0 {
			text += "  " + hintStyle.Render("F1 选值")
		}
		if generatorKind(entry.spec) != "" {
			text += "  " + hintStyle.Render("Ctrl+N 生成")
		}
		return text
	}
	return ""
}

// fieldScalarForm 编辑单个基础字段；规则详情由 F3 的只读屏承载。
type fieldScalarForm struct {
	app     *App
	nav     *fieldNavScreen
	entry   fieldNavEntry
	form    *huh.Form
	fields  []huh.Field
	values  map[string]*string
	initial string
	path    string
}

func newFieldScalarForm(a *App, nav *fieldNavScreen, entry fieldNavEntry) *fieldScalarForm {
	f := &fieldScalarForm{app: a, nav: nav, entry: entry, values: map[string]*string{}, path: nav.currentPath()}
	value := scalarDisplay(entry.value)
	f.initial = value
	input := huh.NewInput().Key(entry.spec.Name).Title(fieldTitle(entry.spec)).
		Description(fieldShortRule(entry.spec)).Value(&value)
	if entry.spec.Secret {
		input = input.EchoMode(huh.EchoModePassword)
	}
	f.values[entry.spec.Name] = &value
	f.fields = []huh.Field{input}
	f.form = huh.NewForm(huh.NewGroup(f.fields...).Title(f.path)).WithShowHelp(false).WithShowErrors(true)
	_ = f.form.Init()
	return f
}

func fieldShortRule(spec domain.FieldSpec) string {
	parts := []string{}
	if spec.Required {
		parts = append(parts, "必填")
	} else {
		parts = append(parts, "可选")
	}
	if len(enumValues(spec)) > 0 {
		parts = append(parts, "F1 选择已声明的取值")
	}
	if spec.Pattern == "xray-uuid" {
		parts = append(parts, "需符合 Xray UUID 规则")
	}
	if generatorKind(spec) != "" {
		parts = append(parts, "Ctrl+N 用 Xray 生成")
	}
	parts = append(parts, "F3 查看出处与约束")
	return strings.Join(parts, "；")
}

func (f *fieldScalarForm) Kind() screenKind { return screenForm }
func (f *fieldScalarForm) Footer() string {
	return footerText(keyProtocols, keyGenerate, keyFieldNav, keyTab, keyBack)
}

func (f *fieldScalarForm) commit() error {
	ptr := f.values[f.entry.spec.Name]
	if *ptr == f.initial {
		return nil
	}
	if err := setScalarFromString(f.entry.value, *ptr); err != nil {
		return err
	}
	if f.nav != nil {
		f.nav.dirty()
	} else if f.app.session != nil {
		f.app.session.MarkDirty()
	}
	f.initial = *ptr
	return nil
}

func (f *fieldScalarForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if ok {
		if handled, cmd := wrapFormTab(f.form, f.fields, key); handled {
			return f, cmd
		}
		switch key.String() {
		case keyEnter:
			if enterOnLastField(f.form, f.fields, key) {
				if err := f.commit(); err != nil {
					f.app.message = err.Error()
					return f, nil
				}
				f.app.pop()
				return f, nil
			}
		case keyProtocols:
			ptr := f.values[f.entry.spec.Name]
			choices := enumFieldChoices(f.entry.spec, *ptr)
			if len(choices) == 0 {
				f.app.message = "当前字段没有已声明的可选值"
				return f, nil
			}
			result := func(value string) {
				*ptr = value
				syncFocusedInput(f.form, f.entry.spec.Name, ptr)
			}
			f.app.push(newValuePicker(f.app, fieldTitle(f.entry.spec), choices, *ptr, result))
			return f, nil
		case keyGenerate:
			f.generate()
			return f, nil
		case keyFieldNav:
			f.app.push(newFieldInfoScreen(f.app, f.path, f.entry.spec))
			return f, nil
		case keyBack:
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			f.app.pop()
			return f, nil
		}
	}
	model, cmd := f.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		f.form = updated
	}
	return f, cmd
}

func (f *fieldScalarForm) generate() {
	kind := generatorKind(f.entry.spec)
	if kind == "" || f.app.settings == nil {
		f.app.message = "当前字段不支持生成；按 , 设置 Xray 二进制后重试"
		return
	}
	value, err := f.app.settings.Generate(kind)
	if err != nil {
		f.app.message = err.Error()
		return
	}
	ptr := f.values[f.entry.spec.Name]
	*ptr = value
	syncFocusedInput(f.form, f.entry.spec.Name, ptr)
	f.app.message = "已用 xray 生成；按 Esc 返回时写回字段"
}

func (f *fieldScalarForm) View(width int) string { return f.form.View() }

// fieldInfoScreen 展示已核实约束与出处，不重复解释未核实语义。
type fieldInfoScreen struct {
	app  *App
	path string
	spec domain.FieldSpec
}

func newFieldInfoScreen(a *App, path string, spec domain.FieldSpec) *fieldInfoScreen {
	return &fieldInfoScreen{app: a, path: path, spec: spec}
}

func (s *fieldInfoScreen) Kind() screenKind { return screenFieldInfo }
func (s *fieldInfoScreen) Footer() string   { return footerText(keyBack) }
func (s *fieldInfoScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyBack {
		s.app.pop()
	}
	return s, nil
}
func (s *fieldInfoScreen) View(width int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s\n\n", titleStyle.Render("字段说明"), hintStyle.Render(s.path))
	fmt.Fprintf(&b, "字段：%s\n形状：%s\n", s.spec.Name, s.spec.Shape)
	if s.spec.Required {
		b.WriteString("必填：是\n")
	} else if s.spec.Verified {
		b.WriteString("必填：否（可选）\n")
	}
	if s.spec.Secret {
		b.WriteString("凭据：列表默认掩码\n")
	}
	if len(s.spec.Enum) > 0 {
		fmt.Fprintf(&b, "已声明取值：%s\n", strings.Join(s.spec.Enum, " / "))
	}
	if s.spec.Pattern != "" {
		fmt.Fprintf(&b, "值规则：%s\n", s.spec.Pattern)
	}
	if s.spec.Default != "" {
		fmt.Fprintf(&b, "Xray 默认值：%s\n", s.spec.Default)
	}
	if s.spec.Since != "" || s.spec.Until != "" {
		fmt.Fprintf(&b, "版本边界：%s ~ %s\n", s.spec.Since, s.spec.Until)
	}
	fmt.Fprintf(&b, "键名出处：%s\n", s.spec.Source)
	if s.spec.ConstraintSource != "" {
		fmt.Fprintf(&b, "约束出处：%s\n", s.spec.ConstraintSource)
	}
	if !s.spec.Verified {
		b.WriteString(warnStyle.Render("未核实：只往返，不生成校验规则") + "\n")
	}
	return b.String()
}

// typedEntryLabel 给列表条目一个稳定、可读的标签。
func typedEntryLabel(item reflect.Value, spec *domain.TypeSpec, reveal bool) string {
	if item.IsNil() {
		return "（空条目）"
	}
	obj := item.Elem()
	for _, name := range []string{"email", "user", "method", "id", "password"} {
		field, ok := spec.Field(name)
		if !ok || field.Shape != domain.ShapeScalar {
			continue
		}
		text := scalarDisplay(obj.FieldByName(field.GoName))
		if text == "" {
			continue
		}
		if field.Secret && !reveal {
			return strings.Repeat("*", len(text))
		}
		return text
	}
	return "（未命名条目）"
}
