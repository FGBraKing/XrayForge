package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/app"
)

// rawObjectScreen 把 Raw 子对象按顶层键展开为结构化字段；
// 只修改用户选中的键，其余键、顺序、注释原样保留。
type rawObjectScreen struct {
	app         *App
	title       string
	readTarget  func() any
	writeTarget func() any
	goName      string
	cursor      int
	entries     []app.RawObjectEntry
	message     string
}

func newRawObjectScreen(a *App, title string, readTarget, writeTarget func() any, goName string) *rawObjectScreen {
	s := &rawObjectScreen{app: a, title: title, readTarget: readTarget, writeTarget: writeTarget, goName: goName}
	s.reload()
	return s
}

func (s *rawObjectScreen) Kind() screenKind { return screenRawObject }
func (s *rawObjectScreen) Footer() string {
	return "↑/↓ 移动  Enter 编辑  n 新增  d 删除  e 完整 JSON  Esc 返回"
}

func (s *rawObjectScreen) reload() {
	entries, err := s.app.session.RawObjectEntries(s.readTarget(), s.goName)
	if err != nil {
		s.message = err.Error()
		s.entries = nil
		return
	}
	s.message = ""
	s.entries = entries
	if len(s.entries) == 0 {
		s.cursor = 0
		return
	}
	if s.cursor >= len(s.entries) {
		s.cursor = len(s.entries) - 1
	}
}

func (s *rawObjectScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyBack:
		s.app.pop()
	case keyUp, "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case keyDown, "j":
		if s.cursor < len(s.entries)-1 {
			s.cursor++
		}
	case keyTab:
		if len(s.entries) > 0 {
			s.cursor = (s.cursor + 1) % len(s.entries)
		}
	case keyShiftTab:
		if len(s.entries) > 0 {
			s.cursor = (s.cursor - 1 + len(s.entries)) % len(s.entries)
		}
	case keyEnter:
		s.editCurrent()
	case "n":
		s.app.push(newRawObjectAddScreen(s.app, s.title, s.writeTarget, s.goName, s.reload))
	case "d":
		s.deleteCurrent()
	case "e", keyJSON:
		s.openJSON()
	}
	return s, nil
}

func (s *rawObjectScreen) editCurrent() {
	if len(s.entries) == 0 {
		s.app.message = "当前子对象为空；按 n 新增键，或按 e 编辑完整 JSON"
		return
	}
	entry := s.entries[s.cursor]
	switch entry.Kind {
	case "object", "array", "null":
		s.app.push(newJSONEditScreen(s.app, s.title+"."+entry.Key, entry.Value, func(raw string) error {
			if err := s.app.session.SetRawObjectEntryJSON(s.writeTarget(), s.goName, entry.Key, raw); err != nil {
				return err
			}
			s.reload()
			return nil
		}))
	default:
		s.app.push(newRawValueForm(s.app, s.title+"."+entry.Key, entry, func(value string) error {
			if err := s.app.session.SetRawObjectEntry(s.writeTarget(), s.goName, entry.Key, entry.Kind, value); err != nil {
				return err
			}
			s.reload()
			return nil
		}))
	}
}

func (s *rawObjectScreen) deleteCurrent() {
	if len(s.entries) == 0 {
		return
	}
	entry := s.entries[s.cursor]
	s.app.pushConfirmWith(confirmDeleteRawKey, "", s.title+"."+entry.Key, func() error {
		err := s.app.session.DeleteRawObjectEntry(s.writeTarget(), s.goName, entry.Key)
		s.reload()
		return err
	})
}

func (s *rawObjectScreen) openJSON() {
	s.app.push(newJSONEditScreen(s.app, s.title, s.fullJSON(), func(raw string) error {
		if err := s.app.session.SetRawField(s.writeTarget(), s.goName, raw); err != nil {
			return err
		}
		s.reload()
		return nil
	}))
}

// fullJSON 返回整个 Raw 子对象的完整 JSON；空字段显示 {}。
func (s *rawObjectScreen) fullJSON() string {
	raw := s.app.session.RawFieldJSON(s.readTarget(), s.goName)
	if strings.TrimSpace(raw) == "" {
		return "{}"
	}
	return raw
}

func (s *rawObjectScreen) View(width int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n\n", titleStyle.Render(s.title),
		hintStyle.Render(fmt.Sprintf("%d 个键", len(s.entries))))
	if len(s.entries) == 0 {
		b.WriteString(hintStyle.Render("（空对象）按 n 新增键，或按 e 编辑完整 JSON") + "\n")
		return b.String()
	}
	start, end := listWindow(s.cursor, len(s.entries), s.app.listLimit())
	for i := start; i < end; i++ {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		entry := s.entries[i]
		value := entry.Value
		if entry.Kind == "object" || entry.Kind == "array" {
			value = compactJSON(value)
		} else {
			value = compactText(value)
		}
		b.WriteString(marker + sectionColumn(entry.Key, 28) + sectionColumn(entry.Kind, 8) + value + "\n")
	}
	if s.message != "" {
		b.WriteString("\n" + errStyle.Render(s.message) + "\n")
	}
	return b.String()
}

