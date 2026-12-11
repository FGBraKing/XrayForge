package tui

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	apppkg "XrayForge/internal/app"
	"XrayForge/internal/domain"
)

// protocolForm 同时支持入站与出站；字段由对应声明表生成。
type protocolForm struct {
	app         *App
	kind        domain.ProtocolKind
	index       int
	form        *huh.Form
	values      map[string]*string
	initial     map[string]string
	focusKey    string
	fields      []huh.Field
	lists       []entryListField
	unknown     []string
	unknownNote *huh.Note
	listKeys    map[string]int
}

// openBlockPreview 打开当前条目的块预览屏。
// 预览展示条目的键值；结构体与数组折叠为摘要，不嵌套展开。
func (f *protocolForm) openBlockPreview() {
	entries, err := f.app.session.BlockPreview(f.kind, f.index)
	if err != nil {
		f.app.message = err.Error()
		return
	}
	title := fmt.Sprintf("%s[%d] · 块预览", kindName(f.kind), f.index)
	f.app.push(newBlockPreviewScreen(f.app, title, entries))
}

// generateFocusedValue 用 Xray 生成当前聚焦 settings 字段的值。
// decryption / encryption 的复杂形态由 xray vlessenc 生成，
// 生成值先写进输入框，由用户确认后再随表单提交。
func (f *protocolForm) generateFocusedValue() {
	name := focusedFieldKey(f.form)
	if !strings.HasPrefix(name, "settings.") {
		f.app.message = "当前字段不支持生成"
		return
	}
	fieldName := strings.TrimPrefix(name, "settings.")
	var settings any
	if f.kind == domain.ProtocolInbound {
		settings = inboundProtocolSettings(f.app.session.Working.Inbounds[f.index])
	} else {
		settings = outboundProtocolSettings(f.app.session.Working.Outbounds[f.index])
	}
	spec, _ := protocolFormSpec(f.kind, f.protocol(), settings)
	if spec == nil {
		f.app.message = "当前协议没有可生成的字段"
		return
	}
	field, ok := spec.Field(fieldName)
	if !ok {
		f.app.message = "当前字段不支持生成"
		return
	}
	kind := generatorKind(field)
	if kind == "" {
		f.app.message = "该字段没有已核实的生成方式；可手工填写"
		return
	}
	if f.app.settings == nil {
		f.app.message = "当前字段不支持生成；按 , 设置 Xray 二进制后重试"
		return
	}
	value, err := f.app.settings.Generate(kind)
	if err != nil {
		f.app.message = err.Error()
		return
	}
	ptr := f.values[name]
	if ptr == nil {
		f.app.message = "当前字段不支持生成"
		return
	}
	*ptr = value
	syncFocusedInput(f.form, name, ptr)
	f.app.message = "已用 xray 生成并写入 " + fieldName + "；按 Esc 返回时写回字段"
}

func (f *protocolForm) Kind() screenKind { return screenForm }
func (f *protocolForm) Footer() string {
	return "Tab 切换  Esc 返回（保留）  Ctrl+G 条目列表  Ctrl+T 传输  F4 settings JSON  F5 块预览  Ctrl+K 迁移  F1 可选值  " + footerText(keyUnknown) + "  Ctrl+S 应用"
}

func (f *protocolForm) item() (protocol, tag string) {
	if f.kind == domain.ProtocolInbound {
		in := f.app.session.Working.Inbounds[f.index]
		tag, _ = in.Tag.Value()
		return in.Protocol, tag
	}
	out := f.app.session.Working.Outbounds[f.index]
	tag, _ = out.Tag.Value()
	return out.Protocol, tag
}

