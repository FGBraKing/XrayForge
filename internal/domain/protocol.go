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
	for _, info := range protocolInfos(kind) {
		if info.Name == name {
			return info, true
		}
	}
	return ProtocolInfo{}, false
}

// ProtocolNames 返回该方向登记的协议名，顺序与源码清单一致。
// 与 ProtocolInfoFor 共用同一份清单，避免两处名单漂移。
func ProtocolNames(kind ProtocolKind) []string {
	infos := protocolInfos(kind)
	names := make([]string, 0, len(infos))
	for _, info := range infos {
		names = append(names, info.Name)
	}
	return names
}

func protocolInfos(kind ProtocolKind) []ProtocolInfo {
	if kind == ProtocolInbound {
		return []ProtocolInfo{
			{Name: "tunnel", SettingsGo: "DokodemoConfig", Source: "infra/conf/xray.go:29", Supported: true},
			{Name: "dokodemo-door", SettingsGo: "DokodemoConfig", Source: "infra/conf/xray.go:30", Supported: true},
			{Name: "http", SettingsGo: "HTTPServerConfig", Source: "infra/conf/xray.go:31", Supported: true},
			{Name: "shadowsocks", SettingsGo: "ShadowsocksServerConfig", Source: "infra/conf/xray.go:32", Supported: true},
			{Name: "mixed", SettingsGo: "SocksServerConfig", Source: "infra/conf/xray.go:33", Supported: true},
			{Name: "socks", SettingsGo: "SocksServerConfig", Source: "infra/conf/xray.go:34", Supported: true},
			{Name: "vless", SettingsGo: "VLessInboundConfig", Source: "infra/conf/xray.go:35", Supported: true},
			{Name: "vmess", SettingsGo: "VMessInboundConfig", Source: "infra/conf/xray.go:36", Supported: true},
			{Name: "trojan", SettingsGo: "TrojanServerConfig", Source: "infra/conf/xray.go:37", Supported: true},
			{Name: "wireguard", SettingsGo: "WireGuardConfig", Source: "infra/conf/xray.go:38"},
			{Name: "hysteria", SettingsGo: "HysteriaServerConfig", Source: "infra/conf/xray.go:39"},
			{Name: "masque", SettingsGo: "MasqueServerConfig", Source: "infra/conf/xray.go:40"},
			{Name: "tun", SettingsGo: "TunConfig", Source: "infra/conf/xray.go:41"},
		}
	}
	return []ProtocolInfo{
		{Name: "block", SettingsGo: "BlackholeConfig", Source: "infra/conf/xray.go:45", Supported: true},
		{Name: "blackhole", SettingsGo: "BlackholeConfig", Source: "infra/conf/xray.go:46", Supported: true},
		{Name: "loopback", SettingsGo: "LoopbackConfig", Source: "infra/conf/xray.go:47"},
		{Name: "direct", SettingsGo: "FreedomConfig", Source: "infra/conf/xray.go:48", Supported: true},
		{Name: "freedom", SettingsGo: "FreedomConfig", Source: "infra/conf/xray.go:49", Supported: true},
		{Name: "http", SettingsGo: "HTTPClientConfig", Source: "infra/conf/xray.go:50", Supported: true},
		{Name: "shadowsocks", SettingsGo: "ShadowsocksClientConfig", Source: "infra/conf/xray.go:51", Supported: true},
		{Name: "socks", SettingsGo: "SocksClientConfig", Source: "infra/conf/xray.go:52", Supported: true},
		{Name: "vless", SettingsGo: "VLessOutboundConfig", Source: "infra/conf/xray.go:53", Supported: true},
		{Name: "vmess", SettingsGo: "VMessOutboundConfig", Source: "infra/conf/xray.go:54", Supported: true},
		{Name: "trojan", SettingsGo: "TrojanClientConfig", Source: "infra/conf/xray.go:55", Supported: true},
		{Name: "hysteria", SettingsGo: "HysteriaClientConfig", Source: "infra/conf/xray.go:56"},
		{Name: "masque", SettingsGo: "MasqueClientConfig", Source: "infra/conf/xray.go:57"},
		{Name: "dns", SettingsGo: "DNSOutboundConfig", Source: "infra/conf/xray.go:58"},
		{Name: "wireguard", SettingsGo: "WireGuardConfig", Source: "infra/conf/xray.go:59"},
	}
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
