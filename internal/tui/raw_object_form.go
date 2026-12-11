package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/domain"
)

// rawObjectScreen 把 Raw 子对象按路径展开为结构化字段。
// path 为空时是 streamSettings 的子对象根；进入对象/数组后追加路径段。
type rawObjectScreen struct {
	app         *App
	title       string
	goName      string
	path        []app.RawPathStep
	pathLabels  []string
	readTarget  func() any
	writeTarget func() any
	cursor      int
	entries     []app.RawObjectEntry
	message     string
}

func newRawObjectScreen(a *App, title string, readTarget, writeTarget func() any, goName string) *rawObjectScreen {
	s := &rawObjectScreen{app: a, title: title, goName: goName, readTarget: readTarget, writeTarget: writeTarget}
	s.reload()
	return s
}

func (s *rawObjectScreen) Kind() screenKind { return screenRawObject }
func (s *rawObjectScreen) Footer() string {
	base := "↑/↓ 移动  Enter 进入/编辑  n 新增  d 删除  e JSON  Esc 返回"
	if len(s.path) > 0 {
		base += "  h 上级"
	}
	if hidden := s.hiddenUnknownCount(); hidden > 0 {
		base += fmt.Sprintf("  %d 个未登记键可编辑", hidden)
	}
	return base
}

// hiddenUnknownCount 统计当前节点未在声明表中登记的键，避免用户误以为字段丢失。
func (s *rawObjectScreen) hiddenUnknownCount() int {
	spec, ok := s.currentSpec()
	if !ok {
		return 0
	}
	count := 0
	for _, entry := range s.entries {
		if entry.Key == "" {
			continue
		}
		found := false
		for _, field := range spec.Fields {
			if field.Name == entry.Key {
				found = true
				break
			}
		}
		if !found {
			count++
		}
	}
	return count
}

func (s *rawObjectScreen) nodeTitle() string {
	if len(s.pathLabels) == 0 {
		return s.title
	}
	return s.title + "." + strings.Join(s.pathLabels, ".")
}

func (s *rawObjectScreen) reload() {
	entries, err := s.app.session.RawNodeEntries(s.readTarget(), s.goName, s.path)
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
	s.cursor = max(0, min(s.cursor, len(s.entries)-1))
}

func (s *rawObjectScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch key.String() {
	case keyBack, "h":
		if len(s.path) > 0 && key.String() != keyBack {
			s.leaveNode()
			return s, nil
		}
		if len(s.path) > 0 && key.String() == keyBack {
			s.leaveNode()
			return s, nil
		}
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
		s.activateCurrent()
	case "n":
		kind, _ := s.app.session.RawNodeKind(s.readTarget(), s.goName, s.path)
		add := newRawObjectAddScreen(s.app, s.nodeTitle(), s.writeTarget, s.goName,
			appendPath(nil, s.path...), kind == "array", s.reload)
		add.validate = s.validateNewKey
		s.app.push(add)
	case "d":
		s.deleteCurrent()
	case "e", keyJSON:
		s.openJSON()
	}
	return s, nil
}

func appendPath(base []app.RawPathStep, steps ...app.RawPathStep) []app.RawPathStep {
	out := make([]app.RawPathStep, 0, len(base)+len(steps))
	out = append(out, base...)
	return append(out, steps...)
}

func (s *rawObjectScreen) leaveNode() {
	s.path = s.path[:len(s.path)-1]
	s.pathLabels = s.pathLabels[:len(s.pathLabels)-1]
	s.cursor = 0
	s.reload()
}

// validateNewKey 校验新增键是否与当前节点中已存在的键互斥。
// 互斥只阻止新增冲突值，不删除任何已有数据。
func (s *rawObjectScreen) validateNewKey(key string) error {
	if key == "" {
		return nil
	}
	spec, ok := s.currentSpec()
	if !ok {
		return nil
	}
	present := make(map[string]bool, len(s.entries))
	for _, item := range s.entries {
		if item.Key != "" {
			present[item.Key] = true
		}
	}
	other, conflict := domain.FindRawExclusive(spec, key, present)
	if !conflict {
		return nil
	}
	return fmt.Errorf("%s 与已存在的 %s 互斥；请先删除或修改 %s", key, other, other)
}

