package tui

import (
	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/domain"
)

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
