package app

import (
	"fmt"
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
)

// DuplicateOutbound 深拷贝一个出站，插入到源条目之后并返回新下标。
// tag 非空时生成未占用的 <tag>-copy / <tag>-copy-2；原 tag 为空则保持为空。
func (s *Session) DuplicateOutbound(index int) (int, error) {
	if index < 0 || index >= len(s.Working.Outbounds) {
		return 0, fmt.Errorf("outbound 不存在")
	}
	source := s.Working.Outbounds[index]
	encoded, err := serialization.EncodeOutbound(source)
	if err != nil {
		return 0, err
	}
	clonedValue := jsonx.Clone(encoded)
	cloned, err := serialization.DecodeOutbound(clonedValue)
	if err != nil {
		return 0, err
	}
	if tag, ok := cloned.Tag.Value(); ok && tag != "" {
		cloned.Tag.Set(uniqueTag(tag, s.OutboundTags()))
	}

	outbounds := s.Working.Outbounds
	outbounds = append(outbounds, nil)
	copy(outbounds[index+2:], outbounds[index+1:])
	outbounds[index+1] = cloned
	s.Working.Outbounds = outbounds
	s.MarkDirty()
	return index + 1, nil
}

func uniqueTag(source string, used []string) string {
	exists := func(tag string) bool {
		for _, candidate := range used {
			if candidate == tag {
				return true
			}
		}
		return false
	}
	candidate := source + "-copy"
	for n := 2; exists(candidate); n++ {
		candidate = fmt.Sprintf("%s-copy-%d", source, n)
	}
	return candidate
}

// TagReferences 描述删除一个带 tag 条目时可能受影响的本地引用。
type TagReferences struct {
	Rules     []string
	Balancers []string
}

func (r TagReferences) Empty() bool { return len(r.Rules) == 0 && len(r.Balancers) == 0 }

// ReferencesToTag 收集 routing 规则与 balancer 对指定方向 tag 的引用。
// outbound 目标与 fallbackTag 使用精确匹配；selector 按 Xray 语义做前缀匹配。
func (s *Session) ReferencesToTag(kind domain.ProtocolKind, tag string) TagReferences {
	var refs TagReferences
	if tag == "" {
		return refs
	}
	if s.Working.Routing != nil {
		if rules, ok := s.Working.Routing.Rules.(*jsonx.Array); ok {
			for i, item := range rules.Items {
				obj, ok := item.(*jsonx.Object)
				if !ok {
					continue
				}
				matched := false
				if kind == domain.ProtocolInbound {
					matched = stringListContains(rawJSONStringListField(obj, "inboundTag"), tag)
				} else {
					matched = rawJSONStringField(obj, "outboundTag") == tag
				}
				if !matched {
					continue
				}
				label := fmt.Sprintf("routing.rules[%d]", i)
				if ruleTag := rawJSONStringField(obj, "ruleTag"); ruleTag != "" {
					label += " (" + ruleTag + ")"
				}
				refs.Rules = append(refs.Rules, label)
			}
		}
	}
	if balancers := s.balancersArray(false); kind == domain.ProtocolOutbound && balancers != nil {
		for i, item := range balancers.Items {
			obj, ok := item.(*jsonx.Object)
			if !ok {
				continue
			}
			matched := rawJSONStringField(obj, "fallbackTag") == tag
			for _, selector := range rawJSONStringListField(obj, "selector") {
				if selector != "" && strings.HasPrefix(tag, selector) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			label := fmt.Sprintf("routing.balancers[%d]", i)
			if name := rawJSONStringField(obj, "tag"); name != "" {
				label += " (" + name + ")"
			}
			refs.Balancers = append(refs.Balancers, label)
		}
	}
	return refs
}

// PrefixBalancersForTag 返回 selector 可能把该 tag 纳入候选的 balancer 名称。
func (s *Session) PrefixBalancersForTag(tag string) []string {
	if tag == "" {
		return nil
	}
	var out []string
	if balancers := s.balancersArray(false); balancers != nil {
		for i, item := range balancers.Items {
			obj, ok := item.(*jsonx.Object)
			if !ok {
				continue
			}
			for _, selector := range rawJSONStringListField(obj, "selector") {
				if selector != "" && strings.HasPrefix(tag, selector) {
					name := rawJSONStringField(obj, "tag")
					if name == "" {
						name = fmt.Sprintf("[%d]", i)
					}
					out = append(out, name)
					break
				}
			}
		}
	}
	return out
}

func rawJSONStringListField(obj *jsonx.Object, key string) []string {
	for _, k := range obj.Keys {
		if !strings.EqualFold(k.Name, key) {
			continue
		}
		if str, ok := k.Value.(*jsonx.String); ok {
			return []string{str.Decoded}
		}
		array, ok := k.Value.(*jsonx.Array)
		if !ok {
			return nil
		}
		out := make([]string, 0, len(array.Items))
		for _, item := range array.Items {
			if str, ok := item.(*jsonx.String); ok {
				out = append(out, str.Decoded)
			}
		}
		return out
	}
	return nil
}

func stringListContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// VLESSClientsState 描述 inbound settings.clients 的存在状态。
type VLESSClientsState int

const (
	VLESSClientsMissing VLESSClientsState = iota
	VLESSClientsNull
	VLESSClientsEmpty
	VLESSClientsNonEmpty
)

// VLESSClientsOverrideActive 判断 clients 非 null 且同时存在 users 键。
// 空数组也属于显式覆盖；界面据此提示 users 不会生效。
func (s *Session) VLESSClientsOverrideActive(index int) bool {
	state := s.VLESSClientsState(index)
	if state != VLESSClientsEmpty && state != VLESSClientsNonEmpty {
		return false
	}
	obj := s.vlessInboundSettingsObject(index)
	if obj == nil {
		return false
	}
	for _, field := range obj.Keys {
		if strings.EqualFold(field.Name, "users") {
			return true
		}
	}
	return false
}

func (s *Session) vlessInboundSettingsObject(index int) *jsonx.Object {
	if index < 0 || index >= len(s.Working.Inbounds) {
		return nil
	}
	in := s.Working.Inbounds[index]
	if !strings.EqualFold(in.Protocol, "vless") || in.Settings == nil || in.Settings.VLESS == nil {
		return nil
	}
	encoded, err := serialization.EncodeInbound(in)
	if err != nil {
		return nil
	}
	obj, ok := encoded.(*jsonx.Object)
	if !ok {
		return nil
	}
	return jsonObjectField(obj, "settings", false)
}

// VLESSClientsState 返回 clients 键状态；非 VLESS 或没有 settings 时为 missing。
func (s *Session) VLESSClientsState(index int) VLESSClientsState {
	obj := s.vlessInboundSettingsObject(index)
	if obj == nil {
		return VLESSClientsMissing
	}
	for _, field := range obj.Keys {
		if !strings.EqualFold(field.Name, "clients") {
			continue
		}
		if field.Value == nil {
			return VLESSClientsNull
		}
		if _, ok := field.Value.(*jsonx.Null); ok {
			return VLESSClientsNull
		}
		array, ok := field.Value.(*jsonx.Array)
		if !ok {
			return VLESSClientsNonEmpty
		}
		if len(array.Items) == 0 {
			return VLESSClientsEmpty
		}
		return VLESSClientsNonEmpty
	}
	return VLESSClientsMissing
}
