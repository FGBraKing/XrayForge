package domain

import "testing"

func TestProtocolNamesShareInfoRegistry(t *testing.T) {
	for _, kind := range []ProtocolKind{ProtocolInbound, ProtocolOutbound} {
		names := ProtocolNames(kind)
		if len(names) == 0 {
			t.Fatalf("kind %d 的协议清单为空", kind)
		}
		seen := map[string]bool{}
		for _, name := range names {
			if seen[name] {
				t.Errorf("kind %d 协议名重复: %s", kind, name)
			}
			seen[name] = true
			info, ok := ProtocolInfoFor(kind, name)
			if !ok || info.Name != name || info.Source == "" {
				t.Errorf("kind %d 协议 %q 与信息登记不一致: %#v, %v", kind, name, info, ok)
			}
		}
	}
	if _, ok := ProtocolInfoFor(ProtocolInbound, "not-a-protocol"); ok {
		t.Error("未知协议不应命中清单")
	}
}
