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

// templateDeclarations 是模板元数据的唯一事实来源；每次返回新切片，避免包级可变状态。
func templateDeclarations() []ConfigTemplate {
	return []ConfigTemplate{
		{
			ID:          "vless-tls-client",
			Name:        "VLESS over TLS 客户端（本机代理）",
			Description: "本机 SOCKS/HTTP 入站 + VLESS over TLS 出站；填好 UUID 与服务器地址即可用",
			File:        "vless-tls-client.jsonc",
			Source:      "reference/Xray-examples/VLESS-TCP-TLS/config_client.jsonc",
		},
		{
			ID:          "vmess-tcp-client",
			Name:        "VMess over TCP 客户端（本机代理）",
			Description: "本机 SOCKS/HTTP 入站 + VMess over TCP 出站；填好 UUID 与服务器地址即可用",
			File:        "vmess-tcp-client.jsonc",
			Source:      "reference/Xray-examples/VMess-TCP/config_client.jsonc",
		},
		{
			ID:          "trojan-tls-client",
			Name:        "Trojan over TLS 客户端（本机代理）",
			Description: "本机 SOCKS 入站 + Trojan over TLS 出站；填好密码与服务器地址即可用",
			File:        "trojan-tls-client.jsonc",
			Source:      "reference/Xray-examples/Trojan-TCP-TLS (minimal)/config_client.jsonc",
		},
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