// exclusiveConflict 判断待写入的键是否与当前节点中已存在的键互斥。
// 互斥关系取自声明表；已存在的值不会被自动删除，只阻止新增冲突值。
func (s *rawObjectScreen) exclusiveConflict(entry app.RawObjectEntry) (string, bool) {
	if entry.Key == "" {
		return "", false
	}
	spec, ok := s.currentSpec()
	if !ok {
		return "", false
	}
	present := make(map[string]bool, len(s.entries))
	for _, item := range s.entries {
		if item.Key != "" && item.Key != entry.Key {
			present[item.Key] = true
		}
	}
	return domain.FindRawExclusive(spec, entry.Key, present)
}

// conflictingPeer 返回与 entry 互斥且同时存在的另一个键。
// 只有两键并存才算冲突：只有 serverNames 而没有 serverName 时并不冲突。
func (s *rawObjectScreen) conflictingPeer(entry app.RawObjectEntry) (string, bool) {
	if entry.Key == "" {
		return "", false
	}
	spec, ok := s.currentSpec()
	if !ok {
		return "", false
	}
	present := make(map[string]bool, len(s.entries))
	for _, item := range s.entries {
		if item.Key != "" {
			present[item.Key] = true
		}
	}
	peer, conflict := domain.FindRawExclusive(spec, entry.Key, present)
	if !conflict {
		return "", false
	}
	// FindRawExclusive 会排除自身；确认对方确实也在列表中。
	if !present[peer] {
		return "", false
	}
	return peer, true
}

// currentSpec 返回当前节点所属对象的字段声明；数组元素继承父键声明。
func (s *rawObjectScreen) currentSpec() (domain.RawObjectSpec, bool) {
	labels := make([]string, 0, len(s.pathLabels))
	for _, label := range s.pathLabels {
		if strings.HasPrefix(label, "[") {
			continue // 数组下标不是字段名，声明继承最近的对象字段
		}
		labels = append(labels, stripArrayLabel(label))
	}
	if len(labels) == 0 {
		return domain.RawObjectSpecForGoName(s.goName)
	}
	return domain.RawNestedObjectSpec(s.goName, labels)
}

func stripArrayLabel(label string) string {
	if i := strings.IndexByte(label, '['); i > 0 {
		return label[:i]
	}
	return label
}

func (s *rawObjectScreen) fieldSpec(entry app.RawObjectEntry) (domain.RawFieldSpec, bool) {
	key := entry.Key
	if key == "" {
		// 数组元素沿用最近的父字段声明；字符串数组的元素仍是 string。
		if parent, ok := s.nearestParentFieldSpec(); ok && parent.Kind == domain.RawFieldArray {
			return domain.RawFieldSpec{Name: "item", Kind: domain.RawFieldText, Secret: parent.Secret}, true
		}
		return domain.RawFieldSpec{}, false
	}
	spec, ok := s.currentSpec()
	if !ok {
		return domain.RawFieldSpec{}, false
	}
	for _, field := range spec.Fields {
		if field.Name == key {
			return field, true
		}
	}
	return domain.RawFieldSpec{}, false
}

// nearestParentFieldSpec 在嵌套声明中查找最近的具名字段。
// 证书等对象数组的元素已经进入嵌套 spec，需要按路径逐级解析，不能只查根 spec。
func (s *rawObjectScreen) nearestParentFieldSpec() (domain.RawFieldSpec, bool) {
	labels := make([]string, 0, len(s.pathLabels))
	for _, label := range s.pathLabels {
		if strings.HasPrefix(label, "[") {
			continue
		}
		labels = append(labels, stripArrayLabel(label))
	}
	if len(labels) == 0 {
		return domain.RawFieldSpec{}, false
	}
	parentKey := labels[len(labels)-1]
	if len(labels) == 1 {
		return domain.RawFieldSpecForKey(s.goName, parentKey)
	}
	parent, ok := domain.RawNestedObjectSpec(s.goName, labels[:len(labels)-1])
	if !ok {
		return domain.RawFieldSpec{}, false
	}
	for _, field := range parent.Fields {
		if field.Name == parentKey {
			return field, true
		}
	}
	return domain.RawFieldSpec{}, false
}

