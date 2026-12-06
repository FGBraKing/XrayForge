package validation

import (
	"reflect"

	"XrayForge/internal/domain"
)

// walkKnownStructs 遍历已建立强类型声明的段、协议 settings、stream 与 sniffing。
// 未展开的 Raw 子结构不进入；它们由专门规则按需检查。
func walkKnownStructs(cfg *domain.Config, visit func(reflect.Value, *domain.TypeSpec, *domain.Cursor)) {
	root := &domain.Cursor{}
	if cfg.Log != nil {
		visit(reflect.ValueOf(cfg.Log).Elem(), domain.LogSpec, root.Field("log"))
	}
	if cfg.API != nil {
		visit(reflect.ValueOf(cfg.API).Elem(), domain.APISpec, root.Field("api"))
	}
	if cfg.DNS != nil {
		visit(reflect.ValueOf(cfg.DNS).Elem(), domain.DNSSpec, root.Field("dns"))
	}
	if cfg.Routing != nil {
		visit(reflect.ValueOf(cfg.Routing).Elem(), domain.RoutingSpec, root.Field("routing"))
	}
	if cfg.Policy != nil && cfg.Policy.System != nil {
		visit(reflect.ValueOf(cfg.Policy.System).Elem(), domain.SystemSpec, root.Field("policy").Field("system"))
	}

	for i, in := range cfg.Inbounds {
		cur := root.Field("inbounds").Index(i)
		if stream, ok := optionalPointer(in.Stream); ok {
			visit(reflect.ValueOf(stream).Elem(), domain.StreamSettingsSpec, cur.Field("streamSettings"))
		}
		if sniffing, ok := optionalPointer(in.Sniffing); ok {
			visit(reflect.ValueOf(sniffing).Elem(), domain.SniffingSpec, cur.Field("sniffing"))
		}
		if in.Settings != nil {
			settings := in.Settings
			switch {
			case settings.VLESS != nil:
				visit(reflect.ValueOf(settings.VLESS).Elem(), domain.VLESSInboundSpec, cur.Field("settings"))
			case settings.Socks != nil:
				visit(reflect.ValueOf(settings.Socks).Elem(), domain.SocksInboundSpec, cur.Field("settings"))
			case settings.HTTP != nil:
				visit(reflect.ValueOf(settings.HTTP).Elem(), domain.HTTPInboundSpec, cur.Field("settings"))
			case settings.Trojan != nil:
				visit(reflect.ValueOf(settings.Trojan).Elem(), domain.TrojanInboundSpec, cur.Field("settings"))
			case settings.Dokodemo != nil:
				visit(reflect.ValueOf(settings.Dokodemo).Elem(), domain.DokodemoSpec, cur.Field("settings"))
			case settings.VMess != nil:
				visit(reflect.ValueOf(settings.VMess).Elem(), domain.VMessInboundSpec, cur.Field("settings"))
			case settings.Shadowsocks != nil:
				visit(reflect.ValueOf(settings.Shadowsocks).Elem(), domain.ShadowsocksInboundSpec, cur.Field("settings"))
			}
		}
	}

	for i, out := range cfg.Outbounds {
		cur := root.Field("outbounds").Index(i)
		if stream, ok := optionalPointer(out.Stream); ok {
			visit(reflect.ValueOf(stream).Elem(), domain.StreamSettingsSpec, cur.Field("streamSettings"))
		}
		if out.Settings == nil {
			continue
		}
		settings := out.Settings
		switch {
		case settings.Socks != nil:
			visit(reflect.ValueOf(settings.Socks).Elem(), domain.SocksOutboundSpec, cur.Field("settings"))
		case settings.HTTP != nil:
			visit(reflect.ValueOf(settings.HTTP).Elem(), domain.HTTPOutboundSpec, cur.Field("settings"))
		case settings.Trojan != nil:
			visit(reflect.ValueOf(settings.Trojan).Elem(), domain.TrojanOutboundSpec, cur.Field("settings"))
		case settings.VLESS != nil:
			visit(reflect.ValueOf(settings.VLESS).Elem(), domain.VLESSOutboundSpec, cur.Field("settings"))
		case settings.VMess != nil:
			visit(reflect.ValueOf(settings.VMess).Elem(), domain.VMessOutboundSpec, cur.Field("settings"))
		case settings.Shadowsocks != nil:
			visit(reflect.ValueOf(settings.Shadowsocks).Elem(), domain.ShadowsocksOutboundSpec, cur.Field("settings"))
		case settings.Freedom != nil:
			visit(reflect.ValueOf(settings.Freedom).Elem(), domain.FreedomSpec, cur.Field("settings"))
		case settings.Blackhole != nil:
			visit(reflect.ValueOf(settings.Blackhole).Elem(), domain.BlackholeSpec, cur.Field("settings"))
		}
	}
}

func optionalPointer[T any](opt domain.Optional[*T]) (*T, bool) {
	v, ok := opt.Value()
	return v, ok && v != nil
}

func baseOfValue(v reflect.Value) *domain.Base {
	return v.FieldByName("Base").Addr().Interface().(*domain.Base)
}

func hasOrder(base *domain.Base, name string) bool {
	for _, ordered := range base.Order {
		if ordered == name {
			return true
		}
	}
	return false
}
