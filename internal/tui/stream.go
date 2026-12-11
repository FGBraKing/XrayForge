package tui

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

// streamFieldGroup 把传输字段按用途分组，避免二十个字段平铺后难以辨认。
type streamFieldGroup struct {
	name   string
	fields []string
}

func streamFieldGroups() []streamFieldGroup {
	return []streamFieldGroup{
		{name: "基础", fields: []string{"network", "security", "address", "port", "method"}},
		{name: "安全", fields: []string{"tlsSettings", "realitySettings"}},
		{name: "传输", fields: []string{
			"rawSettings", "tcpSettings", "xhttpSettings", "splithttpSettings",
			"kcpSettings", "grpcSettings", "wsSettings", "httpupgradeSettings",
			"hysteriaSettings", "masqueSettings", "xdriveSettings",
		}},
		{name: "高级", fields: []string{"finalmask", "sockopt"}},
	}
}

func streamEditableFields() []string {
	names := make([]string, 0, 16)
	for _, group := range streamFieldGroups() {
		names = append(names, group.fields...)
	}
	return names
}

func streamFieldGroupName(name string) string {
	for _, group := range streamFieldGroups() {
		for _, field := range group.fields {
			if field == name {
				return group.name
			}
		}
	}
	return ""
}

// streamFieldCompatibility 与 domain 保持同一来源，避免 TUI 与校验层分叉。
func streamFieldCompatibility(name, network, security string) (bool, string) {
	return domain.StreamSettingActive(name, network, security)
}

type streamScreen struct {
	app     *App
	kind    domain.ProtocolKind
	index   int
	cursor  int
	showAll bool
}

func newStreamScreen(a *App, kind domain.ProtocolKind, index int) *streamScreen {
	return &streamScreen{app: a, kind: kind, index: index}
}

func (s *streamScreen) Kind() screenKind { return screenStream }
func (s *streamScreen) Footer() string {
	base := footerText(keyUp, keyDown, keyTab, keyEnter, keyProtocols, keyShowAll, keyBack)
	if hidden := len(s.incompatibleFields()); hidden > 0 {
		state := fmt.Sprintf("已隐藏 %d 个不兼容字段", hidden)
		if s.showAll {
			state = fmt.Sprintf("已显示全部字段（%d 个不兼容）", hidden)
		}
		base += "  " + hintStyle.Render(state)
	}
	return base
}

// effectiveNetwork 返回实际生效的传输：method 非空时覆盖 network。
func (s *streamScreen) effectiveNetwork() string {
	return domain.StreamEffectiveNetwork(s.scalarValue("method"), s.scalarValue("network"))
}

func (s *streamScreen) effectiveSecurity() string {
	return strings.ToLower(strings.TrimSpace(s.scalarValue("security")))
}

// compatibleFields 返回默认视图应展示的字段：按当前 network / security 过滤。
func (s *streamScreen) compatibleFields() []string {
	all := streamEditableFields()
	network, security := s.effectiveNetwork(), s.effectiveSecurity()
	fields := make([]string, 0, len(all))
	for _, name := range all {
		if ok, _ := streamFieldCompatibility(name, network, security); ok {
			fields = append(fields, name)
		}
	}
	return fields
}

// incompatibleFields 返回当前选择下不会生效的字段，用于计数与原因提示。
func (s *streamScreen) incompatibleFields() []string {
	all := streamEditableFields()
	network, security := s.effectiveNetwork(), s.effectiveSecurity()
	fields := make([]string, 0, len(all))
	for _, name := range all {
		if ok, _ := streamFieldCompatibility(name, network, security); !ok {
			fields = append(fields, name)
		}
	}
	return fields
}

// visibleFields 按是否显示全部返回列表；默认只显示兼容字段。
func (s *streamScreen) visibleFields() []string {
	if s.showAll {
		return streamEditableFields()
	}
	return s.compatibleFields()
}