func (s *rawObjectScreen) activateCurrent() {
	if len(s.entries) == 0 {
		s.app.message = "当前节点为空；按 n 新增，或按 e 编辑完整 JSON"
		return
	}
	entry := s.entries[s.cursor]
	path := appendPath(nil, s.path...)
	label := entry.Key
	step := app.RawKey(entry.Key)
	if entry.Key == "" {
		label = fmt.Sprintf("[%d]", entry.Index)
		step = app.RawIndex(entry.Index)
	}
	entryPath := appendPath(path, step)

	if entry.Kind == "object" || entry.Kind == "array" {
		s.path = entryPath
		s.pathLabels = append(s.pathLabels, label)
		s.cursor = 0
		s.reload()
		return
	}

	spec, known := s.fieldSpec(entry)
	title := s.nodeTitle() + "." + label
	if entry.Kind == "null" {
		s.openEntryJSON(entry, entryPath, title)
		return
	}
	if known && len(spec.Enum) > 0 {
		choices := make([]valueChoice, 0, len(spec.Enum))
		for _, value := range spec.Enum {
			choices = append(choices, valueChoice{value: value, enabled: true})
		}
		s.app.push(newValuePicker(s.app, title, choices, entry.Value, func(value string) {
			if err := s.app.session.SetRawNodeEntry(s.writeTarget(), s.goName, path, entry, value); err != nil {
				s.app.message = err.Error()
				return
			}
			s.reload()
		}))
		return
	}
	if entry.Kind == "string" || entry.Kind == "number" || entry.Kind == "bool" {
		secret := known && spec.Secret
		description := ""
		rule := domain.ValueRule{}
		if known {
			description = spec.Description
			rule = spec.Rule()
		}
		// 互斥键已存在时拒绝写入，界面提示冲突且不静默删除已有值。
		if other, conflict := s.exclusiveConflict(entry); conflict {
			s.app.message = fmt.Sprintf("%s 与已存在的 %s 互斥；请先删除或修改 %s",
				entry.Key, other, other)
			return
		}
		s.app.push(newRawValueForm(s.app, title, entry, secret, description, rule, func(value string) error {
			if err := s.app.session.SetRawNodeEntry(s.writeTarget(), s.goName, path, entry, value); err != nil {
				return err
			}
			s.reload()
			return nil
		}))
		return
	}
	s.openEntryJSON(entry, entryPath, title)
}

func (s *rawObjectScreen) openEntryJSON(entry app.RawObjectEntry, path []app.RawPathStep, title string) {
	s.app.push(newJSONEditScreen(s.app, title, entry.Value, func(raw string) error {
		if err := s.app.session.SetRawNodeEntryJSON(s.writeTarget(), s.goName, s.path, entry, raw); err != nil {
			return err
		}
		s.reload()
		return nil
	}))
}

func (s *rawObjectScreen) deleteCurrent() {
	if len(s.entries) == 0 {
		return
	}
	entry := s.entries[s.cursor]
	label := entry.Key
	if label == "" {
		label = fmt.Sprintf("[%d]", entry.Index)
	}
	s.app.pushConfirmWith(confirmDeleteRawKey, "", s.nodeTitle()+"."+label, func() error {
		err := s.app.session.DeleteRawNodeEntry(s.writeTarget(), s.goName, s.path, entry)
		s.reload()
		return err
	})
}

func (s *rawObjectScreen) openJSON() {
	raw, err := s.app.session.RawNodeJSON(s.readTarget(), s.goName, s.path)
	if err != nil {
		s.message = err.Error()
		return
	}
	if strings.TrimSpace(raw) == "" {
		raw = "{}"
	}
	s.app.push(newJSONEditScreen(s.app, s.nodeTitle(), raw, func(text string) error {
		if err := s.app.session.SetRawNodeJSON(s.writeTarget(), s.goName, s.path, text); err != nil {
			return err
		}
		s.reload()
		return nil
	}))
}

