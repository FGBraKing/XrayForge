package tui

import (
	"reflect"
	"strconv"

	"XrayForge/internal/domain"
)

// protocolFormSpec 返回已支持协议的 settings 声明表与当前强类型值。
func protocolFormSpec(kind domain.ProtocolKind, protocol string, settings any) (*domain.TypeSpec, reflect.Value) {
	if settings == nil {
		return nil, reflect.Value{}
	}
	value := reflect.ValueOf(settings)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return nil, reflect.Value{}
	}
	wrapper := value.Elem()
	for i := 0; i < wrapper.NumField(); i++ {
		field := wrapper.Type().Field(i)
		if field.Name == "Base" || field.Name == "Raw" {
			continue
		}
		ptr := wrapper.Field(i)
		if ptr.Kind() != reflect.Pointer || ptr.IsNil() {
			continue
		}
		spec, ok := domain.SpecOf(ptr.Elem().Type())
		if ok {
			return spec, ptr.Elem()
		}
	}
	return nil, reflect.Value{}
}

func inboundProtocolSettings(in *domain.Inbound) any {
	if in.Settings == nil {
		return nil
	}
	return in.Settings
}

func outboundProtocolSettings(out *domain.Outbound) any {
	if out.Settings == nil {
		return nil
	}
	return out.Settings
}

// setProtocolPort 接受数字或字符串形式的 PortList；非法文本保留为字符串，由校验报告。
func setProtocolPort(in *domain.Inbound, text string) {
	if text == "" {
		in.Port.Unset()
		return
	}
	if n, err := strconv.Atoi(text); err == nil {
		in.SetPortNumber(n)
		return
	}
	in.Port.Set(domain.NewRawString(text))
}
