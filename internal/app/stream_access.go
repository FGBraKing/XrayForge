package app

import (
	"errors"
	"reflect"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
)

// ProtocolSettingsJSON 返回完整 settings Raw，供复杂子结构的整体 JSON 编辑。
func (s *Session) ProtocolSettingsJSON(kind domain.ProtocolKind, index int) string {
	var raw jsonx.Value
	if kind == domain.ProtocolInbound {
		if index >= 0 && index < len(s.Working.Inbounds) && s.Working.Inbounds[index].Settings != nil {
			raw = s.Working.Inbounds[index].Settings.Raw
		}
	} else if index >= 0 && index < len(s.Working.Outbounds) && s.Working.Outbounds[index].Settings != nil {
		raw = s.Working.Outbounds[index].Settings.Raw
	}
	if raw == nil {
		return "{}"
	}
	return string(jsonx.Stringify(raw))
}

// SetProtocolSettingsJSON 替换 settings Raw，并按当前协议重建可编辑强类型视图。
func (s *Session) SetProtocolSettingsJSON(kind domain.ProtocolKind, index int, raw string) error {
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	if _, ok := v.(*jsonx.Object); !ok {
		return errors.New("settings 必须是 JSON 对象")
	}
	if kind == domain.ProtocolInbound {
		if index < 0 || index >= len(s.Working.Inbounds) {
			return errors.New("inbound 不存在")
		}
		protocol := s.Working.Inbounds[index].Protocol
		decoded, err := serialization.DecodeInboundSettings(v, protocol)
		if err != nil {
			decoded = &domain.InboundSettings{Raw: v}
		}
		s.Working.Inbounds[index].Settings = decoded
	} else {
		if index < 0 || index >= len(s.Working.Outbounds) {
			return errors.New("outbound 不存在")
		}
		protocol := s.Working.Outbounds[index].Protocol
		decoded, err := serialization.DecodeOutboundSettings(v, protocol)
		if err != nil {
			decoded = &domain.OutboundSettings{Raw: v}
		}
		s.Working.Outbounds[index].Settings = decoded
	}
	s.Dirty = true
	return nil
}

// ExistingStreamSettings 只读获取；未配置时返回 nil，不创建空段。
func (s *Session) ExistingStreamSettings(kind domain.ProtocolKind, index int) *domain.StreamSettings {
	if kind == domain.ProtocolInbound {
		if index < 0 || index >= len(s.Working.Inbounds) {
			return nil
		}
		stream, _ := s.Working.Inbounds[index].Stream.Value()
		return stream
	}
	if index < 0 || index >= len(s.Working.Outbounds) {
		return nil
	}
	stream, _ := s.Working.Outbounds[index].Stream.Value()
	return stream
}

func (s *Session) StreamSettings(kind domain.ProtocolKind, index int) *domain.StreamSettings {
	if existing := s.ExistingStreamSettings(kind, index); existing != nil {
		return existing
	}
	var current domain.Optional[*domain.StreamSettings]
	if kind == domain.ProtocolInbound {
		if index < 0 || index >= len(s.Working.Inbounds) {
			return nil
		}
		current = s.Working.Inbounds[index].Stream
	} else {
		if index < 0 || index >= len(s.Working.Outbounds) {
			return nil
		}
		current = s.Working.Outbounds[index].Stream
	}
	if stream, ok := current.Value(); ok && stream != nil {
		return stream
	}
	stream := &domain.StreamSettings{}
	current.Set(stream)
	if kind == domain.ProtocolInbound {
		s.Working.Inbounds[index].Stream = current
	} else {
		s.Working.Outbounds[index].Stream = current
	}
	s.Dirty = true
	return stream
}

func (s *Session) StreamRaw(kind domain.ProtocolKind, index int, field string) string {
	stream := s.ExistingStreamSettings(kind, index)
	if stream == nil {
		return ""
	}
	spec, ok := domain.StreamSettingsSpec.Field(field)
	if !ok || spec.Shape != domain.ShapeRaw {
		return ""
	}
	value := reflect.ValueOf(stream).Elem().FieldByName(spec.GoName)
	if !value.IsValid() || value.IsNil() {
		return ""
	}
	raw, ok := value.Interface().(jsonx.Value)
	if !ok {
		return ""
	}
	return string(jsonx.Stringify(raw))
}

func (s *Session) SetStreamRaw(kind domain.ProtocolKind, index int, field, raw string) error {
	stream := s.StreamSettings(kind, index)
	if stream == nil {
		return errors.New("streamSettings 不可用")
	}
	spec, ok := domain.StreamSettingsSpec.Field(field)
	if !ok || spec.Shape != domain.ShapeRaw {
		return errors.New("不是可编辑的 Raw 字段")
	}
	value := reflect.ValueOf(stream).Elem().FieldByName(spec.GoName)
	if raw == "" {
		value.SetZero()
		s.Dirty = true
		return nil
	}
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	value.Set(reflect.ValueOf(v))
	s.Dirty = true
	return nil
}
