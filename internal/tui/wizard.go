package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/domain"
)

// wizardScreen 按使用场景引导生成入站或出站；产物走与手工编辑相同的条目结构，
// 生成后直接进入协议表单，可继续调整任意字段（CB-19）。
type wizardScreen struct {
	app       *App
	kind      domain.ProtocolKind
	cursor    int
	scenarios []wizardScenario
}

type wizardScenario struct {
	title       string
	protocol    string
	settings    string
	listen      string
	port        string
	description string
}

func inboundScenarios() []wizardScenario {
	return []wizardScenario{
		{"SOCKS 代理入站", "socks", `{"auth":"noauth","udp":true}`, "127.0.0.1", "1080", "本机 SOCKS5 代理，无认证、允许 UDP"},
		{"HTTP 代理入站", "http", `{}`, "127.0.0.1", "1081", "本机 HTTP 代理，无认证"},
		{"VLESS 入站", "vless", `{"decryption":"none","clients":[]}`, "0.0.0.0", "443", "VLESS 入站；生成后在条目列表添加客户端"},
		{"VMess 入站", "vmess", `{"clients":[{"id":"00000000-0000-0000-0000-000000000000"}]}`, "0.0.0.0", "443", "VMess 入站；生成后替换客户端 UUID 并配置传输与 TLS"},
		{"Trojan 入站", "trojan", `{"clients":[{"password":"CHANGE_ME"}]}`, "0.0.0.0", "443", "Trojan 入站；生成后替换密码，并用 Ctrl+T 配置证书"},
		{"Shadowsocks 入站", "shadowsocks", `{"method":"chacha20-ietf-poly1305","password":"CHANGE_ME"}`, "0.0.0.0", "8388", "Shadowsocks 入站；生成后替换密码"},
		{"端口转发", "dokodemo-door", `{"address":"127.0.0.1","port":80,"network":"tcp,udp"}`, "0.0.0.0", "8080", "把本机端口转发到目标地址"},
	}
}

func outboundScenarios() []wizardScenario {
	return []wizardScenario{
		{"直连出站", "freedom", `{}`, "", "", "直接连接目标地址，使用默认出站"},
		{"VLESS 出站", "vless", `{"address":"example.com","port":443,"id":"","encryption":"none","flow":""}`, "", "", "连接 VLESS 服务端；生成后填写服务器地址与 UUID"},
		{"SOCKS 代理出站", "socks", `{"address":"127.0.0.1","port":1080,"version":"5"}`, "", "", "通过上游 SOCKS5 代理连接"},
		{"VMess 出站", "vmess", `{"address":"example.com","port":443,"id":"00000000-0000-0000-0000-000000000000"}`, "", "", "连接 VMess 服务端；生成后替换地址与 UUID"},
		{"Trojan 出站", "trojan", `{"address":"example.com","port":443,"password":"CHANGE_ME"}`, "", "", "连接 Trojan 服务端；生成后替换地址与密码"},
		{"Shadowsocks 出站", "shadowsocks", `{"address":"example.com","port":8388,"method":"chacha20-ietf-poly1305","password":"CHANGE_ME"}`, "", "", "连接 Shadowsocks 服务端；生成后替换地址与密码"},
		{"黑洞出站", "blackhole", `{"response":"none"}`, "", "", "丢弃所有流量"},
	}
}

func newWizardScreen(a *App, kind domain.ProtocolKind) *wizardScreen {
	s := &wizardScreen{app: a, kind: kind}
	if kind == domain.ProtocolInbound {
		s.scenarios = inboundScenarios()
	} else {
		s.scenarios = outboundScenarios()
	}
	return s
}

func (s *wizardScreen) Kind() screenKind { return screenConfirm }
func (s *wizardScreen) Footer() string   { return "↑↓/j k 选择  Enter 生成并编辑  Esc 取消" }

func (s *wizardScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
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
		if s.cursor < len(s.scenarios)-1 {
			s.cursor++
		}
	case keyBack:
		s.app.pop()
	case keyEnter:
		s.generate()
	}
	return s, nil
}

func (s *wizardScreen) generate() {
	scenario := s.scenarios[s.cursor]
	session := s.app.session
	if session == nil {
		s.app.message = "没有可编辑的配置"
		return
	}
	var index int
	var rollback func()
	if s.kind == domain.ProtocolInbound {
		index = len(session.Working.Inbounds)
		session.Working.Inbounds = append(session.Working.Inbounds, &domain.Inbound{Protocol: scenario.protocol})
		rollback = func() { session.Working.Inbounds = session.Working.Inbounds[:index] }
		if scenario.listen != "" {
			session.Working.Inbounds[index].Listen.Set(scenario.listen)
		}
		if scenario.port != "" {
			setProtocolPort(session.Working.Inbounds[index], scenario.port)
		}
	} else {
		index = len(session.Working.Outbounds)
		session.Working.Outbounds = append(session.Working.Outbounds, &domain.Outbound{Protocol: scenario.protocol})
		rollback = func() { session.Working.Outbounds = session.Working.Outbounds[:index] }
	}
	if err := session.SetProtocolSettingsJSON(s.kind, index, scenario.settings); err != nil {
		rollback()
		s.app.message = "向导生成失败：" + err.Error()
		return
	}
	session.MarkDirty()
	s.app.pop()
	if s.kind == domain.ProtocolInbound {
		session.SnapshotInbound(index)
		s.app.push(newInboundForm(s.app, index))
	} else {
		session.SnapshotOutbound(index)
		s.app.push(&protocolForm{app: s.app, kind: domain.ProtocolOutbound, index: index,
			values: map[string]*string{}, initial: map[string]string{}})
		s.app.stack[len(s.app.stack)-1].(*protocolForm).rebuild()
	}
	s.app.message = "已按场景生成条目；可继续编辑所有字段"
}

func (s *wizardScreen) View(width int) string {
	var b strings.Builder
	kind := "入站"
	if s.kind == domain.ProtocolOutbound {
		kind = "出站"
	}
	b.WriteString(titleStyle.Render(kind+"配置向导") + "\n\n")
	for i, scenario := range s.scenarios {
		marker := "  "
		if i == s.cursor {
			marker = "› "
		}
		b.WriteString(marker + scenario.title + "\n  " + hintStyle.Render(scenario.description) + "\n")
	}
	return b.String()
}
