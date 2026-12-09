package domain

import "XrayForge/internal/jsonx"

type LogConfig struct {
	Base
	Access      string
	Error       string
	LogLevel    string
	DNSLog      bool
	MaskAddress string
}

type APIConfig struct {
	Base
	Tag      string
	Listen   string
	Services jsonx.Value
}

type PolicyConfig struct {
	Base
	Levels jsonx.Value
	System *SystemPolicy
}

type SystemPolicy struct {
	Base
	StatsInboundUplink    bool
	StatsInboundDownlink  bool
	StatsOutboundUplink   bool
	StatsOutboundDownlink bool
}

type DNSConfig struct {
	Base
	Servers                jsonx.Value
	Script                 string
	Hosts                  jsonx.Value
	ClientIP               Optional[jsonx.Value]
	Tag                    string
	QueryStrategy          string
	DisableCache           bool
	ServeStale             bool
	ServeExpiredTTL        uint32
	DisableFallback        bool
	DisableFallbackIfMatch bool
	EnableParallelQuery    bool
	UseSystemHosts         bool
}

type RoutingConfig struct {
	Base
	Rules          jsonx.Value
	DomainStrategy Optional[string]
	Balancers      jsonx.Value
	Script         string
}

var (
	LogSpec     *TypeSpec
	APISpec     *TypeSpec
	PolicySpec  *TypeSpec
	SystemSpec  *TypeSpec
	DNSSpec     *TypeSpec
	RoutingSpec *TypeSpec
)

func DNSQueryStrategies() []string {
	return []string{
		"", "useip", "use_ip", "use-ip",
		"useip4", "useipv4", "use_ip4", "use_ipv4", "use_ip_v4", "use-ip4", "use-ipv4", "use-ip-v4",
		"useip6", "useipv6", "use_ip6", "use_ipv6", "use_ip_v6", "use-ip6", "use-ipv6", "use-ip-v6",
		"usesys", "usesystem", "use_sys", "use_system", "use-sys", "use-system",
	}
}