func (f *protocolForm) rebuild() {
	if f.values == nil {
		f.values = map[string]*string{}
	}
	f.initial = map[string]string{}
	f.lists = nil
	f.listKeys = map[string]int{}
	protocol, _ := f.item()
	fields := []huh.Field{}
	add := func(key, title, desc, value string, secret bool) {
		v := value
		input := huh.NewInput().Key(key).Title(title).Description(desc).Value(&v)
		if secret {
			input = input.EchoMode(huh.EchoModePassword)
		}
		f.values[key] = &v
		f.initial[key] = value
		fields = append(fields, input)
	}
	if f.kind == domain.ProtocolInbound {
		in := f.app.session.Working.Inbounds[f.index]
		add("listen", "监听地址", "", optionalStringValue(in.Listen), false)
		add("port", "端口 / 端口区间", "", in.PortText(), false)
	}
	add("protocol", "协议", "F1 查看支持的协议", protocol, false)
	add("tag", "标签", "", f.tagValue(), false)

	var settings any
	if f.kind == domain.ProtocolInbound {
		settings = inboundProtocolSettings(f.app.session.Working.Inbounds[f.index])
	} else {
		settings = outboundProtocolSettings(f.app.session.Working.Outbounds[f.index])
	}
	spec, value := protocolFormSpec(f.kind, protocol, settings)
	f.unknown = unknownFieldKeys(settings)
	if spec != nil {
		for _, field := range spec.Fields() {
			fieldValue := value.FieldByName(field.GoName)
			if field.Shape == domain.ShapeArray {
				if listField, ok := listFieldFor(field, fieldValue); ok {
					index := len(f.lists)
					f.lists = append(f.lists, listField)
					key := "list." + field.Name
					f.listKeys[key] = index
					link := "按 Enter 编辑条目"
					fields = append(fields, huh.NewInput().Key(key).
						Title(fmt.Sprintf("%s · %d 项", fieldTitle(field), fieldValue.Len())).
						Description("Enter 打开条目列表；Ctrl+G 打开全部列表").
						Value(&link))
				}
				// 未展开字段不占主表单步骤；完整内容用 F4 查看。
				continue
			}
			// Address 虽为 Raw，但底层是 Optional[jsonx.Value]，可安全编辑字符串。
			if field.GoName != "Address" && (field.Shape == domain.ShapeRaw || field.Shape == domain.ShapeObject) {
				continue
			}
			text := scalarDisplay(fieldValue)
			add("settings."+field.Name, fieldTitle(field), fieldDescription(field), text, field.Secret)
		}
	}
	if f.kind == domain.ProtocolOutbound && strings.EqualFold(protocol, "vless") {
		fields = append(fields, huh.NewNote().
			Title("VLESS 出站为单用户").
			Description("address / port / id / encryption 直接位于 settings；多客户端请在入站的 users / clients 中管理。"))
	}
	if f.kind == domain.ProtocolInbound && strings.EqualFold(protocol, "vless") &&
		f.app.session.VLESSClientsOverrideActive(f.index) {
		fields = append(fields, huh.NewNote().
			Title("clients 当前覆盖 users").
			Description("clients 非 null（空数组也生效）时，users 不会被读取；两个数组都会原样保留。"))
	}
	f.unknownNote = nil
	// 传输入口与列表入口一样占用一个焦点步骤；值只是提示，不参与 settings 提交。
	streamLink := "按 Enter 打开；Ctrl+T 也可直接进入"
	if stream := f.app.session.ExistingStreamSettings(f.kind, f.index); stream != nil {
		network, _ := stream.Network.Value()
		security, _ := stream.Security.Value()
		streamLink = fmt.Sprintf("network=%s security=%s · Enter 打开", displayOrUnset(network), displayOrUnset(security))
	}
	fields = append(fields, huh.NewInput().Key("stream").
		Title("传输设置 streamSettings").
		Description("兼容字段过滤、TLS/REALITY 与各传输参数；未知键原样保留").
		Value(&streamLink))
	f.fields = fields
	group := huh.NewGroup(fields...).Title(fmt.Sprintf("%ss[%d] · %s", kindName(f.kind), f.index, protocol))
	f.form = huh.NewForm(group).WithShowHelp(false).WithShowErrors(true)
	_ = f.form.Init()
}

