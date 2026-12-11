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
	focusable := focusableFields(fields)
	if len(focusable) < 2 || form.GetFocusedField() != focusable[len(focusable)-1] {
		return false, nil
	}
	cmds := make([]tea.Cmd, 0, len(focusable)-1)
	for i := 1; i < len(focusable); i++ {
		cmds = append(cmds, form.PrevField())
	}
	return true, tea.Batch(cmds...)
}

// focusableFields 过滤掉 huh.Note 等 Skip 字段，只保留可获得焦点的字段。
func focusableFields(fields []huh.Field) []huh.Field {
	focusable := make([]huh.Field, 0, len(fields))
	for _, field := range fields {
		if !field.Skip() {
			focusable = append(focusable, field)
		}
	}
	return focusable
}

// lastFocusableField 返回最后一个可获得焦点的字段；没有时返回 nil。
func lastFocusableField(fields []huh.Field) huh.Field {
	focusable := focusableFields(fields)
	if len(focusable) == 0 {
		return nil
	}
	return focusable[len(focusable)-1]
}

// enterOnLastField 判断 Enter 是否落在最后一个可聚焦的单行字段上。
// 此时按「应用并返回」处理，避免 huh 完成表单后渲染空白视图。
// 多行 Text 的 Enter 用于换行，不在此拦截。
func enterOnLastField(form *huh.Form, fields []huh.Field, key tea.KeyPressMsg) bool {
	if form == nil || key.String() != keyEnter {
		return false
	}
	focused := form.GetFocusedField()
	if focused == nil || focused.Skip() {
		return false
	}
	if _, isText := focused.(*huh.Text); isText {
		return false
	}
	return focused == lastFocusableField(fields)
}

// refreshFormView 触发 huh 重建字段视图。huh 的 Group 会把字段渲染结果缓存进
// viewport，只在 Update 时重建；仅改 Accessor 绑定不会刷新已渲染内容。
func refreshFormView(form *huh.Form) {
	if form == nil {
		return
	}
	_, _ = form.Update(tea.KeyPressMsg{})
}

// textNewlineKeyMap 返回多行 Text 的键位：Enter 换行、Tab 切换字段。
// 必须在 huh.NewForm 之后用 Form.WithKeyMap 应用；NewForm 会用默认键位覆盖
// 字段级 WithKeyMap。
func textNewlineKeyMap() *huh.KeyMap {
	km := huh.NewDefaultKeyMap()
	km.Text.NewLine.SetKeys("enter", "alt+enter", "ctrl+j")
	km.Text.Next.SetKeys("tab")
	// Submit 留空：末字段按 Tab 不再提交表单，避免单字段表单出现空白视图。
	km.Text.Submit.SetKeys()
	return km
}

// standaloneTextKeyMap 用于整体 JSON 编辑：Enter 只换行，不触发表单提交。
func standaloneTextKeyMap() *huh.KeyMap {
	km := huh.NewDefaultKeyMap()
	km.Text.NewLine.SetKeys("enter", "alt+enter", "ctrl+j")
	km.Text.Next.SetKeys()
	km.Text.Submit.SetKeys()
	return km
}

// multilineText 返回多行输入；Enter 换行由表单键位（textNewlineKeyMap）提供。
func multilineText(key, title string, value *string, lines int) huh.Field {
	return huh.NewText().Key(key).Title(title).Value(value).Lines(lines)
}

// standaloneText 返回独立多行 JSON 输入；Enter 换行由 standaloneTextKeyMap 提供。
func standaloneText(key, title string, value *string) huh.Field {
	return huh.NewText().Key(key).Title(title).Value(value)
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

// fieldTitle 在字段名后标注必填 / 可选，未核实字段保留原徽标。
func fieldTitle(spec domain.FieldSpec) string {
	if !spec.Verified {
		return spec.Name + "（未核实）"
	}
	if spec.Required {
		return spec.Name + "（必填）"
	}
	return spec.Name + "（可选）"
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
	if hint := valueRuleHint(spec.Rule()); hint != "" {
		parts = append(parts, hint)
	}
	return strings.Join(parts, "；")
}

// valueRuleHint 把值形态翻译成一行用户可读的约束提示。
func valueRuleHint(rule domain.ValueRule) string {
	switch rule.Kind {
	case domain.ValuePort:
		return "必须是 0..65535 的整数"
	case domain.ValuePortList:
		return "填数字、逗号分隔的端口或端口区间"
	case domain.ValueInt:
		return "必须是整数"
	case domain.ValueNumber:
		return "必须是数字"
	case domain.ValueBool:
		return "填 true 或 false"
	case domain.ValueIP:
		return "必须是 IPv4 或 IPv6 字面量"
	case domain.ValueIPv4:
		return "必须是点分十进制 IPv4"
	case domain.ValueDomain:
		return "必须是域名或主机名"
	case domain.ValueHex:
		return "必须是十六进制字符串"
	case domain.ValueHexList:
		return "必须是逗号分隔的十六进制串"
	case domain.ValueDuration:
		return "必须带单位，如 30s"
	case domain.ValueBase64:
		return "必须是 base64 字符串"
	case domain.ValueJSON:
		return "必须是合法 JSON"
	case domain.ValueListen:
		return "填 IP、localhost 或 Unix socket 路径"
	}
	return ""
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
