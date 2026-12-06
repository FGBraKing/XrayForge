package domain

// ProtocolKind 区分入站与出站：同一名称在两个方向可能对应不同 settings 结构。
type ProtocolKind uint8

const (
	ProtocolInbound ProtocolKind = iota
	ProtocolOutbound
)

type ProtocolInfo struct {
	Name       string
	SettingsGo string
	Source     string
	Supported  bool
}

// ProtocolInfoFor 返回 26.11.9 loader 中的协议信息。
// 清单出处：infra/conf/xray.go:28-60。Supported 表示首版提供表单。
func ProtocolInfoFor(kind ProtocolKind, name string) (ProtocolInfo, bool) {
	if kind == ProtocolInbound {
		return inboundInfo(name)
	}
	return outboundInfo(name)
}

func inboundInfo(name string) (ProtocolInfo, bool) {
	info := ProtocolInfo{Name: name}
	switch name {
	case "socks":
		info.SettingsGo, info.Source, info.Supported = "SocksServerConfig", "infra/conf/xray.go:34", true
	case "mixed":
		info.SettingsGo, info.Source, info.Supported = "SocksServerConfig", "infra/conf/xray.go:33", true
	case "http":
		info.SettingsGo, info.Source, info.Supported = "HTTPServerConfig", "infra/conf/xray.go:31", true
	case "vless":
		info.SettingsGo, info.Source, info.Supported = "VLessInboundConfig", "infra/conf/xray.go:35", true
	case "trojan":
		info.SettingsGo, info.Source, info.Supported = "TrojanServerConfig", "infra/conf/xray.go:37", true
	case "dokodemo-door":
		info.SettingsGo, info.Source, info.Supported = "DokodemoConfig", "infra/conf/xray.go:30", true
	case "tunnel":
		info.SettingsGo, info.Source, info.Supported = "DokodemoConfig", "infra/conf/xray.go:29", true
	case "vmess":
		info.SettingsGo, info.Source, info.Supported = "VMessInboundConfig", "infra/conf/xray.go:36", true
	case "shadowsocks":
		info.SettingsGo, info.Source, info.Supported = "ShadowsocksServerConfig", "infra/conf/xray.go:32", true
	case "wireguard":
		info.SettingsGo, info.Source = "WireGuardConfig", "infra/conf/xray.go:38"
	case "hysteria":
		info.SettingsGo, info.Source = "HysteriaServerConfig", "infra/conf/xray.go:39"
	case "masque":
		info.SettingsGo, info.Source = "MasqueServerConfig", "infra/conf/xray.go:40"
	case "tun":
		info.SettingsGo, info.Source = "TunConfig", "infra/conf/xray.go:41"
	default:
		return ProtocolInfo{}, false
	}
	return info, true
}

func outboundInfo(name string) (ProtocolInfo, bool) {
	info := ProtocolInfo{Name: name}
	switch name {
	case "freedom":
		info.SettingsGo, info.Source, info.Supported = "FreedomConfig", "infra/conf/xray.go:49", true
	case "direct":
		info.SettingsGo, info.Source, info.Supported = "FreedomConfig", "infra/conf/xray.go:48", true
	case "blackhole":
		info.SettingsGo, info.Source, info.Supported = "BlackholeConfig", "infra/conf/xray.go:46", true
	case "block":
		info.SettingsGo, info.Source, info.Supported = "BlackholeConfig", "infra/conf/xray.go:45", true
	case "socks":
		info.SettingsGo, info.Source, info.Supported = "SocksClientConfig", "infra/conf/xray.go:52", true
	case "http":
		info.SettingsGo, info.Source, info.Supported = "HTTPClientConfig", "infra/conf/xray.go:50", true
	case "vless":
		info.SettingsGo, info.Source, info.Supported = "VLessOutboundConfig", "infra/conf/xray.go:53", true
	case "trojan":
		info.SettingsGo, info.Source, info.Supported = "TrojanClientConfig", "infra/conf/xray.go:55", true
	case "vmess":
		info.SettingsGo, info.Source, info.Supported = "VMessOutboundConfig", "infra/conf/xray.go:54", true
	case "shadowsocks":
		info.SettingsGo, info.Source, info.Supported = "ShadowsocksClientConfig", "infra/conf/xray.go:51", true
	case "loopback":
		info.SettingsGo, info.Source = "LoopbackConfig", "infra/conf/xray.go:47"
	case "dns":
		info.SettingsGo, info.Source = "DNSOutboundConfig", "infra/conf/xray.go:58"
	case "wireguard":
		info.SettingsGo, info.Source = "WireGuardConfig", "infra/conf/xray.go:59"
	case "hysteria":
		info.SettingsGo, info.Source = "HysteriaClientConfig", "infra/conf/xray.go:56"
	case "masque":
		info.SettingsGo, info.Source = "MasqueClientConfig", "infra/conf/xray.go:57"
	default:
		return ProtocolInfo{}, false
	}
	return info, true
}

func ProtocolExists(kind ProtocolKind, name string) bool {
	_, ok := ProtocolInfoFor(kind, name)
	return ok
}

func KnownInboundProtocol(protocol string) bool {
	info, ok := ProtocolInfoFor(ProtocolInbound, protocol)
	return ok && info.Supported
}

func KnownOutboundProtocol(protocol string) bool {
	info, ok := ProtocolInfoFor(ProtocolOutbound, protocol)
	return ok && info.Supported
}
