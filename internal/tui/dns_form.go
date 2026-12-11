package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type dnsServerFieldDef struct {
	name      string
	title     string
	multiline bool
}

func dnsServerFieldDefs() []dnsServerFieldDef {
	return []dnsServerFieldDef{
		{name: "id", title: "ID（可选）"},
		{name: "address", title: "DNS 地址（IP、域名、DoH/DoT URL 或 Address 对象 JSON）"},
		{name: "clientIp", title: "客户端 IP（可选）"},
		{name: "port", title: "端口（0 表示使用地址默认端口）"},
		{name: "skipFallback", title: "skipFallback：true / false"},
		{name: "domains", title: "仅用于这些域名，每行一个", multiline: true},
		{name: "expectedIPs", title: "期望 IP / geoip，每行一个", multiline: true},
		{name: "expectIPs", title: "expectIPs（旧别名；expectedIPs 优先）", multiline: true},
		{name: "queryStrategy", title: "查询策略（留空继承顶层）"},
		{name: "tag", title: "DNS 客户端标签（可被 routing.inboundTag 匹配）"},
		{name: "timeoutMs", title: "超时毫秒数（0 表示默认）"},
		{name: "disableCache", title: "disableCache：true / false"},
		{name: "serveStale", title: "serveStale：true / false"},
		{name: "serveExpiredTTL", title: "serveExpiredTTL（秒）"},
		{name: "finalQuery", title: "finalQuery：true / false"},
		{name: "unexpectedIPs", title: "非期望 IP / geoip，每行一个", multiline: true},
	}
}

type dnsServerForm struct {
	app    *App
	index  int
	values map[string]*string
	form   *huh.Form
	fields []huh.Field
}

func newDNSServerForm(a *App, index int) *dnsServerForm {
	s := &dnsServerForm{app: a, index: index, values: map[string]*string{}}
	defs := dnsServerFieldDefs()
	names := make([]string, 0, len(defs))
	for _, def := range defs {
		names = append(names, def.name)
	}
	existing := a.session.DNSServerValues(index, names)
	fields := make([]huh.Field, 0, len(defs))
	for _, def := range defs {
		v := existing[def.name]
		if def.multiline {
			fields = append(fields, multilineText(def.name, def.title, &v, 3))
		} else {
			fields = append(fields, huh.NewInput().Key(def.name).Title(def.title).Value(&v))
		}
		s.values[def.name] = &v
	}
	s.fields = fields
	s.form = huh.NewForm(huh.NewGroup(fields...).Title("dns.servers[" + strconv.Itoa(index) + "]")).
		WithShowHelp(false).WithShowErrors(true).WithKeyMap(textNewlineKeyMap())
	_ = s.form.Init()
	return s
}

func (s *dnsServerForm) Kind() screenKind { return screenForm }
func (s *dnsServerForm) Footer() string   { return "Tab 切换字段  Esc 返回（自动应用）" }

func (s *dnsServerForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if handled, cmd := wrapFormTab(s.form, s.fields, key); handled {
			return s, cmd
		}
		if key.String() == keyEnter && enterOnLastField(s.form, s.fields, key) {
			if err := s.commit(); err != nil {
				s.app.message = err.Error()
				return s, nil
			}
			s.app.pop()
			return s, nil
		}
		if key.String() == keyBack {
			if err := s.commit(); err != nil {
				s.app.message = err.Error()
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

func (s *dnsServerForm) commit() error {
	values := map[string]string{}
	for name, ptr := range s.values {
		values[name] = *ptr
	}
	return s.app.session.UpdateDNSServerValues(s.index, values)
}

func (s *dnsServerForm) View(width int) string { return s.form.View() }
