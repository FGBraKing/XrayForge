package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
)

func TestDanglingDNSTagBothExamples(t *testing.T) {
	base := `{"dns":{"servers":[{"tag":"dns-remote"}]},"outbounds":[{"protocol":"freedom","tag":"direct"}]`
	dangling := decodeCfg(t, base+`,"routing":{"rules":[{"outboundTag":"direct"}]}}`)
	is, ok := issueAt(NewEngine().ValidateLocal(dangling), "reference.dangling_dns_tag", "$.dns.servers[0].tag")
	if !ok || is.Severity != SeverityInfo {
		t.Fatalf("未被引用的 DNS 客户端标签应给 info: %#v", NewEngine().ValidateLocal(dangling))
	}

	referenced := decodeCfg(t, base+`,"routing":{"rules":[{"inboundTag":["dns-remote"],"outboundTag":"direct"}]}}`)
	if issues := NewEngine().ValidateLocal(referenced); hasCode(issues, "reference.dangling_dns_tag") {
		t.Fatalf("有 inboundTag 引用时不应提示: %#v", issues)
	}
}

func TestAPIBuiltinNameHandled(t *testing.T) {
	cfg := decodeCfg(t, `{
	  "inbounds":[{"protocol":"socks","tag":"socks-in","port":1080}],
	  "outbounds":[{"protocol":"freedom","tag":"direct"}],
	  "routing":{"rules":[{"inboundTag":["api"],"outboundTag":"api"},{"inboundTag":["socks-in"],"outboundTag":"direct"}]}
	}`)
	issues := NewEngine().ValidateLocal(cfg)
	if hasCode(issues, "reference.unknown_inbound_tag") || hasCode(issues, "reference.unknown_outbound_tag") {
		t.Fatalf("官方样本的 api 兼容名不应报未知引用: %#v", issues)
	}
	ref, ok := domain.BuildTagIndex(cfg).Declared("api")
	if !ok || ref.Source != domain.TagAPILegacyCompat || ref.Path != "$" {
		t.Fatalf("api 兼容条目未显式登记: %#v %v", ref, ok)
	}
}

// TestOfficialSamplesNoFalseReferenceIssues 是 M8 的误报守护：96 个可解析官方样本
// 不得产生 error 级 reference.* 问题。dangling 是 info 级提示，不算误报，单独计数。
func TestOfficialSamplesNoFalseReferenceIssues(t *testing.T) {
	root := filepath.Join("..", "serialization", "testdata", "configs")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	invalidUpstream := map[string]bool{
		"VLESS-GRPC__client.jsonc":               true,
		"Trojan-gRPC-Caddy2_Nginx__client.jsonc": true,
	}
	// 上游模板缺陷：routing 引用 "proxy"，但 outbounds 未声明任何 tag（地址仍是
	// {{ protal.address }} 占位符）。M8 之前该样本同样报 unknown_outbound_tag，
	// 与引用图改动无关；记录为例外，避免掩盖真正的回归。
	knownSampleDefects := map[string]bool{
		"ReverseProxy__Shadowsocks-2022__client.jsonc": true,
	}
	checked, dangling := 0, 0
	for _, entry := range entries {
		if invalidUpstream[entry.Name()] || !strings.HasSuffix(entry.Name(), ".jsonc") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		value, err := jsonx.Parse(src)
		if err != nil {
			t.Errorf("%s 解析失败: %v", entry.Name(), err)
			continue
		}
		cfg, err := serialization.Decode(value)
		if err != nil {
			t.Errorf("%s 解码失败: %v", entry.Name(), err)
			continue
		}
		checked++
		for _, is := range NewEngine().ValidateLocal(cfg) {
			if !strings.HasPrefix(is.Code, "reference.") {
				continue
			}
			if is.Severity == SeverityError && !knownSampleDefects[entry.Name()] {
				t.Errorf("%s: 官方样本出现引用误报 %s %s", entry.Name(), is.Code, is.Path)
			}
			if is.Code == "reference.dangling_dns_tag" {
				dangling++
			}
		}
	}
	if checked != 96 {
		t.Errorf("可解析样本数 = %d，want 96", checked)
	}
	t.Logf("已检查 %d 个样本，dangling info %d 条", checked, dangling)
}