func (s *streamScreen) clampCursor() {
	fields := s.visibleFields()
	if len(fields) == 0 {
		s.cursor = 0
		return
	}
	if s.cursor >= len(fields) {
		s.cursor = len(fields) - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
}

func (s *streamScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	s.clampCursor()
	fields := s.visibleFields()
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyShowAll:
		s.showAll = !s.showAll
		s.clampCursor()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(fields)-1 {
			s.cursor++
		}
	case keyTab:
		if len(fields) > 0 {
			s.cursor = (s.cursor + 1) % len(fields)
		}
	case keyShiftTab:
		if len(fields) > 0 {
			s.cursor = (s.cursor - 1 + len(fields)) % len(fields)
		}
	case keyProtocols:
		name := fields[s.cursor]
		spec, _ := domain.StreamSettingsSpec.Field(name)
		current := s.scalarValue(name)
		choices := enumFieldChoices(spec, current)
		if len(choices) == 0 {
			s.app.message = "当前字段没有可选值"
			return s, nil
		}
		s.app.push(newValuePicker(s.app, fieldTitle(spec), choices, current, func(value string) {
			s.applyScalar(name, value)
		}))
	case keyEnter:
		name := fields[s.cursor]
		spec, _ := domain.StreamSettingsSpec.Field(name)
		switch name {
		case "address", "port":
			s.app.push(newStreamValueForm(s.app, s.kind, s.index, name, s))
			return s, nil
		}
		if spec.Shape != domain.ShapeRaw {
			s.app.push(newStreamScalarForm(s.app, s.kind, s.index, name))
			return s, nil
		}
		s.app.push(newRawObjectScreen(s.app, "streamSettings."+name,
			func() any { return s.app.session.ExistingStreamSettings(s.kind, s.index) },
			func() any { return s.app.session.StreamSettings(s.kind, s.index) },
			spec.GoName))
	}
	return s, nil
}

func (s *streamScreen) View(width int) string {
	network, security := s.effectiveNetwork(), s.effectiveSecurity()
	var b strings.Builder
	head := fmt.Sprintf("network=%s security=%s", displayOrUnset(network), displayOrUnset(security))
	if method := strings.TrimSpace(s.scalarValue("method")); method != "" {
		head = fmt.Sprintf("method=%s（覆盖 network） network=%s security=%s",
			method, displayOrUnset(s.scalarValue("network")), displayOrUnset(security))
	}
	fmt.Fprintf(&b, "%s · %ss[%d]  %s\n",
		titleStyle.Render("streamSettings"), kindName(s.kind), s.index, hintStyle.Render(head))
	if security == "reality" && !domain.StreamRealityNetwork(network) {
		fmt.Fprintf(&b, "%s\n", warnStyle.Render(fmt.Sprintf(
			"⚠ security=reality 不支持 network=%s（仅 raw/tcp/xhttp/splithttp/grpc）",
			displayOrUnset(network))))
	}
	b.WriteString("\n")
	s.clampCursor()
	fields := s.visibleFields()
	start, end := listWindow(s.cursor, len(fields), s.app.listLimit())
	for i := start; i < end; i++ {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		name := fields[i]
		line := marker + sectionColumn(name, 20) + sectionColumn(streamFieldGroupName(name), 6) + s.fieldSummary(name)
		b.WriteString(line + "\n")
	}
	if s.app.session.ExistingStreamSettings(s.kind, s.index) == nil {
		b.WriteString("\n" + hintStyle.Render("streamSettings 未设置；编辑任一字段后创建") + "\n")
	}
	b.WriteString("\n" + s.keyOverview())
	return b.String()
}