func kindName(kind domain.ProtocolKind) string {
	if kind == domain.ProtocolInbound {
		return "inbound"
	}
	return "outbound"
}

func (f *protocolForm) tagValue() string {
	_, tag := f.item()
	return tag
}

func scalarDisplay(v reflect.Value) string {
	if !v.IsValid() {
		return ""
	}
	if isOptionalValue(v) {
		if v.Addr().MethodByName("IsNull").Call(nil)[0].Bool() {
			return ""
		}
		value := v.Addr().MethodByName("Value").Call(nil)[0]
		return scalarDisplay(value)
	}
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return ""
		}
		if value, ok := domain.AsRawValue(v.Interface()); ok {
			if text, ok := domain.RawText(value); ok {
				return text
			}
			return domain.RawJSON(value)
		}
		return ""
	case reflect.String:
		return v.String()
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	default:
		return ""
	}
}

func isOptionalValue(v reflect.Value) bool {
	return v.Kind() == reflect.Struct && strings.HasPrefix(v.Type().Name(), "Optional[")
}

func (f *protocolForm) commit() error {
	if f.app.session == nil {
		return nil
	}
	oldProtocol := f.protocol()
	newProtocol := oldProtocol
	if v := f.values["protocol"]; v != nil && strings.TrimSpace(*v) != "" {
		newProtocol = strings.TrimSpace(*v)
	}
	if err := f.commitSettings(); err != nil {
		return err
	}
	if err := f.validateTopLevel(); err != nil {
		return err
	}
	if !f.formValuesChanged() && newProtocol == oldProtocol {
		return nil
	}
	f.commitTopLevel()
	if newProtocol != oldProtocol {
		f.changeProtocol(newProtocol)
	}
	f.app.session.MarkDirty()
	return nil
}

func (f *protocolForm) formValuesChanged() bool {
	for key, ptr := range f.values {
		if *ptr != f.initial[key] {
			return true
		}
	}
	return false
}

func (f *protocolForm) commitTopLevel() {
	if f.kind == domain.ProtocolInbound {
		in := f.app.session.Working.Inbounds[f.index]
		if v := f.values["listen"]; v != nil {
			setOptionalString(&in.Listen, *v)
		}
		if v := f.values["port"]; v != nil {
			setProtocolPort(in, *v)
		}
		if v := f.values["tag"]; v != nil {
			setOptionalString(&in.Tag, *v)
		}
	} else {
		out := f.app.session.Working.Outbounds[f.index]
		if v := f.values["tag"]; v != nil {
			setOptionalString(&out.Tag, *v)
		}
	}
}

// validateTopLevel 校验顶层自由编辑字段；不合法时返回错误且不写回。
// listen 与 port 的规则来自 InboundSpec 声明表，校验与写回共用同一来源。
func (f *protocolForm) validateTopLevel() error {
	if f.kind != domain.ProtocolInbound {
		return nil
	}
	inboundSpec, _ := domain.InboundSpec.Field("listen")
	if v := f.values["listen"]; v != nil {
		if err := domain.ValidateValue("listen", inboundSpec.Rule(), *v); err != nil {
			return err
		}
	}
	portSpec, _ := domain.InboundSpec.Field("port")
	if v := f.values["port"]; v != nil {
		if err := domain.ValidateValue("port", portSpec.Rule(), *v); err != nil {
			return err
		}
	}
	return nil
}

func (f *protocolForm) changeProtocol(newProtocol string) {
	// 旧 settings 已由 commitSettings 写回；协议切换时完整保留 Raw 并重建强类型视图。
	if f.kind == domain.ProtocolInbound {
		f.app.session.ChangeInboundProtocol(f.index, newProtocol)
	} else {
		f.app.session.ChangeOutboundProtocol(f.index, newProtocol)
	}
	f.protocolFormRebuild()
	f.app.message = "协议已切换；原 settings 原样保留，请按新协议核对字段"
}

func (f *protocolForm) protocolFormRebuild() {
	f.values = map[string]*string{}
	f.initial = map[string]string{}
	f.rebuild()
}

