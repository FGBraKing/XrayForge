package app

import (
	"embed"
	"fmt"
)

// blankTemplateID 表示配置库 n 的空白配置分支，不是一份官方示例模板。
const blankTemplateID = ""

// ConfigTemplate 是 TUI 可见的内置模板视图；File 与 Source 供出处守护使用。
type ConfigTemplate struct {
	ID          string
	Name        string
	Description string
	File        string
	Source      string
}

//go:embed templates/*.jsonc
var templateFiles embed.FS

// templateSourceBase 是模板出处的唯一前缀；不写本地路径，也不写 commit。
const templateSourceBase = "https://github.com/XTLS/Xray-examples/blob/main/"

// templateDeclarations 是模板元数据的唯一事实来源；每次返回新切片，避免包级可变状态。
func templateDeclarations() []ConfigTemplate {
	return []ConfigTemplate{
		{ID: "socks5-tls-client", Name: "SOCKS5 over TLS 客户端", Description: "本机 SOCKS/HTTP 入站 + 上游 SOCKS5 over TLS；替换地址与用户名密码", File: "socks5-tls-client.jsonc", Source: templateSourceBase + "Socks5-TLS/config_client.jsonc"},
		{ID: "vmess-tcp-client", Name: "VMess over TCP 客户端", Description: "本机 SOCKS/HTTP 入站 + VMess over TCP；替换 UUID 与服务器地址", File: "vmess-tcp-client.jsonc", Source: templateSourceBase + "VMess-TCP/config_client.jsonc"},
		{ID: "vmess-ws-tls-client", Name: "VMess over WebSocket + TLS 客户端", Description: "VMess + WebSocket + TLS；替换 UUID、地址与 TLS serverName", File: "vmess-ws-tls-client.jsonc", Source: templateSourceBase + "VMess-Websocket-TLS/config_client.jsonc"},
		{ID: "vless-tcp-client", Name: "VLESS over TCP 客户端", Description: "本机 SOCKS/HTTP 入站 + VLESS over TCP；替换地址与 UUID（无 TLS 时本机地址仅作占位）", File: "vless-tcp-client.jsonc", Source: templateSourceBase + "VLESS-TCP/config_client.jsonc"},
		{ID: "vless-tls-client", Name: "VLESS over TLS 客户端", Description: "本机 SOCKS/HTTP 入站 + VLESS over TLS；替换 UUID、地址与 serverName", File: "vless-tls-client.jsonc", Source: templateSourceBase + "VLESS-TCP-TLS/config_client.jsonc"},
		{ID: "vless-ws-tls-client", Name: "VLESS over WebSocket + TLS 客户端", Description: "VLESS + WebSocket + TLS；替换 UUID、地址、serverName 与 path", File: "vless-ws-tls-client.jsonc", Source: templateSourceBase + "VLESS-TCP-TLS-WS/config_client_ws_tls.jsonc"},
		{ID: "vless-reality-client", Name: "VLESS + REALITY 客户端", Description: "VLESS + REALITY；替换 UUID、地址、公钥与 serverName", File: "vless-reality-client.jsonc", Source: templateSourceBase + "VLESS-TCP-REALITY (without being stolen)/config_client.jsonc"},
		{ID: "vless-vision-reality-client", Name: "VLESS + XTLS Vision + REALITY 客户端", Description: "VLESS + Vision 流控 + REALITY；替换 UUID、地址、公钥与 serverName", File: "vless-vision-reality-client.jsonc", Source: templateSourceBase + "VLESS-TCP-XTLS-Vision-REALITY/config_client.jsonc"},
		{ID: "vless-xhttp-reality-client", Name: "VLESS + XHTTP + REALITY 客户端", Description: "VLESS + XHTTP + REALITY（趋势场景）；替换 UUID、地址、path 与公钥", File: "vless-xhttp-reality-client.jsonc", Source: templateSourceBase + "VLESS-XHTTP-Reality/minimal-steal_others/client.jsonc"},
		{ID: "vless-grpc-client", Name: "VLESS over gRPC 客户端", Description: "VLESS + gRPC + TLS；替换 UUID、地址与 serviceName", File: "vless-grpc-client.jsonc", Source: templateSourceBase + "VLESS-GRPC/client.jsonc"},
		{ID: "vless-mkcp-client", Name: "VLESS over mKCP 客户端", Description: "VLESS + mKCP；替换 UUID、地址与 seed（本机地址仅作占位）", File: "vless-mkcp-client.jsonc", Source: templateSourceBase + "VLESS-mKCPSeed/config_client.jsonc"},
		{ID: "trojan-tls-client", Name: "Trojan over TLS 客户端", Description: "本机 SOCKS 入站 + Trojan over TLS；替换密码与服务器地址", File: "trojan-tls-client.jsonc", Source: templateSourceBase + "Trojan-TCP-TLS (minimal)/config_client.jsonc"},
		{ID: "trojan-grpc-client", Name: "Trojan over gRPC 客户端", Description: "Trojan + gRPC + TLS；替换密码、地址与 serviceName", File: "trojan-grpc-client.jsonc", Source: templateSourceBase + "Trojan-gRPC-Caddy2／Nginx/client.jsonc"},
		{ID: "shadowsocks-tcp-client", Name: "Shadowsocks over TCP 客户端", Description: "本机 SOCKS/HTTP 入站 + Shadowsocks；替换密码与服务器地址", File: "shadowsocks-tcp-client.jsonc", Source: templateSourceBase + "Shadowsocks-TCP/client.jsonc"},
		{ID: "socks5-tls-server", Name: "SOCKS5 over TLS 服务端", Description: "SOCKS5 入站 + TLS；替换用户名密码并配置证书", File: "socks5-tls-server.jsonc", Source: templateSourceBase + "Socks5-TLS/config_server.jsonc"},
		{ID: "vmess-tcp-server", Name: "VMess over TCP 服务端", Description: "VMess 入站 + freedom 出站；替换客户端 UUID", File: "vmess-tcp-server.jsonc", Source: templateSourceBase + "VMess-TCP/config_server.jsonc"},
		{ID: "vmess-ws-tls-server", Name: "VMess over WebSocket + TLS 服务端", Description: "VMess + WebSocket + TLS；替换客户端 UUID、path 并配置证书", File: "vmess-ws-tls-server.jsonc", Source: templateSourceBase + "VMess-Websocket-TLS/config_server.jsonc"},
		{ID: "vless-tcp-server", Name: "VLESS over TCP 服务端", Description: "VLESS 入站 + freedom 出站；替换客户端 UUID", File: "vless-tcp-server.jsonc", Source: templateSourceBase + "VLESS-TCP/config_server.jsonc"},
		{ID: "vless-tls-server", Name: "VLESS over TLS 服务端", Description: "VLESS + TLS + fallbacks；替换客户端 UUID 并配置证书", File: "vless-tls-server.jsonc", Source: templateSourceBase + "VLESS-TCP-TLS/config_server.jsonc"},
		{ID: "vless-ws-tls-server", Name: "VLESS over WebSocket + TLS 服务端", Description: "VLESS + WebSocket + TLS；替换客户端 UUID、path 并配置证书", File: "vless-ws-tls-server.jsonc", Source: templateSourceBase + "VLESS-TCP-TLS-WS/config_server.jsonc"},
		{ID: "vless-reality-server", Name: "VLESS + REALITY 服务端", Description: "VLESS + REALITY；替换 UUID、私钥、serverNames 与 dest", File: "vless-reality-server.jsonc", Source: templateSourceBase + "VLESS-TCP-REALITY (without being stolen)/config_server.jsonc"},
		{ID: "vless-vision-reality-server", Name: "VLESS + XTLS Vision + REALITY 服务端", Description: "VLESS + Vision 流控 + REALITY；替换 UUID、私钥、serverNames 与 dest", File: "vless-vision-reality-server.jsonc", Source: templateSourceBase + "VLESS-TCP-XTLS-Vision-REALITY/config_server.jsonc"},
		{ID: "vless-xhttp-reality-server", Name: "VLESS + XHTTP + REALITY 服务端", Description: "VLESS + XHTTP + REALITY（趋势场景）；替换 UUID、私钥、path 与 dest", File: "vless-xhttp-reality-server.jsonc", Source: templateSourceBase + "VLESS-XHTTP-Reality/minimal-steal_others/server.jsonc"},
		{ID: "vless-grpc-server", Name: "VLESS over gRPC 服务端", Description: "VLESS + gRPC + TLS；替换 UUID、serviceName 并配置证书", File: "vless-grpc-server.jsonc", Source: templateSourceBase + "VLESS-GRPC/server.jsonc"},
		{ID: "vless-mkcp-server", Name: "VLESS over mKCP 服务端", Description: "VLESS + mKCP；替换客户端 UUID 与 seed", File: "vless-mkcp-server.jsonc", Source: templateSourceBase + "VLESS-mKCPSeed/config_server.jsonc"},
		{ID: "trojan-tls-server", Name: "Trojan over TLS 服务端", Description: "Trojan 入站 + TLS；替换密码并配置证书", File: "trojan-tls-server.jsonc", Source: templateSourceBase + "Trojan-TCP-TLS (minimal)/config_server.jsonc"},
		{ID: "trojan-grpc-server", Name: "Trojan over gRPC 服务端", Description: "Trojan + gRPC + TLS；替换密码、serviceName 并配置证书", File: "trojan-grpc-server.jsonc", Source: templateSourceBase + "Trojan-gRPC-Caddy2／Nginx/server.jsonc"},
		{ID: "shadowsocks-tcp-server", Name: "Shadowsocks over TCP 服务端", Description: "Shadowsocks 入站 + freedom 出站；替换密码", File: "shadowsocks-tcp-server.jsonc", Source: templateSourceBase + "Shadowsocks-TCP/server.jsonc"},
	}
}

