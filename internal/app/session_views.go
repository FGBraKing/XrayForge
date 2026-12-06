package app

import (
	"strings"

	"XrayForge/internal/jsonx"
)

// ImportSummary 是导入确认页的摘要数据。
type ImportSummary struct {
	Inbounds  int
	Outbounds int
	Rules     int
	Comments  int
	Unknown   int
}

func (s *Session) ImportSummary() ImportSummary {
	summary := ImportSummary{
		Inbounds: len(s.Working.Inbounds), Outbounds: len(s.Working.Outbounds),
		Comments: jsonx.CountComments(s.source), Unknown: len(s.Working.Extra),
	}
	if s.Working.Routing != nil {
		if arr, ok := s.Working.Routing.Rules.(*jsonx.Array); ok {
			summary.Rules = len(arr.Items)
		}
	}
	return summary
}

// RoutingRuleView 是路由列表所需的只读摘要。
type RoutingRuleView struct {
	Index  int
	Target string
	JSON   string
}

func (s *Session) RoutingRules() []RoutingRuleView {
	if s.Working.Routing == nil {
		return nil
	}
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok {
		return nil
	}
	out := make([]RoutingRuleView, 0, len(arr.Items))
	for i, item := range arr.Items {
		view := RoutingRuleView{Index: i, JSON: string(jsonx.Stringify(item))}
		if obj, ok := item.(*jsonx.Object); ok {
			view.Target = rawJSONStringField(obj, "outboundTag")
			if view.Target == "" {
				view.Target = rawJSONStringField(obj, "balancerTag")
			}
		}
		out = append(out, view)
	}
	return out
}

func (s *Session) RoutingBalancerCount() int {
	if s.Working.Routing == nil {
		return 0
	}
	if arr, ok := s.Working.Routing.Balancers.(*jsonx.Array); ok {
		return len(arr.Items)
	}
	return 0
}

func (s *Session) MoveRoutingRule(index, delta int) bool {
	if s.Working.Routing == nil {
		return false
	}
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok {
		return false
	}
	target := index + delta
	if index < 0 || target < 0 || target >= len(arr.Items) {
		return false
	}
	arr.Items[index], arr.Items[target] = arr.Items[target], arr.Items[index]
	s.Dirty = true
	return true
}

func (s *Session) DNSJSON() string {
	if s.Working.DNS == nil {
		return ""
	}
	return string(jsonx.Stringify(s.Working.DNS.Servers))
}

func (s *Session) DNSserverCount() int {
	if s.Working.DNS == nil {
		return 0
	}
	if arr, ok := s.Working.DNS.Servers.(*jsonx.Array); ok {
		return len(arr.Items)
	}
	return 0
}

// ExtraSegmentView 标记未建模顶层段的界面状态。
type ExtraSegmentView struct {
	Key   string
	State string // removed / empty / raw
}

func (s *Session) ExtraSegments() []ExtraSegmentView {
	var out []ExtraSegmentView
	for _, raw := range s.Working.Extra {
		switch raw.Key {
		case "reverse":
			if _, ok := raw.Value.(*jsonx.Null); ok {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "empty"})
			} else {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "removed"})
			}
		case "transport":
			if obj, ok := raw.Value.(*jsonx.Object); ok && len(obj.Keys) == 0 {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "empty"})
			} else {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "removed"})
			}
		case "metrics", "stats":
			out = append(out, ExtraSegmentView{Key: raw.Key, State: "raw"})
		}
	}
	return out
}

func rawJSONStringField(obj *jsonx.Object, key string) string {
	for _, k := range obj.Keys {
		if strings.EqualFold(k.Name, key) {
			if str, ok := k.Value.(*jsonx.String); ok {
				return str.Decoded
			}
		}
	}
	return ""
}
