package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type ruleFieldDef struct {
	name        string
	title       string
	multiline   bool
	json        bool
	suggestions bool
}

func routingRuleFieldDefs() []ruleFieldDef {
	return []ruleFieldDef{
		{name: "ruleTag", title: "规则标签"},
		{name: "outboundTag", title: "目标出站 tag（与 balancerTag 二选一）", suggestions: true},
		{name: "balancerTag", title: "目标负载均衡器 tag（与 outboundTag 二选一）"},
		{name: "domain", title: "域名匹配，每行一个；domain: / geosite: 等前缀照填", multiline: true},
		{name: "domains", title: "domain 的旧别名（仅在确有需要时填写）", multiline: true},
		{name: "ip", title: "IP 匹配，每行一个；geoip: 前缀照填", multiline: true},
		{name: "port", title: "目标端口，如 443 或 8000-8010,8443"},
		{name: "network", title: "网络，每行一个：tcp / udp", multiline: true},
		{name: "sourceIP", title: "来源 IP，每行一个", multiline: true},
		{name: "source", title: "sourceIP 的旧别名", multiline: true},
		{name: "sourcePort", title: "来源端口"},
		{name: "user", title: "用户邮箱，每行一个", multiline: true},
		{name: "vlessRoute", title: "VLESS Route 端口"},
		{name: "inboundTag", title: "入站 tag，每行一个", multiline: true},
		{name: "protocol", title: "协议，每行一个（http/tls/quic 等）", multiline: true},
		{name: "attrs", title: "attrs JSON 对象", json: true},
		{name: "localIP", title: "本地 IP，每行一个", multiline: true},
		{name: "localPort", title: "本地端口"},
		{name: "process", title: "进程名，每行一个", multiline: true},
		{name: "localOS", title: "操作系统，每行一个", multiline: true},
		{name: "webhook", title: "webhook JSON 对象（url/deduplication/headers）", json: true},
	}
}

// routingRuleForm 覆盖 RawFieldRule 的全部字段；未列出的未知键由底层对象原样保留。
type routingRuleForm struct {
	app        *App
	index      int
	values     map[string]*string
	form       *huh.Form
	fields     []huh.Field
	newlyAdded bool
}

func newRoutingRuleForm(a *App, index int) *routingRuleForm {
	s := &routingRuleForm{app: a, index: index, values: map[string]*string{}}
	defs := routingRuleFieldDefs()
	names := make([]string, 0, len(defs))
	for _, def := range defs {
		names = append(names, def.name)
	}
	existing := a.session.RoutingRuleValues(index, names)
	fields := make([]huh.Field, 0, len(defs))
	tags := a.session.OutboundTags()
	for _, def := range defs {
		value := existing[def.name]
		v := value
		if def.multiline || def.json {
			fields = append(fields, multilineText(def.name, def.title, &v, 3))
		} else {
			input := huh.NewInput().Key(def.name).Title(def.title).Value(&v)
			if def.suggestions && len(tags) > 0 {
				input = input.Suggestions(tags)
			}
			fields = append(fields, input)
		}
		s.values[def.name] = &v
	}
	fields = append(fields, huh.NewNote().Title("完整 JSON").
		Description("需要编辑未暴露字段时，从规则列表按 e 打开完整 JSON；脚本语法由 Xray 原生校验检查。"))
	s.fields = fields
	s.form = huh.NewForm(huh.NewGroup(fields...).Title("routing.rules[" + strconv.Itoa(index) + "]")).
		WithShowHelp(false).WithShowErrors(true).WithKeyMap(textNewlineKeyMap())
	_ = s.form.Init()
	return s
}

func (s *routingRuleForm) Kind() screenKind { return screenForm }
func (s *routingRuleForm) Footer() string   { return "Tab 切换字段  Esc 返回（自动应用）" }

func (s *routingRuleForm) Update(msg tea.Msg) (Screen, tea.Cmd) {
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

func (s *routingRuleForm) commit() error {
	values := map[string]string{}
	for name, ptr := range s.values {
		values[name] = *ptr
	}
	if s.newlyAdded && allRoutingTargetsEmpty(values) && allMatchFieldsEmpty(values) {
		s.app.session.DeleteRoutingRule(s.index)
		return nil
	}
	return s.app.session.UpdateRoutingRuleValues(s.index, values)
}

func allRoutingTargetsEmpty(values map[string]string) bool {
	return values["outboundTag"] == "" && values["balancerTag"] == ""
}

func allMatchFieldsEmpty(values map[string]string) bool {
	for name, value := range values {
		if name != "outboundTag" && name != "balancerTag" && value != "" {
			return false
		}
	}
	return true
}

func (s *routingRuleForm) View(width int) string { return s.form.View() }