func registerSegments() {
	LogSpec = MustRegister[LogConfig]("LogConfig", []FieldSpec{
		{Name: "access", GoName: "Access", Shape: ShapeScalar, Source: "infra/conf/log.go:19,36-41", Verified: true},
		{Name: "error", GoName: "Error", Shape: ShapeScalar, Source: "infra/conf/log.go:20,42-47", Verified: true},
		{Name: "logLevel", GoName: "LogLevel", Shape: ShapeScalar, Enum: []string{"debug", "info", "error", "none", "warning"}, EnumFold: true, EnumFallback: true, Source: "infra/conf/log.go:21,49-62；未知值回退 warning", Verified: true},
		{Name: "dnsLog", GoName: "DNSLog", Shape: ShapeScalar, Source: "infra/conf/log.go:22", Verified: true},
		{Name: "maskAddress", GoName: "MaskAddress", Shape: ShapeScalar, Source: "infra/conf/log.go:23", Verified: true},
	})
	APISpec = MustRegister[APIConfig]("APIConfig", []FieldSpec{
		{Name: "tag", GoName: "Tag", Shape: ShapeScalar, Required: true, Source: "infra/conf/api.go:17,23-25", Verified: true},
		// services 的合法值见 api.go:28-42；未知服务被静默忽略，不在此报错。
		{Name: "listen", GoName: "Listen", Shape: ShapeScalar, Source: "infra/conf/api.go:18", Verified: true},
		{Name: "services", GoName: "Services", Shape: ShapeRaw, Source: "infra/conf/api.go:19,28-42", Verified: true},
	})
	PolicySpec = MustRegister[PolicyConfig]("PolicyConfig", []FieldSpec{
		{Name: "levels", GoName: "Levels", Shape: ShapeRaw, Source: "infra/conf/policy.go:74", ConstraintSource: "infra/conf/policy.go:7-16,73-88；levels 为数字字符串键的 Policy 对象，值 8 键 handshake/connIdle/uplinkOnly/downlinkOnly/statsUserUplink/statsUserDownlink/statsUserOnline/bufferSize，null 值跳过", Verified: true},
		{Name: "system", GoName: "System", Shape: ShapeObject, Source: "infra/conf/policy.go:75", Verified: true},
	})
	SystemSpec = MustRegister[SystemPolicy]("SystemPolicy", []FieldSpec{
		{Name: "statsInboundUplink", GoName: "StatsInboundUplink", Shape: ShapeScalar, Source: "infra/conf/policy.go:56", Verified: true},
		{Name: "statsInboundDownlink", GoName: "StatsInboundDownlink", Shape: ShapeScalar, Source: "infra/conf/policy.go:57", Verified: true},
		{Name: "statsOutboundUplink", GoName: "StatsOutboundUplink", Shape: ShapeScalar, Source: "infra/conf/policy.go:58", Verified: true},
		{Name: "statsOutboundDownlink", GoName: "StatsOutboundDownlink", Shape: ShapeScalar, Source: "infra/conf/policy.go:59", Verified: true},
	})
	DNSSpec = MustRegister[DNSConfig]("DNSConfig", []FieldSpec{
		{Name: "servers", GoName: "Servers", Shape: ShapeRaw, Source: "infra/conf/dns.go:165；server 字段见 :19-36", Verified: true},
		{Name: "script", GoName: "Script", Shape: ShapeScalar, Source: "infra/conf/dns.go:166", Verified: true},
		{Name: "hosts", GoName: "Hosts", Shape: ShapeRaw, Source: "infra/conf/dns.go:167", ConstraintSource: "infra/conf/dns.go:180-214,248-270；hosts 为对象，键按 ParseDomainRule(Domain_Full) 解析，值为单个地址或地址数组（Address 可为域名/IP/env:），非对象报 invalid DNS hosts", Verified: true},
		{Name: "clientIp", GoName: "ClientIP", Shape: ShapeRaw, Source: "infra/conf/dns.go:168", Verified: true},
		{Name: "tag", GoName: "Tag", Shape: ShapeScalar, Source: "infra/conf/dns.go:169", Verified: true},
		{Name: "queryStrategy", GoName: "QueryStrategy", Shape: ShapeScalar, Enum: DNSQueryStrategies(), EnumFold: true, EnumFallback: true, Source: "infra/conf/dns.go:170,398-410；未知值回退 UseIP", Verified: true},
		{Name: "disableCache", GoName: "DisableCache", Shape: ShapeScalar, Source: "infra/conf/dns.go:171", Verified: true},
		{Name: "serveStale", GoName: "ServeStale", Shape: ShapeScalar, Source: "infra/conf/dns.go:172", Verified: true},
		{Name: "serveExpiredTTL", GoName: "ServeExpiredTTL", Shape: ShapeScalar, Source: "infra/conf/dns.go:173", Verified: true},
		{Name: "disableFallback", GoName: "DisableFallback", Shape: ShapeScalar, Source: "infra/conf/dns.go:174", Verified: true},
		{Name: "disableFallbackIfMatch", GoName: "DisableFallbackIfMatch", Shape: ShapeScalar, Source: "infra/conf/dns.go:175", Verified: true},
		{Name: "enableParallelQuery", GoName: "EnableParallelQuery", Shape: ShapeScalar, Source: "infra/conf/dns.go:176", Verified: true},
		{Name: "useSystemHosts", GoName: "UseSystemHosts", Shape: ShapeScalar, Source: "infra/conf/dns.go:177", Verified: true},
	})
	RoutingSpec = MustRegister[RoutingConfig]("RoutingConfig", []FieldSpec{
		{Name: "rules", GoName: "Rules", Shape: ShapeRaw, Source: "infra/conf/router.go:72", ConstraintSource: "infra/conf/router.go:127-160,167-221；元素 RawFieldRule 22 键，outboundTag 优先于 balancerTag（都空报错），domains 覆盖 domain，sourceIP 为空时回退 source；domain/ip/sourceIP 走 geodata 规则，port/network 走通用列表", Verified: true},
		{Name: "domainStrategy", GoName: "DomainStrategy", Shape: ShapeScalar, Enum: []string{"", "AsIs", "IPIfNonMatch", "IPOnDemand"}, EnumFold: true, EnumFallback: true, Source: "infra/conf/router.go:73,78-92；未知值回退 AsIs", Verified: true},
		{Name: "balancers", GoName: "Balancers", Shape: ShapeRaw, Source: "infra/conf/router.go:74", ConstraintSource: "infra/conf/router.go:16-25；元素 4 键 tag/selector/strategy/fallbackTag，strategy 为 type+settings；infra/conf/router_strategy.go:37,41,50,52 的 baselines/maxRTT/interval/timeout 使用 Duration（Go duration 字符串），此处按 Raw 原样保留", Verified: true},
		{Name: "script", GoName: "Script", Shape: ShapeScalar, Source: "infra/conf/router.go:75,97-99", Verified: true},
	})
}
