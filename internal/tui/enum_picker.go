package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/domain"
)

// enumValues 从已核实声明中取可选值；过滤已移除值与 Raw 形状，保留声明原样拼写。
func enumValues(field domain.FieldSpec) []string {
	if !field.Verified || field.Shape != domain.ShapeScalar || len(field.Enum) == 0 {
		return nil
	}
	removed := make(map[string]bool, len(field.RemovedEnum))
	for _, value := range field.RemovedEnum {
		removed[value] = true
	}
	values := make([]string, 0, len(field.Enum))
	for _, value := range field.Enum {
		if !removed[value] {
			values = append(values, value)
		}
	}
	return values
}

// enumChoices 返回指定字段的可选值；没有声明 Enum 时返回 nil。
func enumChoices(spec *domain.TypeSpec, fieldName string) []string {
	if spec == nil {
		return nil
	}
	field, ok := spec.Field(fieldName)
	if !ok {
		return nil
	}
	return enumValues(field)
}

// specHasEnum 判断声明表里是否有可直接选择的标量枚举字段。
func specHasEnum(spec *domain.TypeSpec) bool {
	if spec == nil {
		return false
	}
	for _, field := range spec.Fields() {
		if len(enumValues(field)) > 0 {
			return true
		}
	}
	return false
}

// focusedFieldKey 返回当前聚焦字段的 key；Note 或无焦点时返回空串。
func focusedFieldKey(form *huh.Form) string {
	if form == nil || form.GetFocusedField() == nil {
		return ""
	}
	return form.GetFocusedField().GetKey()
}

// syncFocusedInput 把选值回调写回的 *string 同步到 huh.Input 的内部文本缓冲。
// huh.Input 在 Accessor 绑定时才读取指针，随后只维护自己的 textinput；
// 直接改指针会让下一次按键用旧缓冲覆盖刚选中的值。
func syncFocusedInput(form *huh.Form, key string, value *string) {
	if form == nil || value == nil {
		return
	}
	focused := form.GetFocusedField()
	if focused == nil || focused.GetKey() != key {
		return
	}
	if input, ok := focused.(*huh.Input); ok {
		input.Accessor(huh.NewPointerAccessor(value))
		refreshFormView(form)
	}
}

type valueChoice struct {
	value   string
	hint    string
	enabled bool
	// generate 标记该项不是取值本身，而是「用 Xray 生成」的动作。
	generate bool
}

// valuePickerScreen 是 F1 的通用选值列表；Esc 只返回，不修改任何绑定。
type valuePickerScreen struct {
	app      *App
	title    string
	choices  []valueChoice
	cursor   int
	onSelect func(string)
}

func newValuePicker(a *App, title string, choices []valueChoice, current string, onSelect func(string)) *valuePickerScreen {
	s := &valuePickerScreen{app: a, title: title, choices: choices, onSelect: onSelect}
	for i, choice := range choices {
		if choice.value == current {
			s.cursor = i
			break
		}
	}
	return s
}

// enumFieldChoices 把字段可选值转为列表项；current 仅作标记，不改变可选集合。
func enumFieldChoices(field domain.FieldSpec, current string) []valueChoice {
	values := enumValues(field)
	if len(values) == 0 {
		return nil
	}
	choices := make([]valueChoice, 0, len(values))
	for _, value := range values {
		choice := valueChoice{value: value, enabled: true}
		if value == current {
			choice.hint = "当前值"
		}
		choices = append(choices, choice)
	}
	return choices
}

// enumFieldChoicesWithGenerate 在可选值之外追加「用 Xray 生成」项。
// 用于取值既有枚举、又有复杂形态的字段（如 VLESS 的 decryption / encryption）：
// none 是常用取值，其余形态由 xray vlessenc 生成。
func enumFieldChoicesWithGenerate(field domain.FieldSpec, current string) []valueChoice {
	choices := enumFieldChoices(field, current)
	if len(choices) == 0 || generatorKind(field) == "" {
		return choices
	}
	return append(choices, valueChoice{value: generateChoiceValue, hint: "用 Xray 生成", enabled: true, generate: true})
}

// generateChoiceValue 是选值屏中代表「生成」动作的哨兵值。
// 真实取值不可能等于它，因此不会与枚举值冲突。
const generateChoiceValue = "\x00generate"

// pushEnumPicker 在 spec 的字段有可选值时压入选值屏，返回是否成功压入。
func pushEnumPicker(a *App, title, fieldName string, spec *domain.TypeSpec, current string, onSelect func(string)) bool {
	if spec == nil {
		return false
	}
	field, ok := spec.Field(fieldName)
	if !ok {
		return false
	}
	choices := enumFieldChoices(field, current)
	if len(choices) == 0 {
		return false
	}
	a.push(newValuePicker(a, title, choices, current, onSelect))
	return true
}

func (s *valuePickerScreen) Kind() screenKind { return screenValuePicker }
func (s *valuePickerScreen) Footer() string {
	return "↑↓/j k 选择  Enter 应用  Esc 返回（不修改）"
}

func (s *valuePickerScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(s.choices)-1 {
			s.cursor++
		}
	case keyEnter:
		if len(s.choices) == 0 {
			return s, nil
		}
		choice := s.choices[s.cursor]
		if !choice.enabled || s.onSelect == nil {
			s.app.message = "该值当前不可选"
			return s, nil
		}
		s.app.pop()
		s.onSelect(choice.value)
	case keyBack:
		s.app.pop()
	default:
		if key.Text != "" {
			s.app.message = "选值屏不接收文字输入；按 Esc 返回后可继续编辑"
		}
	}
	return s, nil
}

func (s *valuePickerScreen) View(width int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(s.title) + "\n\n")
	start, end := listWindow(s.cursor, len(s.choices), s.app.listLimit())
	for i := start; i < end; i++ {
		choice := s.choices[i]
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		line := marker + sectionColumn(choice.value, 28)
		if choice.generate {
			line = marker + sectionColumn("用 Xray 生成", 28)
		}
		if choice.hint != "" {
			line += hintStyle.Render(choice.hint)
		}
		b.WriteString(line + "\n")
	}
	if len(s.choices) == 0 {
		b.WriteString("（该字段没有可选值）\n")
	}
	return b.String()
}
