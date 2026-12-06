package serialization

import (
	"os"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

func TestProtocolPositiveExamples(t *testing.T) {
	data, err := os.ReadFile("testdata/protocols.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	root, err := jsonx.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	arr := root.(*jsonx.Array)
	if len(arr.Items) < 15 {
		t.Fatalf("协议正例数量不足: %d", len(arr.Items))
	}
	seen := map[string]bool{}
	for i, item := range arr.Items {
		obj := item.(*jsonx.Object)
		kind := stringField(t, obj, "kind")
		protocol := stringField(t, obj, "protocol")
		valueKey := findKey(obj, "value")
		if valueKey == nil {
			t.Fatalf("第 %d 个样本缺少 value", i)
		}
		cfg := &domain.Config{}
		if kind == "inbound" {
			in, err := DecodeInbound(valueKey.Value)
			if err != nil {
				t.Fatalf("%s %s decode: %v", kind, protocol, err)
			}
			cfg.Inbounds = []*domain.Inbound{in}
		} else {
			out, err := decodeOutbound(valueKey.Value)
			if err != nil {
				t.Fatalf("%s %s decode: %v", kind, protocol, err)
			}
			cfg.Outbounds = []*domain.Outbound{out}
		}
		out, err := Encode(cfg)
		if err != nil {
			t.Fatalf("%s %s encode: %v", kind, protocol, err)
		}
		outObj := out.(*jsonx.Object)
		listKey := "inbounds"
		if kind == "outbound" {
			listKey = "outbounds"
		}
		encodedEntry := firstArrayItem(t, outObj, listKey)
		if !jsonx.Equal(valueKey.Value, encodedEntry) {
			t.Errorf("%s %s 正例往返不等价", kind, protocol)
		}
		seen[kind+":"+protocol] = true
	}
	required := []string{
		"inbound:socks", "inbound:http", "inbound:vless", "inbound:trojan",
		"inbound:dokodemo-door", "inbound:mixed", "inbound:tunnel",
		"outbound:freedom", "outbound:direct", "outbound:blackhole", "outbound:block",
		"outbound:socks", "outbound:http", "outbound:vless", "outbound:trojan",
		"inbound:vmess", "outbound:vmess", "inbound:shadowsocks", "outbound:shadowsocks",
	}
	for _, id := range required {
		if !seen[id] {
			t.Errorf("缺少协议正例 %s", id)
		}
	}
}

func decodeOutbound(v jsonx.Value) (*domain.Outbound, error) {
	cfg, err := Decode(&jsonx.Object{Keys: []jsonx.Key{{
		Name: "outbounds", Value: &jsonx.Array{Items: []jsonx.Value{v}},
	}}})
	if err != nil {
		return nil, err
	}
	return cfg.Outbounds[0], nil
}

func stringField(t *testing.T, obj *jsonx.Object, name string) string {
	t.Helper()
	k := findKey(obj, name)
	if k == nil {
		t.Fatalf("缺少字段 %s", name)
	}
	return k.Value.(*jsonx.String).Decoded
}

func findKey(obj *jsonx.Object, name string) *jsonx.Key {
	for i := range obj.Keys {
		if obj.Keys[i].Name == name {
			return &obj.Keys[i]
		}
	}
	return nil
}

func firstArrayItem(t *testing.T, obj *jsonx.Object, name string) jsonx.Value {
	t.Helper()
	k := findKey(obj, name)
	if k == nil {
		t.Fatalf("输出缺少 %s", name)
	}
	arr := k.Value.(*jsonx.Array)
	if len(arr.Items) != 1 {
		t.Fatalf("%s 条目数 = %d", name, len(arr.Items))
	}
	return arr.Items[0]
}
