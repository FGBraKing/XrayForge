package domain

import (
	"testing"

	"XrayForge/internal/jsonx"
)

func tagObject(tag string) *jsonx.Object {
	return &jsonx.Object{Keys: []jsonx.Key{{Name: "tag", Value: &jsonx.String{Raw: `"` + tag + `"`, Decoded: tag}}}}
}

func TestTagIndexCoversAllSources(t *testing.T) {
	cfg := &Config{
		Inbounds:  []*Inbound{{Tag: NewOptional("in")}},
		Outbounds: []*Outbound{{Tag: NewOptional("out")}},
		API:       &APIConfig{Tag: "api-tag"},
		DNS: &DNSConfig{
			Tag:     "dns-global",
			Servers: &jsonx.Array{Items: []jsonx.Value{tagObject("dns-server")}},
		},
	}
	index := BuildTagIndex(cfg)

	cases := []struct {
		tag    string
		source TagSource
		path   string
	}{
		{"in", TagInbound, "$.inbounds[0].tag"},
		{"out", TagOutbound, "$.outbounds[0].tag"},
		{"api-tag", TagAPI, "$.api.tag"},
		{"dns-global", TagDNS, "$.dns.tag"},
		{"dns-server", TagDNSServer, "$.dns.servers[0].tag"},
	}
	for _, tc := range cases {
		ref, ok := index.Declared(tc.tag)
		if !ok {
			t.Errorf("标签 %s 未登记", tc.tag)
			continue
		}
		if ref.Source != tc.source || ref.Path != tc.path {
			t.Errorf("标签 %s = %v/%s，want %v/%s", tc.tag, ref.Source, ref.Path, tc.source, tc.path)
		}
	}

	// 未声明的 "api" 与 legacy reverse 标签不得再被隐式登记。
	for _, tag := range []string{"api", "bridge", "portal"} {
		if _, ok := index.Declared(tag); ok {
			t.Errorf("标签 %s 不应被隐式登记", tag)
		}
	}

	inbound := index.InboundLike()
	for _, tag := range []string{"in", "api-tag", "dns-global", "dns-server"} {
		if !hasTagRef(inbound, tag) {
			t.Errorf("InboundLike 缺少 %s", tag)
		}
	}
	if hasTagRef(inbound, "out") {
		t.Error("InboundLike 不应包含纯出站标签")
	}

	outbound := index.OutboundLike()
	for _, tag := range []string{"out", "api-tag"} {
		if !hasTagRef(outbound, tag) {
			t.Errorf("OutboundLike 缺少 %s", tag)
		}
	}
	if hasTagRef(outbound, "in") || hasTagRef(outbound, "dns-server") {
		t.Error("OutboundLike 不应包含入站/DNS 客户端标签")
	}
}

func hasTagRef(refs []TagRef, tag string) bool {
	for _, ref := range refs {
		if ref.Tag == tag {
			return true
		}
	}
	return false
}