// compactText 把过长标量截断成单行摘要。
func compactText(text string) string {
	compact := strings.Join(strings.Fields(text), " ")
	runes := []rune(compact)
	if len(runes) > 48 {
		return string(runes[:47]) + "…"
	}
	return compact
}

// rawValueForm 编辑 Raw 子对象里的 string / number / bool 标量值。
type rawValueForm struct {
	app     *App
	title   string
	kind    string
	value   string
	initial string
	save    func(string) error
	form    *huh.Form
	fields  []huh.Field
	message string
}

func newRawValueForm(a *App, title string, entry app.RawObjectEntry, save func(string) error) *rawValueForm {
	s := &rawValueForm{app: a, title: title, kind: entry.Kind, value: entry.Value, initial: entry.Value, save: save}
	input := huh.NewInput().Key("value").Title(title + "（" + rawKindLabel(entry.Kind) + "）").
		Description("Enter 应用；Esc 也应用并返回").Value(&s.value)
	s.fields = []huh.Field{input}
	s.form = huh.NewForm(huh.NewGroup(input)).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func rawKindLabel(kind string) string {
	switch kind {
	case "string":
		return "文本"
	case "number":
		return "数字"
	case "bool":
		return "true / false"
	default:
		return kind
	}
}

func (s *rawValueForm) Kind() screenKind { return screenForm }
func (s *rawValueForm) Footer() string {
	if s.kind == "bool" {
		return footerText(keyProtocols, keyBack)
	}
	return footerForm
}

func (s *rawValueForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == keyEnter && enterOnLastField(s.form, s.fields, key) {
			if s.commit() {
				s.app.pop()
			}
			return s, nil
		}
		if key.String() == keyProtocols && s.kind == "bool" {
			choices := []valueChoice{{value: "true"}, {value: "false"}}
			s.app.push(newValuePicker(s.app, s.title, choices, s.value, func(value string) {
				s.value = value
				syncFocusedInput(s.form, "value", &s.value)
			}))
			return s, nil
		}
		if key.String() == keyBack {
			if s.commit() {
				s.app.pop()
			}
			return s, nil
		}
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	return s, cmd
}

func (s *rawValueForm) commit() bool {
	if s.value == s.initial {
		return true
	}
	if err := s.save(s.value); err != nil {
		s.message = err.Error()
		return false
	}
	return true
}

func (s *rawValueForm) View(width int) string {
	view := s.form.View()
	if s.message != "" {
		view += "\n" + errStyle.Render(s.message)
	}
	return view
}

// rawObjectAddScreen 新增一个顶层键；值按 JSON 字面量解析，支持任意类型。
type rawObjectAddScreen struct {
	app         *App
	title       string
	writeTarget func() any
	goName      string
	key         string
	value       string
	form        *huh.Form
	fields      []huh.Field
	onDone      func()
	message     string
}

func newRawObjectAddScreen(a *App, title string, writeTarget func() any, goName string, onDone func()) *rawObjectAddScreen {
	s := &rawObjectAddScreen{app: a, title: title, writeTarget: writeTarget, goName: goName, onDone: onDone}
	keyInput := huh.NewInput().Key("key").Title("键名").Value(&s.key)
	valueInput := huh.NewInput().Key("value").Title(`JSON 值（如 "example.com"、443、true、{}、[]）`).Value(&s.value)
	s.fields = []huh.Field{keyInput, valueInput}
	s.form = huh.NewForm(huh.NewGroup(keyInput, valueInput).Title(title + " · 新增键")).
		WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *rawObjectAddScreen) Kind() screenKind { return screenForm }
func (s *rawObjectAddScreen) Footer() string   { return footerForm }

func (s *rawObjectAddScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == keyEnter && enterOnLastField(s.form, s.fields, key) {
			if s.commit() {
				s.app.pop()
			}
			return s, nil
		}
		if key.String() == keyBack {
			if s.commit() {
				s.app.pop()
			}
			return s, nil
		}
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	return s, cmd
}

func (s *rawObjectAddScreen) commit() bool {
	if strings.TrimSpace(s.key) == "" && strings.TrimSpace(s.value) == "" {
		return true // 未填写任何内容时按 Esc 直接取消
	}
	if strings.TrimSpace(s.key) == "" {
		s.message = "键名不能为空"
		return false
	}
	if strings.TrimSpace(s.value) == "" {
		s.message = "JSON 值不能为空"
		return false
	}
	if err := s.app.session.AddRawObjectEntry(s.writeTarget(), s.goName, s.key, s.value); err != nil {
		s.message = err.Error()
		return false
	}
	if s.onDone != nil {
		s.onDone()
	}
	return true
}

func (s *rawObjectAddScreen) View(width int) string {
	view := s.form.View()
	if s.message != "" {
		view += "\n" + errStyle.Render(s.message)
	}
	return view
}
