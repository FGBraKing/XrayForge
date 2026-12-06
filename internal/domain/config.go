package domain

import (
	"reflect"
	"strconv"

	"XrayForge/internal/jsonx"
)

// Config 是顶层配置。未建模的段进 Base.Extra 原样保留。
type Config struct {
	Base
	Inbounds  []*Inbound
	Outbounds []*Outbound
}

type Inbound struct {
	Base
	Listen   Optional[string]
	Port     Optional[jsonx.Value]
	Protocol string
	Settings *InboundSettings
	Stream   Optional[*StreamSettings]
	Tag      Optional[string]
}

type Outbound struct {
	Base
	Protocol string
	Settings *OutboundSettings
	Tag      Optional[string]
	Stream   Optional[*StreamSettings]
}

// InboundSettings 按协议分派；Known=false 时 Raw 保存完整 settings 值。
type InboundSettings struct {
	Base
	VLESS *VLESSInboundSettings
	Raw   jsonx.Value
}

type OutboundSettings struct {
	Base
	Raw jsonx.Value
}

type VLESSInboundSettings struct {
	Base
	Users      jsonx.Value
	Clients    jsonx.Value
	Decryption Optional[string]
	Fallbacks  jsonx.Value
}

// StreamSettings 只声明 M0.5 用到的字段；其余键进 Extra。
type StreamSettings struct {
	Base
	Network  Optional[string]
	Security Optional[string]
}

var (
	ConfigSpec           *TypeSpec
	InboundSpec          *TypeSpec
	OutboundSpec         *TypeSpec
	InboundSettingsSpec  *TypeSpec
	OutboundSettingsSpec *TypeSpec
	VLESSInboundSpec     *TypeSpec
	StreamSettingsSpec   *TypeSpec
)

func init() {
	ConfigSpec = MustRegister[Config]("Config", []FieldSpec{
		{Name: "inbounds", GoName: "Inbounds", Shape: ShapeArray, Source: "infra/conf/xray.go", Verified: true},
		{Name: "outbounds", GoName: "Outbounds", Shape: ShapeArray, Source: "infra/conf/xray.go", Verified: true},
	})
	InboundSpec = MustRegister[Inbound]("Inbound", []FieldSpec{
		{Name: "listen", GoName: "Listen", Shape: ShapeScalar, Source: "infra/conf/xray.go", Verified: true},
		{Name: "port", GoName: "Port", Shape: ShapeRaw, Source: "infra/conf/xray.go", Verified: true},
		{Name: "protocol", GoName: "Protocol", Shape: ShapeScalar, Required: true, Source: "infra/conf/xray.go", Verified: true},
		{Name: "settings", GoName: "Settings", Shape: ShapeSettings, Source: "infra/conf/xray.go", Verified: true},
		{Name: "streamSettings", GoName: "Stream", Shape: ShapeObject, Source: "infra/conf/xray.go", Verified: true},
		{Name: "tag", GoName: "Tag", Shape: ShapeScalar, Source: "infra/conf/xray.go", Verified: true},
	})
	OutboundSpec = MustRegister[Outbound]("Outbound", []FieldSpec{
		{Name: "protocol", GoName: "Protocol", Shape: ShapeScalar, Required: true, Source: "infra/conf/xray.go", Verified: true},
		{Name: "settings", GoName: "Settings", Shape: ShapeSettings, Source: "infra/conf/xray.go", Verified: true},
		{Name: "tag", GoName: "Tag", Shape: ShapeScalar, Source: "infra/conf/xray.go", Verified: true},
		{Name: "streamSettings", GoName: "Stream", Shape: ShapeObject, Source: "infra/conf/xray.go", Verified: true},
	})
	InboundSettingsSpec = MustRegister[InboundSettings]("InboundSettings", []FieldSpec{
		{Name: "vless", GoName: "VLESS", Shape: ShapeObject},
		{Name: "raw", GoName: "Raw", Shape: ShapeRaw},
	})
	OutboundSettingsSpec = MustRegister[OutboundSettings]("OutboundSettings", []FieldSpec{
		{Name: "raw", GoName: "Raw", Shape: ShapeRaw},
	})
	VLESSInboundSpec = MustRegister[VLESSInboundSettings]("VLESSInboundSettings", []FieldSpec{
		{Name: "users", GoName: "Users", Shape: ShapeArray, Source: "infra/conf/vless.go:30", Verified: false},
		{Name: "clients", GoName: "Clients", Shape: ShapeArray, Source: "infra/conf/vless.go:31", Verified: false},
		{Name: "decryption", GoName: "Decryption", Shape: ShapeScalar, Source: "infra/conf/vless.go:32", Verified: true},
		{Name: "fallbacks", GoName: "Fallbacks", Shape: ShapeArray, Source: "infra/conf/vless.go:33", Verified: false},
	})
	StreamSettingsSpec = MustRegister[StreamSettings]("StreamSettings", []FieldSpec{
		{Name: "network", GoName: "Network", Shape: ShapeScalar, Source: "infra/conf/transport_internet.go", Verified: true},
		{Name: "security", GoName: "Security", Shape: ShapeScalar, Source: "infra/conf/transport_internet.go", Verified: true},
	})
}

// KnownInboundProtocol 判断协议是否已建立表单模型。
func KnownInboundProtocol(protocol string) bool { return protocol == "vless" }

// ProtocolExists 判断协议名是否存在于 26.11.9 的 loader 清单。
// 切片只覆盖已核实会在示例中出现的协议，M1 必须补全清单。
func ProtocolExists(protocol string) bool {
	switch protocol {
	case "vless", "vmess", "trojan", "shadowsocks", "socks", "http", "dokodemo-door",
		"freedom", "blackhole", "wireguard", "hysteria", "masque", "tun", "loopback",
		"dns", "shadowsocks2022":
		return true
	default:
		return false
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