func (f *protocolForm) commitSettings() error {
	var value reflect.Value
	var spec *domain.TypeSpec
	if f.kind == domain.ProtocolInbound && f.app.session.Working.Inbounds[f.index].Settings != nil {
		settings := f.app.session.Working.Inbounds[f.index].Settings
		spec, value = protocolFormSpec(f.kind, f.protocol(), settings)
	}
	if f.kind == domain.ProtocolOutbound && f.app.session.Working.Outbounds[f.index].Settings != nil {
		settings := f.app.session.Working.Outbounds[f.index].Settings
		spec, value = protocolFormSpec(f.kind, f.protocol(), settings)
	}
	if spec == nil || !value.IsValid() {
		return nil
	}
	for _, field := range spec.Fields() {
		ptr := f.values["settings."+field.Name]
		if ptr == nil {
			continue
		}
		if err := domain.ValidateValue("settings."+field.Name, field.Rule(), *ptr); err != nil {
			return err
		}
		fv := value.FieldByName(field.GoName)
		if err := setScalarFromString(fv, *ptr); err != nil {
			return fmt.Errorf("settings.%s: %w", field.Name, err)
		}
	}
	return nil
}

func (f *protocolForm) protocol() string {
	protocol, _ := f.item()
	return protocol
}

func setScalarFromString(v reflect.Value, text string) error {
	if isOptionalValue(v) {
		if text == "" {
			v.Addr().MethodByName("Unset").Call(nil)
			return nil
		}
		inner := reflect.New(v.FieldByName("value").Type()).Elem()
		if err := setScalarFromString(inner, text); err != nil {
			return err
		}
		v.Addr().MethodByName("Set").Call([]reflect.Value{inner})
		return nil
	}
	switch v.Kind() {
	case reflect.Interface:
		if v.Type().String() == "jsonx.Value" {
			if text == "" {
				v.SetZero()
			} else {
				v.Set(reflect.ValueOf(domain.NewRawString(text)))
			}
			return nil
		}
		return fmt.Errorf("不支持的接口字段")
	case reflect.String:
		v.SetString(text)
	case reflect.Bool:
		b, err := strconv.ParseBool(text)
		if err != nil {
			return err
		}
		v.SetBool(b)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			return err
		}
		v.SetUint(n)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return err
		}
		v.SetInt(n)
	}
	return nil
}

// openFocusedValuePicker 处理协议字段之外的 F1；返回 true 表示已消费该按键。
func (f *protocolForm) openFocusedValuePicker() bool {
	key := focusedFieldKey(f.form)
	if key == "" || key == "protocol" {
		return false
	}
	if !strings.HasPrefix(key, "settings.") {
		f.app.message = "当前字段没有可选值"
		return true
	}
	fieldName := strings.TrimPrefix(key, "settings.")
	var settings any
	if f.kind == domain.ProtocolInbound {
		settings = inboundProtocolSettings(f.app.session.Working.Inbounds[f.index])
	} else {
		settings = outboundProtocolSettings(f.app.session.Working.Outbounds[f.index])
	}
	spec, _ := protocolFormSpec(f.kind, f.protocol(), settings)
	ptr := f.values[key]
	if ptr == nil {
		f.app.message = "当前字段没有可选值"
		return true
	}
	title := fieldName
	var field domain.FieldSpec
	if spec != nil {
		if found, ok := spec.Field(fieldName); ok {
			field = found
			title = fieldTitle(found)
		}
	}
	result := func(value string) {
		if value == generateChoiceValue {
			f.generateFocusedValue()
			return
		}
		*ptr = value
		syncFocusedInput(f.form, key, ptr)
	}
	choices := enumFieldChoicesWithGenerate(field, *ptr)
	if len(choices) == 0 {
		f.app.message = "当前字段没有可选值"
		return true
	}
	f.app.push(newValuePicker(f.app, title, choices, *ptr, result))
	return true
}

