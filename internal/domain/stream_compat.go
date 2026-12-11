package domain

import "strings"

// StreamProtocolName 把 `network` / `method` 的别名折叠为 Xray 内部协议名；
// 未设置时按 `tcp` 处理。事实出处：infra/conf/transport_internet.go:18-48,75-91（26.11.9）。
func StreamProtocolName(network string) string {
	switch strings.ToLower(strings.TrimSpace(network)) {
	case "", "raw", "tcp":
		return "tcp"
	case "xhttp", "splithttp":
		return "splithttp"
	case "kcp", "mkcp":
		return "mkcp"
	case "grpc":
		return "grpc"
	case "ws", "websocket":
		return "websocket"
	case "httpupgrade":
		return "httpupgrade"
	case "hysteria":
		return "hysteria"
	case "masque":
		return "masque"
	case "xdrive":
		return "xdrive"
	default:
		return strings.ToLower(strings.TrimSpace(network))
	}
}

// StreamRealityNetwork 判断 REALITY 支持的传输。
// 事实出处：transport_internet.go:117-120，只允许 RAW / XHTTP / gRPC。
func StreamRealityNetwork(network string) bool {
	switch StreamProtocolName(network) {
	case "tcp", "splithttp", "grpc":
		return true
	default:
		return false
	}
}

// StreamEffectiveNetwork 返回实际生效的传输：method 非空时覆盖 network。
// 事实出处：transport_internet.go:82-91。
func StreamEffectiveNetwork(method, network string) string {
	if strings.TrimSpace(method) != "" {
		return strings.TrimSpace(method)
	}
	return strings.TrimSpace(network)
}

// streamFieldProtocol 把传输设置字段映射到 Xray 内部传输协议名。
// 映射依据 transport_internet.go:18-48 与 StreamConfig 的 JSON 键。
func streamFieldProtocol(name string) (string, bool) {
	switch name {
	case "rawSettings", "tcpSettings":
		return "tcp", true
	case "xhttpSettings", "splithttpSettings":
		return "splithttp", true
	case "kcpSettings":
		return "mkcp", true
	case "grpcSettings":
		return "grpc", true
	case "wsSettings":
		return "websocket", true
	case "httpupgradeSettings":
		return "httpupgrade", true
	case "hysteriaSettings":
		return "hysteria", true
	case "masqueSettings":
		return "masque", true
	case "xdriveSettings":
		return "xdrive", true
	default:
		return "", false
	}
}

// streamFieldNetworkAlias 返回字段对应传输在 `network` 中的常用拼写，用于提示文案。
func streamFieldNetworkAlias(name string) string {
	switch name {
	case "rawSettings":
		return "raw"
	case "tcpSettings":
		return "tcp"
	case "xhttpSettings":
		return "xhttp"
	case "splithttpSettings":
		return "splithttp"
	case "kcpSettings":
		return "kcp"
	case "wsSettings":
		return "ws"
	default:
		protocol, ok := streamFieldProtocol(name)
		if !ok {
			return ""
		}
		return protocol
	}
}

// StreamSettingActive 判断字段在当前 network / security 下是否生效；
// 不生效时返回面向用户的简短原因。规则出处：transport_internet.go:82-152（26.11.9）。
func StreamSettingActive(name, network, security string) (bool, string) {
	security = strings.ToLower(strings.TrimSpace(security))
	switch name {
	case "network", "security", "sockopt", "method", "address", "port", "finalmask":
		return true, ""
	case "tlsSettings":
		if security == "tls" {
			return true, ""
		}
		return false, "仅 security=tls 时生效"
	case "realitySettings":
		if security == "reality" {
			return true, ""
		}
		return false, "仅 security=reality 时生效"
	}
	protocol, ok := streamFieldProtocol(name)
	if !ok {
		return true, ""
	}
	if StreamProtocolName(network) == protocol {
		return true, ""
	}
	alias := streamFieldNetworkAlias(name)
	if alias == "" {
		alias = protocol
	}
	return false, "仅 network=" + alias + " 时生效"
}
