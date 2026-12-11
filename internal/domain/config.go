package domain

import (
	"reflect"
	"strconv"

	"XrayForge/internal/jsonx"
)

// Config 是顶层配置。未建模的段进 Base.Extra 原样保留。
type Config struct {
	Base
	Log       *LogConfig
	API       *APIConfig
	Inbounds  []*Inbound
	Outbounds []*Outbound
	Routing   *RoutingConfig
	DNS       *DNSConfig
	Policy    *PolicyConfig
	Stats     jsonx.Value
}

type Inbound struct {
	Base
	Listen   Optional[string]
	Port     Optional[jsonx.Value]
	Protocol string
	Settings *InboundSettings
	Stream   Optional[*StreamSettings]
	Tag      Optional[string]
	Sniffing Optional[*Sniffing]
}

type Outbound struct {
	Base
	Protocol       string
	Settings       *OutboundSettings
	Tag            Optional[string]
	Stream         Optional[*StreamSettings]
	ProxySettings  jsonx.Value
	Mux            jsonx.Value
	TargetStrategy string
}

// InboundSettings 按协议分派；Raw 始终保留完整 settings 值，强类型子结构只覆盖已整理协议。
type InboundSettings struct {
	Base
	VLESS       *VLESSInboundSettings
	Socks       *SocksInboundSettings
	HTTP        *HTTPInboundSettings
	Trojan      *TrojanInboundSettings
	Dokodemo    *DokodemoSettings
	VMess       *VMessInboundSettings
	Shadowsocks *ShadowsocksInboundSettings
	Raw         jsonx.Value
}

type OutboundSettings struct {
	Base
	Socks       *SocksOutboundSettings
	HTTP        *HTTPOutboundSettings
	Trojan      *TrojanOutboundSettings
	VLESS       *VLESSOutboundSettings
	VMess       *VMessOutboundSettings
	Shadowsocks *ShadowsocksOutboundSettings
	Freedom     *FreedomSettings
	Blackhole   *BlackholeSettings
	Raw         jsonx.Value
}

type VLESSInboundSettings struct {
	Base
	Users      []*VLESSUser
	Clients    []*VLESSUser
	Decryption Optional[string]
	Fallbacks  jsonx.Value
	Flow       string
	Testseed   jsonx.Value
}

// VLESSUser 同时用于 vless 入站的 users / clients 元素。
// 结构对应 infra/conf/vless.go:56-99 的 protocol.User + vless.Account；
// reverse / testseed 的子结构事实已在 VLESSUserSpec 核实，值仍按 Raw 原样保留。
type VLESSUser struct {
	Base
	ID         string
	Level      uint32
	Email      string
	Flow       string
	Encryption string
	Reverse    jsonx.Value
	Testseed   jsonx.Value
}

// StreamSettings 只声明 M0.5 用到的字段；其余键进 Extra。
type StreamSettings struct {
	Base
	Address             Optional[jsonx.Value]
	Port                uint16
	Method              Optional[string]
	Network             Optional[string]
	Security            Optional[string]
	FinalMask           jsonx.Value
	TLSSettings         jsonx.Value
	REALITYSettings     jsonx.Value
	RAWSettings         jsonx.Value
	TCPSettings         jsonx.Value
	XHTTPSettings       jsonx.Value
	SplitHTTPSettings   jsonx.Value
	KCPSettings         jsonx.Value
	GRPCSettings        jsonx.Value
	WSSettings          jsonx.Value
	HTTPUPGRADESettings jsonx.Value
	HysteriaSettings    jsonx.Value
	MASQUESettings      jsonx.Value
	XDRIVESettings      jsonx.Value
	SocketSettings      jsonx.Value
}

type Sniffing struct {
	Base
	Enabled         bool
	DestOverride    jsonx.Value
	DomainsExcluded jsonx.Value
	IPsExcluded     jsonx.Value
	MetadataOnly    bool
	RouteOnly       bool
}

var (
	ConfigSpec           *TypeSpec
	InboundSpec          *TypeSpec
	OutboundSpec         *TypeSpec
	InboundSettingsSpec  *TypeSpec
	OutboundSettingsSpec *TypeSpec
	VLESSInboundSpec     *TypeSpec
	VLESSUserSpec        *TypeSpec
	StreamSettingsSpec   *TypeSpec
	SniffingSpec         *TypeSpec
)

