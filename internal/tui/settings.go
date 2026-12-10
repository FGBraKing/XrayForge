package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type settingsScreen struct {
	app    *App
	form   *huh.Form
	fields []huh.Field
	values map[string]*string
	status string
}

func newSettingsScreen(a *App) *settingsScreen {
	s := &settingsScreen{app: a, values: map[string]*string{}, status: a.xrayStatus}
	view := SettingsView{}
	if a.settings != nil {
		if loaded, err := a.settings.LoadView(); err == nil {
			view = loaded
		} else {
			s.status = err.Error()
		}
		if view.Binary == "" {
			view.Binary = a.settings.SuggestBinary()
			if view.Binary != "" {
				s.status = "检测到 PATH 中的 Xray；Ctrl+S 确认使用"
			}
		}
	}
	fields := []huh.Field{}
	for _, item := range []struct{ key, title, value string }{
		{"binary", "Xray 可执行文件（留空则未配置）", view.Binary},
		{"asset", "geoip/geosite 资产目录", view.AssetDir},
		{"cert", "证书目录（可选）", view.CertDir},
	} {
		v := item.value
		s.values[item.key] = &v
		fields = append(fields, huh.NewInput().Key(item.key).Title(item.title).Value(&v))
	}
	s.fields = fields
	s.form = huh.NewForm(huh.NewGroup(fields...).Title("Xray 集成")).WithShowHelp(false).WithShowErrors(true)
	_ = s.form.Init()
	return s
}

func (s *settingsScreen) Kind() screenKind { return screenSettings }
func (s *settingsScreen) Footer() string   { return "Ctrl+S 保存并探测  Esc 返回" }

// save 供根模型在全局快捷键分发时调用。
func (s *settingsScreen) save() tea.Cmd {
	if s.app.settings == nil {
		return nil
	}
	probe, err := s.app.settings.SaveView(SettingsView{
		Binary: *s.values["binary"], AssetDir: *s.values["asset"], CertDir: *s.values["cert"],
	})
	if err != nil {
		s.status = err.Error()
	} else if probe.Ready {
		s.status = "Xray: 可用 (" + probe.Version + ")"
	} else if probe.State != "" {
		s.status = "Xray: " + probe.State
		if probe.Detail != "" {
			s.status += "（" + probe.Detail + "）"
		}
	} else {
		s.status = "Xray: 不可用（" + probe.Detail + "）"
	}
	s.app.xrayStatus = s.status
	return nil
}

func (s *settingsScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if handled, cmd := wrapFormTab(s.form, s.fields, key); handled {
			return s, cmd
		}
		switch key.String() {
		case keyEnter:
			if enterOnLastField(s.form, s.fields, key) {
				return s, s.save()
			}
		case keyBack:
			s.app.pop()
			return s, nil
		case keySave:
			return s, s.save()
		}
	}
	model, cmd := s.form.Update(msg)
	if updated, ok := model.(*huh.Form); ok {
		s.form = updated
	}
	return s, cmd
}

func (s *settingsScreen) View(width int) string {
	return s.form.View() + "\n" + hintStyle.Render(s.status)
}
