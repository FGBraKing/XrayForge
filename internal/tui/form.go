package tui

import (
	"fmt"
	"reflect"
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

// inboundForm 由 Inbound / VLESS 声明表驱动生成。
type inboundForm struct {
	app      *App
	index    int
	form     *huh.Form
	values   map[string]*string
	focusKey string
}

func newInboundForm(a *App, index int) *inboundForm {
	f := &inboundForm{app: a, index: index, values: map[string]*string{}}
	f.rebuild()
	return f
}

func (f *inboundForm) Kind() screenKind { return screenForm }
func (f *inboundForm) Footer() string   { return footerForm }

func (f *inboundForm) Resize(width, height int) {
	if f.form != nil {
		f.form.WithWidth(max(width-6, 40))
	}
}

// rebuild 在协议变化后重建字段集合；旧值已在 commit 时写回，未知 settings 由 Raw 保留。
func (f *inboundForm) rebuild() {
	in := f.app.session.Working.Inbounds[f.index]
	fields := make([]huh.Field, 0, 12)
	add := func(spec domain.FieldSpec, current string) {
		value := current
		f.values[spec.Name] = &value
		input := huh.NewInput().
			Key(spec.Name).
			Title(fieldTitle(spec)).
			Value(&value)
		if !spec.Verified {
			input.Description("未核实字段：可编辑与往返，但不产生校验规则")
		}
		fields = append(fields, input)
	}

	for _, spec := range domain.InboundSpec.Fields() {
		switch spec.GoName {
		case "Listen", "Tag":
			add(spec, optionalString(in, spec.GoName))
		case "Port":
			add(spec, in.PortText())
		case "Protocol":
			add(spec, in.Protocol)
		case "Stream":
			if in.Stream.IsSet() && !in.Stream.IsNull() {
				stream, _ := in.Stream.Value()
				for _, ss := range domain.StreamSettingsSpec.Fields() {
					if ss.GoName == "Network" || ss.GoName == "Security" {
						add(ss, optionalStringPtr(stream, ss.GoName))
					}
				}
			}
		}
	}
	if in.Settings != nil && in.Settings.VLESS != nil {
		settings := in.Settings.VLESS
		for _, spec := range domain.VLESSInboundSpec.Fields() {
			if spec.GoName == "Decryption" {
				add(spec, optionalStringValue(settings.Decryption))
			}
		}
		if settings.Users != nil || settings.Clients != nil {
			fields = append(fields, huh.NewNote().
				Title("users / clients").
				Description("用户列表在本切片中只读原样保留；M1/M2 提供结构化编辑。"))
		}
	}
	if len(fields) == 0 {
		fields = append(fields, huh.NewNote().Title("该协议暂无表单，settings 原样保留"))
	}
	group := huh.NewGroup(fields...).Title(fmt.Sprintf("inbounds[%d] · %s", f.index, in.Protocol))
	f.form = huh.NewForm(group).WithShowHelp(false).WithShowErrors(true)
	// 表单需要一次 Init 才能建立焦点与光标状态。
	_ = f.form.Init()
}

func (f *inboundForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case keyBack:
			f.commit()
			f.app.pop()
			return f, nil
		case "ctrl+s":
			f.commit()
			return f, nil
		case "ctrl+v":
			f.commit()
		}
	}
	model, cmd := f.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		f.form = updated
	}
	if focused := f.form.GetFocusedField(); focused != nil {
		f.focusKey = focused.GetKey()
	}
	return f, cmd
}

// commit 把控件值写回领域对象；空串表示 unset，null 状态在清空时按设计回到 unset。
func (f *inboundForm) commit() {
	in := f.app.session.Working.Inbounds[f.index]
	for name, ptr := range f.values {
		value := *ptr
		switch name {
		case "listen":
			setOptionalString(&in.Listen, value)
		case "tag":
			setOptionalString(&in.Tag, value)
		case "protocol":
			if value != "" {
				in.Protocol = value
			}
		case "port":
			if value == "" {
				in.Port.Unset()
			} else if n, err := strconv.Atoi(value); err == nil {
				in.SetPortNumber(n)
			}
		case "decryption":
			if in.Settings != nil && in.Settings.VLESS != nil {
				setOptionalString(&in.Settings.VLESS.Decryption, value)
			}
		case "network", "security":
			if in.Stream.IsSet() && !in.Stream.IsNull() {
				stream, _ := in.Stream.Value()
				if name == "network" {
					setOptionalString(&stream.Network, value)
				} else {
					setOptionalString(&stream.Security, value)
				}
			}
		}
	}
	f.app.session.MarkDirty()
}

func (f *inboundForm) View(width int) string {
	f.focusKey = ""
	if focused := f.form.GetFocusedField(); focused != nil {
		f.focusKey = focused.GetKey()
	}
	if f.focusKey != "" {
		issues := f.app.session.ValidateLocal()
		var matching []string
		for _, is := range issues {
			if issueMatchesField(is.Path, f.index, f.focusKey) {
				matching = append(matching, is.Message)
			}
		}
		if len(matching) > 0 {
			return f.form.View() + "\n" + warnStyle.Render("⚠ "+matching[0])
		}
	}
	return f.form.View()
}

func issueMatchesField(path string, index int, key string) bool {
	prefix := "$.inbounds[" + itoa(index) + "]"
	if path == prefix+"."+key {
		return true
	}
	if key == "decryption" && path == prefix+".settings.decryption" {
		return true
	}
	return false
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}

func fieldTitle(spec domain.FieldSpec) string {
	if spec.Verified {
		return spec.Name
	}
	return spec.Name + "（未核实）"
}

func optionalStringValue(o domain.Optional[string]) string {
	v, _ := o.Value()
	return v
}

func optionalString(in *domain.Inbound, goName string) string {
	v := reflect.ValueOf(in).Elem().FieldByName(goName)
	return optionalValueString(v)
}

func optionalStringPtr(stream *domain.StreamSettings, goName string) string {
	v := reflect.ValueOf(stream).Elem().FieldByName(goName)
	return optionalValueString(v)
}

func optionalValueString(v reflect.Value) string {
	if !v.IsValid() || v.Kind() != reflect.Struct {
		return ""
	}
	addr := v.Addr()
	if !addr.MethodByName("IsSet").Call(nil)[0].Bool() || addr.MethodByName("IsNull").Call(nil)[0].Bool() {
		return ""
	}
	value := addr.MethodByName("Value").Call(nil)[0]
	if value.Kind() == reflect.String {
		return value.String()
	}
	return ""
}

func setOptionalString(o *domain.Optional[string], value string) {
	if value == "" {
		o.Unset()
		return
	}
	o.Set(value)
}
