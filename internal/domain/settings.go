package domain

import "XrayForge/internal/jsonx"

// SocksAccount 同时用于 socks 与 http 的 users/accounts 元素。
type SocksAccount struct {
	Base
	Username string
	Password string
}

type SocksInboundSettings struct {
	Base
	AuthMethod string
	Users      []*SocksAccount
	Accounts   []*SocksAccount
	UDP        bool
	Host       Optional[jsonx.Value]
	UserLevel  uint32
}

type HTTPInboundSettings struct {
	Base
	Users       []*SocksAccount
	Accounts    []*SocksAccount
	Transparent bool
	UserLevel   uint32
}

type TrojanUser struct {
	Base
	Password string
	Level    uint32
	Email    string
}

type TrojanInboundSettings struct {
	Base
	Users     []*TrojanUser
	Clients   []*TrojanUser
	Fallbacks jsonx.Value
}

type DokodemoSettings struct {
	Base
	AllowedNetwork Optional[jsonx.Value]
	RewriteAddress Optional[jsonx.Value]
	RewritePort    uint16
	Network        Optional[jsonx.Value]
	Address        Optional[jsonx.Value]
	Port           uint16
	PortMap        jsonx.Value
	FollowRedirect bool
	UserLevel      uint32
}

// 出站 settings 中尚未展开的嵌套结构（fallbacks、fragment 等）用 jsonx.Value 原样保留。
type SocksOutboundSettings struct {
	Base
	Address  Optional[jsonx.Value]
	Port     uint16
	Level    uint32
	Email    string
	Username string
	Password string
}

type HTTPOutboundSettings struct {
	Base
	Address  Optional[jsonx.Value]
	Port     uint16
	Level    uint32
	Email    string
	Username string
	Password string
	Headers  jsonx.Value
}

type VLESSOutboundSettings struct {
	Base
	Address    Optional[jsonx.Value]
	Port       uint16
	Level      uint32
	Email      string
	ID         string
	Flow       string
	Seed       string
	Encryption string
	Multiplex  jsonx.Value
	Reverse    jsonx.Value
	Testpre    uint32
	Testseed   jsonx.Value
}

type VMessInboundSettings struct {
	Base
	Users   []*VMessUser
	Clients []*VMessUser
	Default jsonx.Value
}

// VMessUser 同时用于 vmess 入站的 users / clients 元素。
// 结构对应 infra/conf/vmess.go:77-96 的 protocol.User + VMessAccount。
type VMessUser struct {
	Base
	ID          string
	Level       uint32
	Email       string
	Security    string
	Experiments string
}

type VMessOutboundSettings struct {
	Base
	Address     Optional[jsonx.Value]
	Port        uint16
	Level       uint32
	Email       string
	ID          string
	Security    string
	Experiments string
	Multiplex   jsonx.Value
}

type ShadowsocksUser struct {
	Base
	Cipher   string
	Password string
	Level    uint32
	Email    string
	Address  Optional[jsonx.Value]
	Port     uint16
}

type ShadowsocksInboundSettings struct {
	Base
	Cipher      string
	Password    string
	Level       uint32
	Email       string
	Users       []*ShadowsocksUser
	Clients     []*ShadowsocksUser
	NetworkList Optional[jsonx.Value]
}

type ShadowsocksOutboundSettings struct {
	Base
	Address  Optional[jsonx.Value]
	Port     uint16
	Level    uint32
	Email    string
	Cipher   string
	Password string
}

type TrojanOutboundSettings struct {
	Base
	Address  Optional[jsonx.Value]
	Port     uint16
	Level    uint32
	Email    string
	Password string
}

type FreedomSettings struct {
	Base
	TargetStrategy string
	DomainStrategy string
	Redirect       string
	UserLevel      uint32
	Fragment       jsonx.Value
	Noise          jsonx.Value
	Noises         jsonx.Value
	ProxyProtocol  uint32
	IPsBlocked     jsonx.Value
	Firewall       jsonx.Value
	FinalRules     jsonx.Value
}

type BlackholeSettings struct {
	Base
	Response jsonx.Value
}

