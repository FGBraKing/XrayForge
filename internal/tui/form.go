package tui

import (
	"reflect"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

// wrapFormTab 在 huh 表单末字段收到 Tab 时把焦点循环回第一字段。
// huh v2 默认在末字段禁用 Next，仅返回已消费该按键与需要执行的命令。
func wrapFormTab(form *huh.Form, fields []huh.Field, key tea.KeyPressMsg) (bool, tea.Cmd) {
	if form == nil || key.String() != keyTab {
		return false, nil
	}
	// huh 的 Note 默认 Skip()，不会被焦点选中；末字段须按可聚焦字段判断。
	focusable := make([]huh.Field, 0, len(fields))
	for _, field := range fields {
		if !field.Skip() {
			focusable = append(focusable, field)
		}
	}
	if len(focusable) < 2 || form.GetFocusedField() != focusable[len(focusable)-1] {
		return false, nil
	}
	cmds := make([]tea.Cmd, 0, len(focusable)-1)
	for i := 1; i < len(focusable); i++ {
		cmds = append(cmds, form.PrevField())
	}
	return true, tea.Batch(cmds...)
}

// inboundForm 是 protocolForm 的兼容包装，供既有测试与跳转逻辑使用。
type inboundForm struct {
	*protocolForm
}

func newInboundForm(a *App, index int) *inboundForm {
	inner := &protocolForm{app: a, kind: domain.ProtocolInbound, index: index,
		values: map[string]*string{}, initial: map[string]string{}}
	inner.rebuild()
	return &inboundForm{protocolForm: inner}
}

func (f *inboundForm) commit() error { return f.protocolForm.commit() }

func (f *inboundForm) Update(msg tea.Msg) (Screen, tea.Cmd) { return f.protocolForm.Update(msg) }

func (f *inboundForm) View(width int) string {
	f.focusKey = ""
	if focused := f.form.GetFocusedField(); focused != nil {
		f.focusKey = focused.GetKey()
	}
	view := f.form.View()
	if f.focusKey == "" || f.app.session == nil {
		return view
	}
	issues := f.app.session.ValidateLocal()
	for _, is := range issues {
		if issueMatchesField(is.Path, f.index, f.focusKey) {
			return view + "\n" + warnStyle.Render("⚠ "+is.Message)
		}
	}
	return view
}

func issueMatchesField(path string, index int, key string) bool {
	cur := (&domain.Cursor{}).Field("inbounds").Index(index)
	if path == cur.Field(key).String() {
		return true
	}
	if len(key) > 9 && key[:9] == "settings." && path == cur.Field("settings").Field(key[9:]).String() {
		return true
	}
	if key == "decryption" && path == cur.Field("settings").Field("decryption").String() {
		return true
	}
	return false
}

func optionalStringValue(value domain.Optional[string]) string {
	text, _ := value.Value()
	return text
}

func setOptionalString(target *domain.Optional[string], text string) {
	if text == "" {
		target.Unset()
		return
	}
	target.Set(text)
}

func fieldTitle(spec domain.FieldSpec) string {
	if spec.Verified {
		return spec.Name
	}
	return spec.Name + "（未核实）"
}

// fieldDescription 只展示已核实的 Xray 默认值，不替未核实字段补猜默认行为。
func fieldDescription(spec domain.FieldSpec) string {
	parts := make([]string, 0, 2)
	if spec.Verified && spec.Default != "" {
		parts = append(parts, "Xray 默认值："+spec.Default)
	}
	if len(enumValues(spec)) > 0 {
		parts = append(parts, "按 F1 选择可选值")
	}
	return strings.Join(parts, "；")
}

// unknownFieldKeys 从协议 settings 的 Base.Extra 读取未知键，全程只读。
func unknownFieldKeys(settings any) []string {
	if settings == nil {
		return nil
	}
	value := reflect.ValueOf(settings)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return nil
	}
	wrapper := value.Elem()
	for i := 0; i < wrapper.NumField(); i++ {
		ptr := wrapper.Field(i)
		if ptr.Kind() != reflect.Pointer || ptr.IsNil() {
			continue
		}
		base := ptr.Elem().FieldByName("Base")
		if !base.IsValid() || !base.CanAddr() {
			continue
		}
		b, ok := base.Addr().Interface().(*domain.Base)
		if !ok {
			continue
		}
		keys := make([]string, 0, len(b.Extra))
		for _, raw := range b.Extra {
			if !raw.Invalid {
				keys = append(keys, raw.Key)
			}
		}
		return keys
	}
	return nil
}