// keyOverview 列出当前兼容传输下各子对象已核实的键名与数量。
// 目的是让用户在进入子对象前就知道「这个配置支持哪些键」，
// 而不是逐个 Enter 进去才发现。键名来自声明表，未登记的键仍原样保留。
func (s *streamScreen) keyOverview() string {
	fields := s.visibleFields()
	var b strings.Builder
	for _, name := range fields {
		spec, ok := domain.StreamSettingsSpec.Field(name)
		if !ok || spec.Shape != domain.ShapeRaw {
			continue
		}
		object, ok := domain.RawObjectSpecForGoName(spec.GoName)
		if !ok {
			continue
		}
		keys := make([]string, 0, len(object.Fields))
		for _, field := range object.Fields {
			keys = append(keys, field.Name)
		}
		if len(keys) == 0 {
			continue
		}
		fmt.Fprintf(&b, "%s %s：%s\n",
			hintStyle.Render(object.Title),
			hintStyle.Render(fmt.Sprintf("（%d 键）", len(keys))),
			hintStyle.Render(strings.Join(keys, " ")))
	}
	return b.String()
}

func displayOrUnset(text string) string {
	if text == "" {
		return "未设置"
	}
	return text
}

func (s *streamScreen) fieldSummary(name string) string {
	spec, ok := domain.StreamSettingsSpec.Field(name)
	if !ok {
		return ""
	}
	var text string
	if name != "address" && name != "port" && spec.Shape == domain.ShapeRaw {
		raw := s.app.session.StreamRaw(s.kind, s.index, name)
		if raw == "" || compactJSON(raw) == "{}" {
			text = hintStyle.Render("未设置 · Enter 编辑字段")
		} else {
			text = compactJSON(raw)
		}
	} else {
		text = s.scalarValue(name)
		if text == "" {
			text = hintStyle.Render("未设置")
		}
		if len(enumValues(spec)) > 0 {
			text += "  " + hintStyle.Render("F1 选值")
		}
	}
	// 显示全部时把不生效原因放在值前面，避免长值把原因挤出屏幕。
	if s.showAll {
		if compatible, reason := streamFieldCompatibility(name, s.effectiveNetwork(), s.effectiveSecurity()); !compatible {
			text = warnStyle.Render("["+reason+"]") + " " + text
		}
	}
	return text
}

func (s *streamScreen) scalarValue(name string) string {
	stream := s.app.session.ExistingStreamSettings(s.kind, s.index)
	if stream == nil {
		return ""
	}
	spec, ok := domain.StreamSettingsSpec.Field(name)
	if !ok {
		return ""
	}
	value := reflect.ValueOf(stream).Elem().FieldByName(spec.GoName)
	if name == "address" {
		rawAny, ok := optionalRawValue(value)
		if !ok {
			return ""
		}
		raw, ok := domain.AsRawValue(rawAny)
		if !ok {
			return ""
		}
		if text, ok := domain.RawText(raw); ok {
			return text
		}
		return domain.RawJSON(raw)
	}
	if name == "port" {
		if value.Uint() == 0 {
			return ""
		}
		return strconv.FormatUint(value.Uint(), 10)
	}
	text, _ := optionalStringFromValue(value)
	return text
}

// optionalRawValue 读取 Optional[jsonx.Value] 的已设置值。
func optionalRawValue(v reflect.Value) (any, bool) {
	if v.Kind() != reflect.Struct || !v.CanAddr() {
		return nil, false
	}
	isSet := v.Addr().MethodByName("IsSet")
	isNull := v.Addr().MethodByName("IsNull")
	value := v.Addr().MethodByName("Value")
	if !isSet.IsValid() || !isNull.IsValid() || !value.IsValid() ||
		!isSet.Call(nil)[0].Bool() || isNull.Call(nil)[0].Bool() {
		return nil, false
	}
	raw := value.Call(nil)[0]
	if raw.IsNil() {
		return nil, false
	}
	return raw.Interface(), true
}

func (s *streamScreen) applyScalar(name, text string) {
	spec, ok := domain.StreamSettingsSpec.Field(name)
	if !ok {
		return
	}
	stream := s.app.session.StreamSettings(s.kind, s.index)
	field := reflect.ValueOf(stream).Elem().FieldByName(spec.GoName)
	setOptionalStringReflect(field, text)
	s.app.session.MarkDirty()
}