var (
	SocksAccountSpec        *TypeSpec
	SocksInboundSpec        *TypeSpec
	HTTPInboundSpec         *TypeSpec
	TrojanUserSpec          *TypeSpec
	TrojanInboundSpec       *TypeSpec
	DokodemoSpec            *TypeSpec
	SocksOutboundSpec       *TypeSpec
	HTTPOutboundSpec        *TypeSpec
	TrojanOutboundSpec      *TypeSpec
	VLESSOutboundSpec       *TypeSpec
	VMessInboundSpec        *TypeSpec
	VMessUserSpec           *TypeSpec
	VMessOutboundSpec       *TypeSpec
	ShadowsocksUserSpec     *TypeSpec
	ShadowsocksInboundSpec  *TypeSpec
	ShadowsocksOutboundSpec *TypeSpec
	FreedomSpec             *TypeSpec
	BlackholeSpec           *TypeSpec
)

func registerCoreSettings() {
	SocksAccountSpec = MustRegister[SocksAccount]("SocksAccount", []FieldSpec{
		{Name: "user", GoName: "Username", Shape: ShapeScalar, Source: "infra/conf/socks.go:14", Verified: true},
		{Name: "pass", GoName: "Password", Shape: ShapeScalar, Secret: true, Source: "infra/conf/socks.go:15", Verified: true},
	})
	SocksInboundSpec = MustRegister[SocksInboundSettings]("SocksInboundSettings", []FieldSpec{
		{Name: "auth", GoName: "AuthMethod", Shape: ShapeScalar, Enum: []string{"noauth", "password"}, EnumFallback: true, Default: "noauth", Source: "infra/conf/socks.go:31,38-45；未知值回退 noauth", Verified: true},
		{Name: "users", GoName: "Users", Shape: ShapeArray, Source: "infra/conf/socks.go:32", Verified: true},
		{Name: "accounts", GoName: "Accounts", Shape: ShapeArray, Source: "infra/conf/socks.go:33,47-49", Verified: true},
		{Name: "udp", GoName: "UDP", Shape: ShapeScalar, Source: "infra/conf/socks.go:34,58", Verified: true},
		{Name: "ip", GoName: "Host", Shape: ShapeRaw, Source: "infra/conf/socks.go:35", Verified: true},
		{Name: "userLevel", GoName: "UserLevel", Shape: ShapeScalar, Source: "infra/conf/socks.go:36", Verified: true},
	})
	HTTPInboundSpec = MustRegister[HTTPInboundSettings]("HTTPInboundSettings", []FieldSpec{
		{Name: "users", GoName: "Users", Shape: ShapeArray, Source: "infra/conf/http.go:26", Verified: true},
		{Name: "accounts", GoName: "Accounts", Shape: ShapeArray, Source: "infra/conf/http.go:27,35-37", Verified: true},
		{Name: "allowTransparent", GoName: "Transparent", Shape: ShapeScalar, Source: "infra/conf/http.go:28", Verified: true},
		{Name: "userLevel", GoName: "UserLevel", Shape: ShapeScalar, Source: "infra/conf/http.go:29", Verified: true},
	})
	TrojanUserSpec = MustRegister[TrojanUser]("TrojanUser", []FieldSpec{
		{Name: "password", GoName: "Password", Shape: ShapeScalar, Secret: true, Source: "infra/conf/trojan.go:74", ConstraintSource: "infra/conf/trojan.go:85-107；入站 Build 直接构造 Account，未检查空密码，因此不设必填", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/trojan.go:75", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/trojan.go:76", Verified: true},
	})
	TrojanInboundSpec = MustRegister[TrojanInboundSettings]("TrojanInboundSettings", []FieldSpec{
		{Name: "users", GoName: "Users", Shape: ShapeArray, Source: "infra/conf/trojan.go:81", Verified: true},
		{Name: "clients", GoName: "Clients", Shape: ShapeArray, Source: "infra/conf/trojan.go:82,88-90", Verified: true},
		{Name: "fallbacks", GoName: "Fallbacks", Shape: ShapeRaw, Source: "infra/conf/trojan.go:83", ConstraintSource: "infra/conf/trojan.go:60-68,112-128；元素 6 键 name/alpn/path/type/dest/xver，与 VLESS fallbacks 同构，dest 为原始 JSON", Verified: true},
	})
	DokodemoSpec = MustRegister[DokodemoSettings]("DokodemoSettings", []FieldSpec{
		{Name: "allowedNetwork", GoName: "AllowedNetwork", Shape: ShapeRaw, Source: "infra/conf/dokodemo.go:11", Verified: true},
		{Name: "rewriteAddress", GoName: "RewriteAddress", Shape: ShapeRaw, Source: "infra/conf/dokodemo.go:12", Verified: true},
		{Name: "rewritePort", GoName: "RewritePort", Shape: ShapeScalar, Source: "infra/conf/dokodemo.go:13", Verified: true},
		{Name: "network", GoName: "Network", Shape: ShapeRaw, Source: "infra/conf/dokodemo.go:14,23-25", Verified: true},
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Source: "infra/conf/dokodemo.go:15,26-28", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Source: "infra/conf/dokodemo.go:16,29-31", Verified: true},
		{Name: "portMap", GoName: "PortMap", Shape: ShapeRaw, Source: "infra/conf/dokodemo.go:17,39-43", Verified: true},
		{Name: "followRedirect", GoName: "FollowRedirect", Shape: ShapeScalar, Source: "infra/conf/dokodemo.go:18", Verified: true},
		{Name: "userLevel", GoName: "UserLevel", Shape: ShapeScalar, Source: "infra/conf/dokodemo.go:19", Verified: true},
	})
	SocksOutboundSpec = MustRegister[SocksOutboundSettings]("SocksOutboundSettings", []FieldSpec{
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Required: true, Source: "infra/conf/socks.go:71,79-81；nil 时 Build 会 panic，必须显式提供", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Required: true, Value: ValuePort, Min: numberPtr(1), Max: numberPtr(65535), Source: "infra/conf/socks.go:72；0 会被服务端拒绝，M3 按语义必填提示", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/socks.go:73", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/socks.go:74", Verified: true},
		{Name: "user", GoName: "Username", Shape: ShapeScalar, Source: "infra/conf/socks.go:75,83-94", Verified: true},
		{Name: "pass", GoName: "Password", Shape: ShapeScalar, Secret: true, Source: "infra/conf/socks.go:76", Verified: true},
	})
	HTTPOutboundSpec = MustRegister[HTTPOutboundSettings]("HTTPOutboundSettings", []FieldSpec{
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Required: true, Source: "infra/conf/http.go:53,62-65；nil 时 Build 会 panic", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Required: true, Value: ValuePort, Min: numberPtr(1), Max: numberPtr(65535), Source: "infra/conf/http.go:54", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/http.go:55", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/http.go:56", Verified: true},
		{Name: "user", GoName: "Username", Shape: ShapeScalar, Source: "infra/conf/http.go:57", Verified: true},
		{Name: "pass", GoName: "Password", Shape: ShapeScalar, Secret: true, Source: "infra/conf/http.go:58", Verified: true},
		{Name: "headers", GoName: "Headers", Shape: ShapeRaw, Source: "infra/conf/http.go:59", Verified: true},
	})
	TrojanOutboundSpec = MustRegister[TrojanOutboundSettings]("TrojanOutboundSettings", []FieldSpec{
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Required: true, Source: "infra/conf/trojan.go:22,35-37", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Required: true, Value: ValuePort, Min: numberPtr(1), Max: numberPtr(65535), Source: "infra/conf/trojan.go:23,38-40", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/trojan.go:24", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/trojan.go:25", Verified: true},
		{Name: "password", GoName: "Password", Shape: ShapeScalar, Required: true, Secret: true, Source: "infra/conf/trojan.go:26,41-43", Verified: true},
	})
	VLESSOutboundSpec = MustRegister[VLESSOutboundSettings]("VLESSOutboundSettings", []FieldSpec{
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Required: true, Source: "infra/conf/vless.go:224,263-266", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Required: true, Value: ValuePort, Min: numberPtr(1), Max: numberPtr(65535), Source: "infra/conf/vless.go:225,263-266；源码未检查 0，但 0 不是可用远端端口", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/vless.go:226", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/vless.go:227", Verified: true},
		{Name: "id", GoName: "ID", Shape: ShapeScalar, Required: true, Pattern: "xray-uuid", Secret: true, Source: "infra/conf/vless.go:228,251-254；common/uuid/uuid.go:67-104", Verified: true},
		{Name: "flow", GoName: "Flow", Shape: ShapeScalar, Enum: []string{"", "xtls-rprx-vision", "xtls-rprx-vision-udp443"}, Source: "infra/conf/vless.go:229,256-261", Verified: true},
		{Name: "seed", GoName: "Seed", Shape: ShapeScalar, Secret: true, Source: "infra/conf/vless.go:230；Build 中未使用", Verified: true},
		{Name: "encryption", GoName: "Encryption", Shape: ShapeScalar, Required: true, Enum: []string{"none"}, Pattern: "vless-encryption", Source: "infra/conf/vless.go:231,287-295；空值会报错，通常填 none", Verified: true,
			ConstraintSource: "infra/conf/vless.go:287-295,312-385；none 或 mlkem768x25519plus.<mode>.<rtt>.<key>，复杂形态用 xray vlessenc 生成"},
		{Name: "multiplex", GoName: "Multiplex", Shape: ShapeRaw, Source: "infra/conf/vless.go:232", ConstraintSource: "infra/conf/vless.go:198-221；proxy/vless/account.go:77-98；26.12.22 起 maxInnerConns/xudpMaxInnerConns 为 int16、maxReuseTimes/xudpMaxReuseTimes 为 int32 且均非负，xudpProxyUDP443 取 reject/allow/skip（空默认 reject），双 0 时不启用", Since: "26.11.9", Verified: true},
		{Name: "reverse", GoName: "Reverse", Shape: ShapeRaw, Source: "infra/conf/vless.go:233", ConstraintSource: "infra/conf/vless.go:223-226,228-242；tag 必填，sniffing 为可选 SniffingConfig", Verified: true},
		{Name: "testpre", GoName: "Testpre", Shape: ShapeScalar, Source: "infra/conf/vless.go:234", Verified: true},
		{Name: "testseed", GoName: "Testseed", Shape: ShapeRaw, Source: "infra/conf/vless.go:235", ConstraintSource: "infra/conf/vless.go:277；元素为 uint32 数组", Verified: true},
	})
	VMessUserSpec = MustRegister[VMessUser]("VMessUser", []FieldSpec{
		{Name: "id", GoName: "ID", Shape: ShapeScalar, Required: true, Pattern: "xray-uuid", Secret: true, Source: "infra/conf/vmess.go:19,88-92", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/common.go:288", ConstraintSource: "infra/conf/common.go:280-283", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/common.go:287", ConstraintSource: "infra/conf/common.go:280-283", Verified: true},
		{Name: "security", GoName: "Security", Shape: ShapeScalar, Enum: []string{"auto", "aes-128-gcm", "chacha20-poly1305"}, EnumFold: true, EnumFallback: true, Source: "infra/conf/vmess.go:20,25-36；未知值回退 auto", Verified: true},
		{Name: "experiments", GoName: "Experiments", Shape: ShapeScalar, Source: "infra/conf/vmess.go:21,42", Verified: true},
	})
	VMessInboundSpec = MustRegister[VMessInboundSettings]("VMessInboundSettings", []FieldSpec{
		{Name: "users", GoName: "Users", Shape: ShapeArray, Source: "infra/conf/vmess.go:58,77-96；元素结构见 VMessUserSpec", Verified: true},
		{Name: "clients", GoName: "Clients", Shape: ShapeArray, Source: "infra/conf/vmess.go:59,73-75；非 null 时覆盖 users", Verified: true},
		{Name: "default", GoName: "Default", Shape: ShapeRaw, Source: "infra/conf/vmess.go:60", ConstraintSource: "infra/conf/vmess.go:46-48,50-55；VMessDefaultConfig 仅 level 一键（byte）", Verified: true},
	})
	VMessOutboundSpec = MustRegister[VMessOutboundSettings]("VMessOutboundSettings", []FieldSpec{
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Required: true, Source: "infra/conf/vmess.go:106,126-128", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Required: true, Value: ValuePort, Min: numberPtr(1), Max: numberPtr(65535), Source: "infra/conf/vmess.go:107", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/vmess.go:108", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/vmess.go:109", Verified: true},
		{Name: "id", GoName: "ID", Shape: ShapeScalar, Required: true, Pattern: "xray-uuid", Secret: true, Source: "infra/conf/vmess.go:110,129-132；common/uuid/uuid.go:67-104", Verified: true},
		{Name: "security", GoName: "Security", Shape: ShapeScalar, Enum: []string{"auto", "aes-128-gcm", "chacha20-poly1305"}, EnumFold: true, EnumFallback: true, Source: "infra/conf/vmess.go:111,25-36；未知值回退 auto", Verified: true},
		{Name: "experiments", GoName: "Experiments", Shape: ShapeScalar, Source: "infra/conf/vmess.go:112", Verified: true},
		{Name: "multiplex", GoName: "Multiplex", Shape: ShapeRaw, Source: "infra/conf/vmess.go:113", Since: "26.11.9", Verified: true},
	})
	ShadowsocksUserSpec = MustRegister[ShadowsocksUser]("ShadowsocksUser", []FieldSpec{
		{Name: "method", GoName: "Cipher", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:32；枚举由 cipherFromString 与 2022 方法表决定", Verified: true},
		{Name: "password", GoName: "Password", Shape: ShapeScalar, Required: true, Secret: true, Source: "infra/conf/shadowsocks.go:33,72-74", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:34", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:35", Verified: true},
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Source: "infra/conf/shadowsocks.go:36", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:37", Verified: true},
	})
	ShadowsocksInboundSpec = MustRegister[ShadowsocksInboundSettings]("ShadowsocksInboundSettings", []FieldSpec{
		{Name: "method", GoName: "Cipher", Shape: ShapeScalar, Enum: shadowsocksMethods(), EnumFold: true, Condition: &Condition{When: "users", Is: []string{"nil"}, UnlessPresent: []string{"clients"}, Require: []string{"method"}, Source: "infra/conf/shadowsocks.go:52-56,63-100；仅 users==nil 且 clients==nil 时走单用户分支"}, Source: "infra/conf/shadowsocks.go:41", ConstraintSource: "infra/conf/shadowsocks.go:56,98-100", Verified: true},
		{Name: "password", GoName: "Password", Shape: ShapeScalar, Secret: true, Condition: &Condition{When: "users", Is: []string{"nil"}, UnlessPresent: []string{"clients"}, Require: []string{"password"}, Source: "infra/conf/shadowsocks.go:52-56,90-97；有 users/clients 时不读取顶层 password"}, Source: "infra/conf/shadowsocks.go:42", ConstraintSource: "infra/conf/shadowsocks.go:95-97", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:43", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:44", Verified: true},
		{Name: "users", GoName: "Users", Shape: ShapeArray, Source: "infra/conf/shadowsocks.go:45", Verified: true},
		{Name: "clients", GoName: "Clients", Shape: ShapeArray, Source: "infra/conf/shadowsocks.go:46,52-54", Verified: true},
		{Name: "network", GoName: "NetworkList", Shape: ShapeRaw, Source: "infra/conf/shadowsocks.go:47,61", Verified: true},
	})
	ShadowsocksOutboundSpec = MustRegister[ShadowsocksOutboundSettings]("ShadowsocksOutboundSettings", []FieldSpec{
		{Name: "address", GoName: "Address", Shape: ShapeRaw, Required: true, Source: "infra/conf/shadowsocks.go:182,192-194", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeScalar, Required: true, Value: ValuePort, Min: numberPtr(1), Max: numberPtr(65535), Source: "infra/conf/shadowsocks.go:183,195-197", Verified: true},
		{Name: "level", GoName: "Level", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:184", Verified: true},
		{Name: "email", GoName: "Email", Shape: ShapeScalar, Source: "infra/conf/shadowsocks.go:185", Verified: true},
		{Name: "method", GoName: "Cipher", Shape: ShapeScalar, Required: true, Enum: shadowsocksMethods(), EnumFold: true, Source: "infra/conf/shadowsocks.go:186", ConstraintSource: "infra/conf/shadowsocks.go:15-28,185,202-215；2022 方法见 proxy/shadowsocks_2022/shadowsocks_2022.go:171-173", Verified: true},
		{Name: "password", GoName: "Password", Shape: ShapeScalar, Required: true, Secret: true, Source: "infra/conf/shadowsocks.go:187,198-200", Verified: true},
	})
	FreedomSpec = MustRegister[FreedomSettings]("FreedomSettings", []FieldSpec{
		{Name: "targetStrategy", GoName: "TargetStrategy", Shape: ShapeScalar, Enum: FreedomStrategies(), EnumFold: true, Source: "infra/conf/freedom.go:21,90-119", Verified: true},
		{Name: "domainStrategy", GoName: "DomainStrategy", Shape: ShapeScalar, Enum: FreedomStrategies(), EnumFold: true, Source: "infra/conf/freedom.go:22,91-93", Verified: true},
		{Name: "redirect", GoName: "Redirect", Shape: ShapeScalar, Source: "infra/conf/freedom.go:23", Verified: true},
		{Name: "userLevel", GoName: "UserLevel", Shape: ShapeScalar, Source: "infra/conf/freedom.go:24", Verified: true},
		{Name: "fragment", GoName: "Fragment", Shape: ShapeRaw, Source: "infra/conf/freedom.go:25", ConstraintSource: "infra/conf/freedom.go:34-39,121-172；packets 取 tlshello/空/区间，length 与 interval 必填、maxSplit 可选，取值均为 Int32Range（整数或 \"a-b\"）", Verified: true},
		{Name: "noise", GoName: "Noise", Shape: ShapeRaw, Source: "infra/conf/freedom.go:26", ConstraintSource: "infra/conf/freedom.go:41-46,174-176；26.11.9 Build 直接报已移除，应改用 noises", Verified: true},
		{Name: "noises", GoName: "Noises", Shape: ShapeRaw, Source: "infra/conf/freedom.go:27", ConstraintSource: "infra/conf/freedom.go:41-46,178-187,233-286；元素为 Noise，type 取 rand/str/hex/base64，applyTo 取 ip/ipv4/ipv6（大小写不敏感）", Verified: true},
		{Name: "proxyProtocol", GoName: "ProxyProtocol", Shape: ShapeScalar, Source: "infra/conf/freedom.go:28", Verified: true},
		{Name: "ipsBlocked", GoName: "IPsBlocked", Shape: ShapeRaw, Source: "infra/conf/freedom.go:29", ConstraintSource: "infra/conf/freedom.go:29,84-87；StringList 形态，已移除并迁移到 firewall，Build 仅告警", Verified: true},
		{Name: "firewall", GoName: "Firewall", Shape: ShapeRaw, Source: "infra/conf/freedom.go:30", ConstraintSource: "infra/conf/freedom.go:48-57,215-228,289-359；元素键 action/network/port/ip/delay/logLevel/reply/blockDelay，action 取 allow/block", Since: "26.11.9", Verified: true},
		{Name: "finalRules", GoName: "FinalRules", Shape: ShapeRaw, Source: "infra/conf/freedom.go:31", ConstraintSource: "infra/conf/freedom.go:31,216-221；firewall 的废弃别名，firewall 为空时接管，元素结构同 firewall", Verified: true},
	})
	BlackholeSpec = MustRegister[BlackholeSettings]("BlackholeSettings", []FieldSpec{
		{Name: "response", GoName: "Response", Shape: ShapeRaw, Source: "infra/conf/blackhole.go:19,29-44", Verified: true},
	})
}

func numberPtr(v float64) *float64 { return &v }

func shadowsocksMethods() []string {
	return []string{
		"aes-128-gcm", "aead_aes_128_gcm",
		"aes-256-gcm", "aead_aes_256_gcm",
		"chacha20-poly1305", "aead_chacha20_poly1305", "chacha20-ietf-poly1305",
		"xchacha20-poly1305", "aead_xchacha20_poly1305", "xchacha20-ietf-poly1305",
		"2022-blake3-aes-128-gcm", "2022-blake3-aes-256-gcm", "2022-blake3-chacha20-poly1305",
	}
}

func FreedomStrategies() []string {
	return []string{
		"", "asis", "useip", "useipv4", "useipv6", "useipv4v6", "useipv6v4",
		"forceip", "forceipv4", "forceipv6", "forceipv4v6", "forceipv6v4",
	}
}