func init() {
	ConfigSpec = MustRegister[Config]("Config", []FieldSpec{
		{Name: "log", GoName: "Log", Shape: ShapeObject, Source: "infra/conf/xray.go:454；字段见 log.go:18-24", Verified: true},
		{Name: "api", GoName: "API", Shape: ShapeObject, Source: "infra/conf/xray.go:460", ConstraintSource: "infra/conf/api.go:16-20", Verified: true},
		{Name: "inbounds", GoName: "Inbounds", Shape: ShapeArray, Source: "infra/conf/xray.go:457", Verified: true},
		{Name: "outbounds", GoName: "Outbounds", Shape: ShapeArray, Source: "infra/conf/xray.go:458", Verified: true},
		{Name: "routing", GoName: "Routing", Shape: ShapeObject, Source: "infra/conf/xray.go:455", ConstraintSource: "infra/conf/router.go:71-76", Verified: true},
		{Name: "dns", GoName: "DNS", Shape: ShapeObject, Source: "infra/conf/xray.go:456", ConstraintSource: "infra/conf/dns.go:164-178", Verified: true},
		{Name: "policy", GoName: "Policy", Shape: ShapeObject, Source: "infra/conf/xray.go:459", ConstraintSource: "infra/conf/policy.go:73-76", Verified: true},
		{Name: "stats", GoName: "Stats", Shape: ShapeRaw, Source: "infra/conf/xray.go:462", ConstraintSource: "infra/conf/xray.go:433-438：空对象，未知键原样保留", Verified: true},
	})
	InboundSpec = MustRegister[Inbound]("Inbound", []FieldSpec{
		{Name: "listen", GoName: "Listen", Shape: ShapeScalar, Value: ValueListen, Source: "infra/conf/xray.go:113", Verified: true,
			ConstraintSource: "infra/conf/xray.go:136-151；接受 IP 字面量、localhost 与 Unix socket 路径（绝对路径或 @ 开头），其他域名会报 unable to listen on domain address"},
		{Name: "port", GoName: "Port", Shape: ShapeRaw, Value: ValuePortList, Source: "infra/conf/xray.go:112", Verified: true,
			ConstraintSource: "infra/conf/common.go:246-278；接受数字、逗号分隔的数字或端口区间字符串，不接受数组"},
		{Name: "protocol", GoName: "Protocol", Shape: ShapeScalar, Required: true, Source: "infra/conf/xray.go:111", Verified: true},
		{Name: "settings", GoName: "Settings", Shape: ShapeSettings, Source: "infra/conf/xray.go:114", Verified: true},
		{Name: "streamSettings", GoName: "Stream", Shape: ShapeObject, Source: "infra/conf/xray.go:116", Verified: true},
		{Name: "tag", GoName: "Tag", Shape: ShapeScalar, Source: "infra/conf/xray.go:115", Verified: true},
		{Name: "sniffing", GoName: "Sniffing", Shape: ShapeObject, Source: "infra/conf/xray.go:117", Verified: true},
	})
	OutboundSpec = MustRegister[Outbound]("Outbound", []FieldSpec{
		{Name: "protocol", GoName: "Protocol", Shape: ShapeScalar, Required: true, Source: "infra/conf/xray.go:204", Verified: true},
		{Name: "settings", GoName: "Settings", Shape: ShapeSettings, Source: "infra/conf/xray.go:207", Verified: true},
		{Name: "tag", GoName: "Tag", Shape: ShapeScalar, Source: "infra/conf/xray.go:206", Verified: true},
		{Name: "streamSettings", GoName: "Stream", Shape: ShapeObject, Source: "infra/conf/xray.go:208", Verified: true},
		{Name: "proxySettings", GoName: "ProxySettings", Shape: ShapeRaw, Source: "infra/conf/xray.go:209", ConstraintSource: "infra/conf/xray.go:303-306；出站 proxySettings 已移除，Build 直接报错，替代为 streamSettings.sockopt.dialerProxy", Verified: true},
		{Name: "mux", GoName: "Mux", Shape: ShapeRaw, Source: "infra/conf/xray.go:210,368-370：已废弃且被忽略", Verified: true},
		{Name: "targetStrategy", GoName: "TargetStrategy", Shape: ShapeScalar, Source: "infra/conf/xray.go:211", Verified: true},
	})
	InboundSettingsSpec = MustRegister[InboundSettings]("InboundSettings", []FieldSpec{
		{Name: "vless", GoName: "VLESS", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "socks", GoName: "Socks", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "http", GoName: "HTTP", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "trojan", GoName: "Trojan", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "dokodemo", GoName: "Dokodemo", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "vmess", GoName: "VMess", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "shadowsocks", GoName: "Shadowsocks", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "raw", GoName: "Raw", Shape: ShapeRaw, Kind: FieldKindDispatch},
	})
	OutboundSettingsSpec = MustRegister[OutboundSettings]("OutboundSettings", []FieldSpec{
		{Name: "socks", GoName: "Socks", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "http", GoName: "HTTP", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "trojan", GoName: "Trojan", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "vless", GoName: "VLESS", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "vmess", GoName: "VMess", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "shadowsocks", GoName: "Shadowsocks", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "freedom", GoName: "Freedom", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "blackhole", GoName: "Blackhole", Shape: ShapeObject, Kind: FieldKindDispatch},
		{Name: "raw", GoName: "Raw", Shape: ShapeRaw, Kind: FieldKindDispatch},
	})
	VLESSUserSpec = MustRegister[VLESSUser]("VLESSUser", []FieldSpec{
		{Name: "id", GoName: "ID", Shape: ShapeScalar, Required: true, Pattern: "xray-uuid", Secret: true, Source: "infra/conf/vless.go:223", ConstraintSource: "infra/conf/vless.go:67-71；proxy/vless/account.pb.go:80", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/common.go:288", ConstraintSource: "infra/conf/common.go:280-283", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/common.go:287", ConstraintSource: "infra/conf/common.go:280-283", Verified: true},
		{Name: "flow", GoName: "Flow", Shape: ShapeScalar, Enum: []string{"", "xtls-rprx-vision"}, Source: "infra/conf/vless.go:224", ConstraintSource: "infra/conf/vless.go:73-79", Verified: true},
		{Name: "encryption", GoName: "Encryption", Shape: ShapeScalar, Source: "infra/conf/vless.go:226", ConstraintSource: "infra/conf/vless.go:85-87；入站禁填", Verified: true},
		{Name: "reverse", GoName: "Reverse", Shape: ShapeRaw, Source: "infra/conf/vless.go:228", ConstraintSource: "proxy/vless/account.pb.go:27；infra/conf/vless.go:89-96；子结构 tag 必填，入站禁止 sniffing", Verified: true},
		{Name: "testseed", GoName: "Testseed", Shape: ShapeRaw, Source: "infra/conf/vless.go:230", ConstraintSource: "proxy/vless/account.pb.go:89；infra/conf/vless.go:81-83；元素为 uint32，少于 4 项时回退入站 testseed", Verified: true},
	})
	VLESSInboundSpec = MustRegister[VLESSInboundSettings]("VLESSInboundSettings", []FieldSpec{
		{Name: "users", GoName: "Users", Shape: ShapeArray, Source: "infra/conf/vless.go:35,47-71；元素结构见 VLESSUserSpec", Verified: true},
		{Name: "clients", GoName: "Clients", Shape: ShapeArray, Source: "infra/conf/vless.go:36,47-49；非 null 时覆盖 users", Verified: true},
		{Name: "decryption", GoName: "Decryption", Shape: ShapeScalar, Required: true, Enum: []string{"none"}, Pattern: "vless-decryption", Source: "infra/conf/vless.go:37,151-155", Verified: true,
			ConstraintSource: "infra/conf/vless.go:107-119,307-386；none 或 mlkem768x25519plus.<mode>.<seconds>.<key>，复杂形态用 xray vlessenc 生成"},
		{Name: "fallbacks", GoName: "Fallbacks", Shape: ShapeArray, Source: "infra/conf/vless.go:38", ConstraintSource: "infra/conf/vless.go:25-32；元素键 name/alpn/path/type/dest/xver，dest 为原始 JSON，xver 为 uint64", Verified: true},
		{Name: "flow", GoName: "Flow", Shape: ShapeScalar, Enum: []string{"", "xtls-rprx-vision"}, Source: "infra/conf/vless.go:39,51-55；入站不支持 -udp443", Verified: true},
		{Name: "testseed", GoName: "Testseed", Shape: ShapeArray, Source: "infra/conf/vless.go:40", ConstraintSource: "infra/conf/vless.go:40,81-83；元素为 uint32，作为用户 testseed 少于 4 项时的回退值", Verified: true},
	})
	StreamSettingsSpec = MustRegister[StreamSettings]("StreamSettings", []FieldSpec{
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:51", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Source: "infra/conf/transport_internet.go:52", Verified: true},
		{Name: "method", GoName: "Method", Shape: ShapeScalar, Enum: TransportNetworks(), EnumFold: true, RemovedEnum: []string{"h2", "h3", "http", "quic"}, Source: "infra/conf/transport_internet.go:53,82-84,18-47", Verified: true},
		{Name: "network", GoName: "Network", Shape: ShapeScalar, Enum: TransportNetworks(), EnumFold: true, RemovedEnum: []string{"h2", "h3", "http", "quic"}, Source: "infra/conf/transport_internet.go:54,18-47", Verified: true},
		{Name: "security", GoName: "Security", Shape: ShapeScalar, Enum: []string{"", "none", "tls", "reality", "xtls"}, EnumFold: true, RemovedEnum: []string{"xtls"}, Condition: &Condition{When: "security", Is: []string{"reality"}, Require: []string{"realitySettings"}, Source: "infra/conf/transport_internet.go:117-124"}, Source: "infra/conf/transport_internet.go:55", ConstraintSource: "infra/conf/transport_internet.go:94-134；xtls 已移除并报错", Verified: true},
		{Name: "finalmask", GoName: "FinalMask", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:56", Verified: true},
		{Name: "tlsSettings", GoName: "TLSSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:57", ConstraintSource: "infra/conf/transport_security.go:300-320,323-408；19 键，含 certificates 与 echSockopt；allowInsecure 已移除，fingerprint 须为已知值或 unsafe，pinnedPeerCertSha256 为逗号分隔的 32 字节 hex", Verified: true},
		{Name: "realitySettings", GoName: "REALITYSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:58", ConstraintSource: "infra/conf/transport_security.go:27-52,54-149；22 键，target 优先于 dest，xver 仅 0/1/2，serverNames 与 shortIds 非空，shortIds 每项≤16 个 hex 字符", Verified: true},
		{Name: "rawSettings", GoName: "RAWSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:59", ConstraintSource: "infra/conf/transport_method.go:241-244,247-263；与 tcpSettings 同为 TCPConfig，2 键 header/acceptProxyProtocol，header 走 tcpHeaderLoader", Verified: true},
		{Name: "tcpSettings", GoName: "TCPSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:60", ConstraintSource: "infra/conf/transport_method.go:241-244,247-263；同 rawSettings，header 为原始 JSON 且由 tcpHeaderLoader 分派", Verified: true},
		{Name: "xhttpSettings", GoName: "XHTTPSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:61", ConstraintSource: "infra/conf/transport_method.go:266-298,317-335；30 键，mode 取 auto/packet-up/stream-up/stream-one（空默认 auto），含 xmux(6 键)/downloadSettings/h2Params/extra，extra 存在时解出后覆盖主配置字段", Verified: true},
		{Name: "splithttpSettings", GoName: "SplitHTTPSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:62", ConstraintSource: "infra/conf/transport_method.go:266-298,317-335；与 xhttpSettings 同为 SplitHTTPConfig，30 键且 mode 枚举相同", Verified: true},
		{Name: "kcpSettings", GoName: "KCPSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:63", ConstraintSource: "infra/conf/transport_method.go:534-544,547-582；8 键，mtu≥21、tti 10..1000、cwndMultiplier≥1，maxSendingWindow 不得为 0，header/seed 原始保留", Verified: true},
		{Name: "grpcSettings", GoName: "GRPCSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:64", ConstraintSource: "infra/conf/transport_method.go:585-594,596-618；8 键，含 idle_timeout/health_check_timeout/permit_without_stream/initial_windows_size/user_agent，负值在 Build 中归零", Verified: true},
		{Name: "wsSettings", GoName: "WSSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:65", ConstraintSource: "infra/conf/transport_method.go:620-626,629-659；5 键 host/path/headers/acceptProxyProtocol/heartbeatPeriod，headers 中的 host 已废弃且会移到独立 host，path 查询参数 ed 会被提取", Verified: true},
		{Name: "httpupgradeSettings", GoName: "HTTPUPGRADESettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:66", ConstraintSource: "infra/conf/transport_method.go:662-667,670-695；4 键 host/path/headers/acceptProxyProtocol，headers 含 host 直接报错，path 查询参数 ed 会被提取", Verified: true},
		{Name: "hysteriaSettings", GoName: "HysteriaSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:67", ConstraintSource: "infra/conf/transport_method.go:749-762,764-797；4 键，version 必须为 2，udpIdleTimeout 为 0 或 2..600（0 默认 60），masquerade 为 9 键对象", Verified: true},
		{Name: "masqueSettings", GoName: "MASQUESettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:68", ConstraintSource: "infra/conf/transport_method.go:800-814,816-846；7 键，warp 为 privateKey/publicKey/address 三键，warp 与 user/pass 互斥", Verified: true},
		{Name: "xdriveSettings", GoName: "XDRIVESettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:69", ConstraintSource: "infra/conf/transport_method.go:989-1003,1017-1043；14 键，service 取 local/google-drive/template/s3，s3 为 4 键对象，xmux 6 键，maxConnections 与 maxConcurrency 不可同设", Verified: true},
		{Name: "sockopt", GoName: "SocketSettings", Shape: ShapeRaw, Source: "infra/conf/transport_internet.go:70", ConstraintSource: "infra/conf/transport_sockopt.go:45-66,69-186；20 键，tcpFastOpen 接受布尔或整数，domainStrategy 与 addressPortStrategy 有枚举约束，happyEyeballs 默认 interleave=1/maxConcurrentTry=4", Verified: true},
	})
	SniffingSpec = MustRegister[Sniffing]("Sniffing", []FieldSpec{
		{Name: "enabled", GoName: "Enabled", Shape: ShapeScalar, Source: "infra/conf/xray.go:64", Verified: true},
		{Name: "destOverride", GoName: "DestOverride", Shape: ShapeRaw, Enum: []string{"http", "tls", "https", "ssl", "quic", "fakedns", "fakedns+others"}, Source: "infra/conf/xray.go:65,75-87", Verified: true},
		{Name: "domainsExcluded", GoName: "DomainsExcluded", Shape: ShapeRaw, Source: "infra/conf/xray.go:66", ConstraintSource: "infra/conf/xray.go:90-93；common/geodata/rule_parser.go:161-190；StringList，元素按 geodata 域名规则解析，默认子串匹配，支持 geosite:/ext: 与 ! 前缀", Verified: true},
		{Name: "ipsExcluded", GoName: "IPsExcluded", Shape: ShapeRaw, Source: "infra/conf/xray.go:67", ConstraintSource: "infra/conf/xray.go:95-98；common/geodata/rule_parser.go:16-48；StringList，元素按 geodata IP 规则解析，支持 geoip:/ext-ip: 与 ! 前缀", Verified: true},
		{Name: "metadataOnly", GoName: "MetadataOnly", Shape: ShapeScalar, Source: "infra/conf/xray.go:68", Verified: true},
		{Name: "routeOnly", GoName: "RouteOnly", Shape: ShapeScalar, Source: "infra/conf/xray.go:69", Verified: true},
	})
	registerCoreSettings()
	registerSegments()
}

func TransportNetworks() []string {
	return []string{
		"raw", "tcp", "xhttp", "splithttp", "kcp", "mkcp", "grpc", "ws", "websocket",
		"httpupgrade", "h2", "h3", "http", "quic", "hysteria", "masque", "xdrive",
	}
}

// PortText 返回端口字段的可编辑文本，保留原始数字/字符串形态的展示值。
func (in *Inbound) PortText() string {
	v, ok := in.Port.Value()
	if !ok || v == nil {
		return ""
	}
	switch x := v.(type) {
	case *jsonx.Number:
		return x.Raw
	case *jsonx.String:
		return x.Decoded
	default:
		return string(jsonx.Stringify(v))
	}
}

// SetPortNumber 以数字字面量写回端口；空值由调用方 Unset。
func (in *Inbound) SetPortNumber(n int) {
	in.Port.Set(&jsonx.Number{Raw: strconv.Itoa(n)})
}

// InboundTags 按出现顺序返回非空标签。
func (c *Config) InboundTags() []string {
	var tags []string
	for _, in := range c.Inbounds {
		if tag, ok := in.Tag.Value(); ok && tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

// OutboundTags 按出现顺序返回非空标签。
func (c *Config) OutboundTags() []string {
	var tags []string
	for _, out := range c.Outbounds {
		if tag, ok := out.Tag.Value(); ok && tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

// SpecForSettings 返回协议对应的 settings 声明表。
func SpecForSettings(protocol string) (*TypeSpec, bool) {
	if protocol == "vless" {
		return VLESSInboundSpec, true
	}
	return nil, false
}

// TypeOf 供编解码层取得反射类型。
func TypeOf(v any) reflect.Type { return reflect.TypeOf(v) }