func (f *protocolForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if handled, cmd := wrapFormTab(f.form, f.fields, key); handled {
			return f, cmd
		}
		if name := focusedFieldKey(f.form); strings.HasPrefix(name, "list.") && key.Text != "" {
			f.app.message = "条目入口不接收文字；按 Enter 打开列表"
			return f, nil
		}
		if focusedFieldKey(f.form) == "stream" && key.Text != "" {
			f.app.message = "传输入口不接收文字；按 Enter 打开，或按 Ctrl+T"
			return f, nil
		}
		// 文本输入中的可打印字符必须交给 huh，不能被 e/w/n 等屏幕快捷键截获。
		if key.Text != "" && formFocusesTextInput(f.form) {
			model, cmd := f.form.Update(msg)
			if updated, ok := model.(*huh.Form); ok {
				f.form = updated
			}
			return f, cmd
		}
		switch key.String() {
		case keyEnter:
			if focusedFieldKey(f.form) == "stream" {
				if err := f.commit(); err != nil {
					f.app.message = err.Error()
					return f, nil
				}
				f.app.push(newStreamScreen(f.app, f.kind, f.index))
				return f, nil
			}
			if index, ok := f.listKeys[focusedFieldKey(f.form)]; ok {
				if err := f.commit(); err != nil {
					f.app.message = err.Error()
					return f, nil
				}
				f.app.push(newEntryListScreenAt(f.app, f, f.lists, index))
				return f, nil
			}
			if enterOnLastField(f.form, f.fields, key) {
				if err := f.commit(); err != nil {
					f.app.message = err.Error()
					return f, nil
				}
				f.app.pop()
				return f, nil
			}
		case keyBack:
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			f.app.pop()
			return f, nil
		case "ctrl+s":
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
			}
			return f, nil
		case "ctrl+v":
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
		case keyEntryList:
			if len(f.lists) == 0 {
				f.app.message = "该协议没有可编辑的条目列表"
				return f, nil
			}
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			f.app.push(newEntryListScreen(f.app, f, f.lists))
			return f, nil
		case "ctrl+t":
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			f.app.push(newStreamScreen(f.app, f.kind, f.index))
			return f, nil
		case keyJSON:
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			initial := f.app.session.ProtocolSettingsJSON(f.kind, f.index)
			f.app.push(newJSONEditScreen(f.app, "settings", initial, func(raw string) error {
				return f.app.session.SetProtocolSettingsJSON(f.kind, f.index, raw)
			}))
			return f, nil
		case keyBlockPreview:
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			f.openBlockPreview()
			return f, nil
		case keyGenerate:
			f.generateFocusedValue()
			return f, nil
		case keyUnknown:
			f.app.push(newUnknownFieldsScreen(f.app, f.unknown))
			return f, nil
		case keyProtocols:
			if f.openFocusedValuePicker() {
				return f, nil
			}
			current := f.protocol()
			if value := f.values["protocol"]; value != nil {
				current = *value
			}
			f.app.push(newProtocolListScreen(f.app, f.kind, current, func(protocol string) {
				if err := f.commit(); err != nil {
					f.app.message = err.Error()
					return
				}
				defaultSettings, ok := apppkg.ProtocolDefault(f.kind, protocol)
				if !ok {
					f.app.message = "该协议没有可套用的默认模板，请手工填写 settings"
					return
				}
				wasEmpty := f.app.session.ProtocolSettingsEmpty(f.kind, f.index)
				if err := f.app.session.ApplyProtocolDefault(f.kind, f.index, protocol, defaultSettings); err != nil {
					f.app.message = err.Error()
					return
				}
				f.protocolFormRebuild()
				if wasEmpty {
					f.app.message = "已选择协议并载入默认 settings；可继续编辑所有字段"
				} else {
					f.app.message = "协议已切换；原 settings 原样保留，请按新协议核对字段"
				}
			}))
			return f, nil
		case keyMigrate:
			if f.kind != domain.ProtocolOutbound {
				f.app.message = "旧形态迁移仅适用于出站"
				return f, nil
			}
			if err := f.commit(); err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			preview, err := f.app.session.PreviewOutboundMigration(f.index)
			if err != nil {
				f.app.message = err.Error()
				return f, nil
			}
			screen := newJSONEditScreen(f.app, "旧 → 扁平迁移 · settings", preview.JSON, func(raw string) error {
				if err := f.app.session.SetProtocolSettingsJSON(domain.ProtocolOutbound, f.index, raw); err != nil {
					return err
				}
				f.protocolFormRebuild()
				return nil
			})
			screen.successMessage = "已迁移为扁平 settings；返回列表后按 u 可还原"
			if len(preview.Unmapped) > 0 {
				screen.message = "未映射字段已原样保留（当前版本不识别）：" + strings.Join(preview.Unmapped, ", ")
			}
			f.app.message = "迁移预览：Ctrl+S 应用，Esc 取消；应用后 u 可还原"
			f.app.push(screen)
			return f, nil
		}
	}
	model, cmd := f.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		f.form = updated
	}
	return f, cmd
}

