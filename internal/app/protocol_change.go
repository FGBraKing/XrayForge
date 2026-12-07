package app

import (
	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
)

// ChangeInboundProtocol 保留旧 settings 原始值；新协议能解析时建立强类型视图，
// 否则继续以 Raw 透传，任何情况下都不丢弃原数据。
func (s *Session) ChangeInboundProtocol(index int, protocol string) {
	if index < 0 || index >= len(s.Working.Inbounds) {
		return
	}
	in := s.Working.Inbounds[index]
	raw := inboundRawSettings(in.Settings)
	// 新条目没有 Raw；用空对象建立新协议的强类型视图，否则表单无字段可编辑。
	if raw == nil {
		raw = &jsonx.Object{}
	}
	in.Protocol = protocol
	in.Settings = &domain.InboundSettings{Raw: raw}
	if obj, ok := raw.(*jsonx.Object); ok {
		if decoded, err := serialization.DecodeInboundSettings(obj, protocol); err == nil {
			in.Settings = decoded
		}
	}
	s.Dirty = true
}

func (s *Session) ChangeOutboundProtocol(index int, protocol string) {
	if index < 0 || index >= len(s.Working.Outbounds) {
		return
	}
	out := s.Working.Outbounds[index]
	raw := outboundRawSettings(out.Settings)
	if raw == nil {
		raw = &jsonx.Object{}
	}
	out.Protocol = protocol
	out.Settings = &domain.OutboundSettings{Raw: raw}
	if obj, ok := raw.(*jsonx.Object); ok {
		if decoded, err := serialization.DecodeOutboundSettings(obj, protocol); err == nil {
			out.Settings = decoded
		}
	}
	s.Dirty = true
}

func inboundRawSettings(settings *domain.InboundSettings) jsonx.Value {
	if settings != nil && settings.Raw != nil {
		return settings.Raw
	}
	return nil
}

func outboundRawSettings(settings *domain.OutboundSettings) jsonx.Value {
	if settings != nil && settings.Raw != nil {
		return settings.Raw
	}
	return nil
}