func (s *rawObjectScreen) View(width int) string {
	var b strings.Builder
	spec, specOK := s.currentSpec()
	summary := fmt.Sprintf("%d 项", len(s.entries))
	if specOK && len(s.pathLabels) == 0 && spec.Source != "" {
		summary += " · 字段已核实"
	}
	fmt.Fprintf(&b, "%s  %s\n\n", titleStyle.Render(s.nodeTitle()), hintStyle.Render(summary))
	if len(s.entries) == 0 {
		b.WriteString(hintStyle.Render("（空节点）按 n 新增，或按 e 编辑完整 JSON") + "\n")
		return b.String()
	}
	start, end := listWindow(s.cursor, len(s.entries), s.app.listLimit())
	for i := start; i < end; i++ {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		entry := s.entries[i]
		name := entry.Key
		if name == "" {
			name = fmt.Sprintf("[%d]", entry.Index)
		}
		kind := entry.Kind
		value := entry.Value
		field, known := s.fieldSpec(entry)
		if known && len(field.Enum) > 0 {
			kind = "choice"
		}
		if known && field.Secret && value != "" {
			value = "********"
		} else if entry.Kind == "object" || entry.Kind == "array" {
			value = compactJSON(value)
		} else {
			value = compactText(value)
		}
		line := marker + sectionColumn(name, 28) + sectionColumn(kind, 8) + value
		// 互斥冲突在行内标注：冲突项不删除，只提示并阻止再写入冲突值。
		if other, conflict := s.conflictingPeer(entry); conflict {
			line = marker + sectionColumn(name, 28) + sectionColumn("⚠ 冲突", 8) +
				warnStyle.Render("与 "+other+" 互斥") + " " + value
		}
		b.WriteString(line + "\n")
		if i == s.cursor && known && field.Description != "" {
			b.WriteString("    " + hintStyle.Render(field.Description) + "\n")
		} else if i == s.cursor && !known && entry.Key != "" && len(s.pathLabels) == 0 {
			b.WriteString("    " + hintStyle.Render("未登记的键：原样保留，不提供语义校验") + "\n")
		}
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

// rawValueForm 编辑 Raw 节点里的 string / number / bool 标量值。
type rawValueForm struct {
	app         *App
	title       string
	kind        string
	value       string
	initial     string
	secret      bool
	description string
	// rule 是该键的值规则；写入前据此校验，非法值当场拒绝且不写回。
	rule    domain.ValueRule
	save    func(string) error
	form    *huh.Form
	fields  []huh.Field
	message string
}

func newRawValueForm(a *App, title string, entry app.RawObjectEntry, secret bool, description string, rule domain.ValueRule, save func(string) error) *rawValueForm {
	s := &rawValueForm{app: a, title: title, kind: entry.Kind, value: entry.Value, initial: entry.Value,
		secret: secret, description: description, rule: rule, save: save}
	input := huh.NewInput().Key("value").Title(title + "（" + rawKindLabel(entry.Kind) + "）").
		Description(description + "  Enter 应用；Esc 也应用并返回").Value(&s.value)
	if secret {
		input = input.EchoMode(huh.EchoModePassword)
	}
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
	if err := domain.ValidateValue(s.title, s.rule, s.value); err != nil {
		s.message = err.Error()
		return false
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

// rawObjectAddScreen 新增一个对象键或数组元素；值按 JSON 字面量解析。
type rawObjectAddScreen struct {
	app         *App
	title       string
	writeTarget func() any
	goName      string
	path        []app.RawPathStep
	array       bool
	key         string
	value       string
	form        *huh.Form
	fields      []huh.Field
	onDone      func()
	message     string
	// validate 在写入前校验新键；返回错误时拒绝写入。
	// 用于互斥键：已存在互斥键时拒绝新增，但不会删除已有值。
	validate func(key string) error
}

func newRawObjectAddScreen(a *App, title string, writeTarget func() any, goName string, path []app.RawPathStep, array bool, onDone func()) *rawObjectAddScreen {
	s := &rawObjectAddScreen{app: a, title: title, writeTarget: writeTarget, goName: goName, path: path, array: array, onDone: onDone}
	valueTitle := `JSON 值（如 "example.com"、443、true、{}、[]）`
	if array {
		valueTitle = `数组元素 JSON（字符串需带双引号）`
	}
	valueInput := huh.NewInput().Key("value").Title(valueTitle).Value(&s.value)
	if array {
		s.fields = []huh.Field{valueInput}
	} else {
		keyInput := huh.NewInput().Key("key").Title("键名").Value(&s.key)
		s.fields = []huh.Field{keyInput, valueInput}
	}
	s.form = huh.NewForm(huh.NewGroup(s.fields...).Title(title + " · 新增")).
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
	if !s.array && strings.TrimSpace(s.key) == "" {
		s.message = "键名不能为空"
		return false
	}
	if strings.TrimSpace(s.value) == "" {
		s.message = "JSON 值不能为空"
		return false
	}
	key := s.key
	if s.array {
		key = ""
	}
	if s.validate != nil {
		if err := s.validate(key); err != nil {
			s.message = err.Error()
			return false
		}
	}
	if err := s.app.session.AddRawNodeEntry(s.writeTarget(), s.goName, s.path, key, s.value); err != nil {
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