// ListTemplates 返回内置模板的副本，调用方修改不影响声明表。
func ListTemplates() []ConfigTemplate {
	return append([]ConfigTemplate(nil), templateDeclarations()...)
}

// ListTemplates 是 ConfigServiceView 所需的模板列表入口。
func (s *ConfigService) ListTemplates() []ConfigTemplate { return ListTemplates() }

// TemplateText 返回模板的 JSONC 文本；空白模板返回空骨架。
func TemplateText(id string) ([]byte, error) {
	if id == blankTemplateID {
		return []byte("{\n  \"inbounds\": [],\n  \"outbounds\": []\n}\n"), nil
	}
	for _, tpl := range templateDeclarations() {
		if tpl.ID == id {
			text, err := templateFiles.ReadFile("templates/" + tpl.File)
			if err != nil {
				return nil, &UserError{Path: "配置模板", Cause: fmt.Errorf("读取模板 %s 失败: %w", id, err)}
			}
			return text, nil
		}
	}
	return nil, &UserError{Path: "配置模板", Cause: fmt.Errorf("未知模板 %q", id)}
}

// CreateFromTemplate 从空白骨架或内置模板建立会话并落盘；产物与手工配置等价。
func (s *ConfigService) CreateFromTemplate(name, templateID string) (*Session, error) {
	text, err := TemplateText(templateID)
	if err != nil {
		return nil, err
	}
	cfg, source, err := s.Parse(text)
	if err != nil {
		return nil, err
	}
	id, _, err := s.store.Create(name, text)
	if err != nil {
		return nil, &UserError{Path: "配置文件", Cause: err}
	}
	session := NewSession(id, cfg, source)
	session.Dirty = false
	return session, nil
}