func (f *protocolForm) View(width int) string {
	return f.form.View()
}

// formFocusesTextInput 判断焦点是否在单行或多行文本控件上。
// 只用于放行可打印字符；Ctrl 组合键、Esc、Tab、F4 等仍由屏幕统一处理。
func formFocusesTextInput(form *huh.Form) bool {
	if form == nil || form.GetFocusedField() == nil {
		return false
	}
	switch form.GetFocusedField().(type) {
	case *huh.Input, *huh.Text:
		return true
	default:
		return false
	}
}

func (a *App) openOutbound(index int) {
	if index < 0 || index >= len(a.session.Working.Outbounds) {
		return
	}
	form := &protocolForm{app: a, kind: domain.ProtocolOutbound, index: index,
		values: map[string]*string{}, initial: map[string]string{}}
	form.rebuild()
	a.push(form)
}

// protocolListScreen 列出当前方向的协议，可选择支持协议并回调父表单。
type protocolListScreen struct {
	app      *App
	kind     domain.ProtocolKind
	current  string
	cursor   int
	onSelect func(string)
}

func newProtocolListScreen(a *App, kind domain.ProtocolKind, current string, onSelect func(string)) *protocolListScreen {
	s := &protocolListScreen{app: a, kind: kind, current: current, onSelect: onSelect}
	for i, name := range domain.ProtocolNames(kind) {
		if name == current {
			s.cursor = i
			break
		}
	}
	return s
}

func (s *protocolListScreen) Kind() screenKind { return screenProtocols }
func (s *protocolListScreen) Footer() string {
	return "↑↓/j k 选择  Enter 选中  Esc 返回（不丢修改）"
}

func (s *protocolListScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	names := domain.ProtocolNames(s.kind)
	switch key.String() {
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(names)-1 {
			s.cursor++
		}
	case keyEnter:
		if len(names) == 0 {
			return s, nil
		}
		name := names[s.cursor]
		info, _ := domain.ProtocolInfoFor(s.kind, name)
		if !info.Supported {
			s.app.message = "未支持协议不套用默认模板；可用 F4 编辑完整 settings"
			return s, nil
		}
		s.app.pop()
		if s.onSelect != nil {
			s.onSelect(name)
		}
	case keyBack:
		s.app.pop()
	}
	return s, nil
}

func (s *protocolListScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(kindName(s.kind)+" 支持的协议") + "\n\n")
	for i, name := range domain.ProtocolNames(s.kind) {
		info, _ := domain.ProtocolInfoFor(s.kind, name)
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		status := "支持（有表单）"
		if !info.Supported {
			status = "Xray 清单存在，未支持"
		}
		b.WriteString(marker + sectionColumn(name, 18) + hintStyle.Render(status) + "\n")
	}
	b.WriteString("\n" + hintStyle.Render("Enter 选中支持协议并载入默认 settings；未支持协议保留原值，可用 F4 编辑") + "\n")
	return b.String()
}
