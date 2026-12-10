package app

import (
	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

// ProtocolDefault 返回该方向、该协议新建条目时使用的默认 settings JSONC。
// 与 tui 向导场景同源，由 TestWizardSettingsMatchProtocolDefaults 守护，避免两处漂移。
func ProtocolDefault(kind domain.ProtocolKind, protocol string) (string, bool) {
	if kind == domain.ProtocolInbound {
		switch protocol {
		case "socks", "mixed":
			return `{"auth":"noauth","udp":true}`, true
		case "http":
			return `{}`, true
		case "vless":
			return `{"decryption":"none","clients":[]}`, true
		case "vmess":
			return `{"clients":[{"id":"00000000-0000-0000-0000-000000000000"}]}`, true
		case "trojan":
			return `{"clients":[{"password":"CHANGE_ME"}]}`, true
		case "shadowsocks":
			return `{"method":"chacha20-ietf-poly1305","password":"CHANGE_ME"}`, true
		case "dokodemo-door", "tunnel":
			return `{"address":"127.0.0.1","port":80,"network":"tcp,udp"}`, true
		}
		return "", false
	}
	switch protocol {
	case "freedom", "direct":
		return `{}`, true
	case "vless":
		return `{"address":"example.com","port":443,"id":"","encryption":"none","flow":""}`, true
	case "socks":
		return `{"address":"127.0.0.1","port":1080,"version":"5"}`, true
	case "http":
		return `{"address":"example.com","port":80}`, true
	case "vmess":
		return `{"address":"example.com","port":443,"id":"00000000-0000-0000-0000-000000000000"}`, true
	case "trojan":
		return `{"address":"example.com","port":443,"password":"CHANGE_ME"}`, true
	case "shadowsocks":
		return `{"address":"example.com","port":8388,"method":"chacha20-ietf-poly1305","password":"CHANGE_ME"}`, true
	case "blackhole", "block":
		return `{"response":"none"}`, true
	}
	return "", false
}

// ProtocolSettingsEmpty 判定条目是否仍是可安全套用默认模板的空白新条目。
func (s *Session) ProtocolSettingsEmpty(kind domain.ProtocolKind, index int) bool {
	if kind == domain.ProtocolInbound {
		if index < 0 || index >= len(s.Working.Inbounds) {
			return false
		}
		settings := s.Working.Inbounds[index].Settings
		if settings == nil || settings.Raw == nil {
			return true
		}
		obj, ok := settings.Raw.(*jsonx.Object)
		return ok && len(obj.Keys) == 0
	}
	if index < 0 || index >= len(s.Working.Outbounds) {
		return false
	}
	settings := s.Working.Outbounds[index].Settings
	if settings == nil || settings.Raw == nil {
		return true
	}
	obj, ok := settings.Raw.(*jsonx.Object)
	return ok && len(obj.Keys) == 0
}

// ApplyProtocolDefault 切换协议；只有空白条目的 settings 会被默认模板填充。
// 已有 Raw 一律原样保留，避免选协议覆盖用户配置。
func (s *Session) ApplyProtocolDefault(kind domain.ProtocolKind, index int, protocol, settingsJSON string) error {
	empty := s.ProtocolSettingsEmpty(kind, index)
	if kind == domain.ProtocolInbound {
		s.ChangeInboundProtocol(index, protocol)
	} else {
		s.ChangeOutboundProtocol(index, protocol)
	}
	if empty {
		return s.SetProtocolSettingsJSON(kind, index, settingsJSON)
	}
	return nil
}