// compactJSON 把 Raw JSON 压成单行摘要，避免多行内容破坏列表结构。
func compactJSON(raw string) string {
	compact := strings.Join(strings.Fields(raw), " ")
	runes := []rune(compact)
	if len(runes) > 40 {
		return string(runes[:39]) + "…"
	}
	return compact
}

// streamScalarForm 只编辑一个 Optional[string] 标量。
type streamScalarForm struct {
	app    *App
	kind   domain.ProtocolKind
	index  int
	field  domain.FieldSpec
	value  string
	form   *huh.Form
	fields []huh.Field
}

func newStreamScalarForm(a *App, kind domain.ProtocolKind, index int, name string) *streamScalarForm {
	field, _ := domain.StreamSettingsSpec.Field(name)
	stream := a.session.ExistingStreamSettings(kind, index)
	value := ""
	if stream != nil {
		raw := reflect.ValueOf(stream).Elem().FieldByName(field.GoName)
		if raw.IsValid() {
			if text, ok := optionalStringFromValue(raw); ok {
				value = text
			}
		}
	}
	s := &streamScalarForm{app: a, kind: kind, index: index, field: field, value: value}
	s.rebuildForm(name)
	return s
}

func (s *streamScalarForm) rebuildForm(name string) {
	input := huh.NewInput().Key(name).Title(fieldTitle(s.field)).Description(fieldDescription(s.field)).Value(&s.value)
	s.fields = []huh.Field{input}
	s.form = huh.NewForm(huh.NewGroup(input).Title("streamSettings." + name)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
}

func optionalStringFromValue(v reflect.Value) (string, bool) {
	if v.Kind() != reflect.Struct || !v.CanAddr() {
		return "", false
	}
	isSet := v.Addr().MethodByName("IsSet")
	isNull := v.Addr().MethodByName("IsNull")
	value := v.Addr().MethodByName("Value")
	if !isSet.IsValid() || !isNull.IsValid() || !value.IsValid() {
		return "", false
	}
	if !isSet.Call(nil)[0].Bool() || isNull.Call(nil)[0].Bool() {
		return "", false
	}
	raw := value.Call(nil)[0]
	if raw.Kind() == reflect.String {
		return raw.String(), true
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
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == keyEnter && enterOnLastField(s.form, s.fields, key) {
			if !s.commit() {
				return s, nil
			}
			s.app.pop()
			return s, nil
		}
		if key.String() == keyProtocols {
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
		if key.String() == keyBack {
			if !s.commit() {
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

// commit 只在用户实际创建或修改 streamSettings 时写回，避免空表单直接返回置脏。
// 返回 false 表示值非法且未写回，调用方应留在表单上并显示原因。
func (s *streamScalarForm) commit() bool {
	if stream := s.app.session.ExistingStreamSettings(s.kind, s.index); stream == nil && s.value == "" {
		return true
	}
	// 写入前按声明表校验；非法值不写回，错误显示在表单底部。
	if err := domain.ValidateValue("streamSettings."+s.field.Name, s.field.Rule(), s.value); err != nil {
		s.app.message = err.Error()
		return false
	}
	stream := s.app.session.StreamSettings(s.kind, s.index)
	field := reflect.ValueOf(stream).Elem().FieldByName(s.field.GoName)
	setOptionalStringReflect(field, s.value)
	s.app.session.MarkDirty()
	return true
}

func (s *streamScalarForm) View(width int) string { return s.form.View() }

func setOptionalStringReflect(v reflect.Value, text string) {
	if !v.CanAddr() {
		return
	}
	if text == "" {
		if unset := v.Addr().MethodByName("Unset"); unset.IsValid() {
			unset.Call(nil)
		}
		return
	}
	set := v.Addr().MethodByName("Set")
	field := v.FieldByName("value")
	if !set.IsValid() || !field.IsValid() {
		return
	}
	inner := reflect.New(field.Type()).Elem()
	inner.SetString(text)
	set.Call([]reflect.Value{inner})
}
