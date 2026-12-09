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

// TestAPICompatNameRemoved 锁定 OQ-29 的严格对齐：未声明 api 段时，"api" 既不是
// 合法入站标签也不是合法出站目标，引用图不得再隐式登记该兼容名。
func TestAPICompatNameRemoved(t *testing.T) {
	cfg := decodeCfg(t, `{
	  "inbounds":[{"protocol":"socks","tag":"socks-in","port":1080}],
	  "outbounds":[{"protocol":"freedom","tag":"direct"}],
	  "routing":{"rules":[{"inboundTag":["api"],"outboundTag":"api"},{"inboundTag":["socks-in"],"outboundTag":"direct"}]}
	}`)
	issues := NewEngine().ValidateLocal(cfg)
	if !hasCode(issues, "reference.unknown_inbound_tag") {
		t.Errorf("引用未声明的 api 应报 unknown_inbound_tag: %#v", issues)
	}
	if !hasCode(issues, "reference.unknown_outbound_tag") {
		t.Errorf("引用未声明的 api 应报 unknown_outbound_tag: %#v", issues)
	}
	if _, ok := domain.BuildTagIndex(cfg).Declared("api"); ok {
		t.Error("api 兼容名不应再被标签索引登记")
	}
}

// TestOfficialSamplesNoFalseReferenceIssues 是 M8 的误报守护：96 个可解析官方样本
// 中，88 个不得产生 error 级 reference.* 问题，另有 8 个显式登记的上游样本例外。
// dangling 是 info 级提示，不算误报，单独计数。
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
	// 显式例外必须逐条写明原因，且下面会校验每个例外确实触发了 error，
	// 避免例外清单失效后仍被静默跳过。
	knownSampleDefects := map[string]string{
		"ReverseProxy__Shadowsocks-2022__client.jsonc":  "上游模板缺陷：routing 引用 \"proxy\"，但 outbounds 未声明任何 tag（地址仍是 {{ protal.address }} 占位符）",
		"VLESS-gRPC-REALITY__config_client.jsonc":       "上游样本在 inboundTag 与 outboundTag 中引用 \"api\"，但未声明 api 段；严格对齐源码后按未知引用报错",
		"ReverseProxy__Shadowsocks-2022__bridge.jsonc":  "路由引用 reverse.bridges/portals 的 tag；本快照已移除 reverse 段，标签不再作为可解析引用，属真实未知引用",
		"ReverseProxy__Shadowsocks-2022__portal.jsonc":  "同上：引用已移除的 reverse 段标签",
		"ReverseProxy__VLESS-TCP-XTLS-WS__bridge.jsonc": "同上：引用已移除的 reverse 段标签",
		"ReverseProxy__VLESS-TCP-XTLS-WS__portal.jsonc": "同上：引用已移除的 reverse 段标签",
		"ReverseProxy__Vmess-TCP__bridge.jsonc":         "同上：引用已移除的 reverse 段标签",
		"ReverseProxy__Vmess-TCP__portal.jsonc":         "同上：引用已移除的 reverse 段标签",
	}
	checked, dangling, clean, withError := 0, 0, 0, 0
	hitDefects := map[string]bool{}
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
		sampleHasError := false
		for _, is := range NewEngine().ValidateLocal(cfg) {
			if !strings.HasPrefix(is.Code, "reference.") {
				continue
			}
			if is.Severity == SeverityError {
				sampleHasError = true
				if _, known := knownSampleDefects[entry.Name()]; !known {
					t.Errorf("%s: 官方样本出现引用误报 %s %s", entry.Name(), is.Code, is.Path)
				}
			}
			if is.Code == "reference.dangling_dns_tag" {
				dangling++
			}
		}
		if sampleHasError {
			withError++
			hitDefects[entry.Name()] = true
		} else {
			clean++
		}
	}
	if checked != 96 {
		t.Errorf("可解析样本数 = %d，want 96", checked)
	}
	if withError != len(knownSampleDefects) {
		t.Errorf("error 样本数 = %d，want %d（显式例外）", withError, len(knownSampleDefects))
	}
	if clean != 88 {
		t.Errorf("零 error 样本数 = %d，want 88", clean)
	}
	for name, reason := range knownSampleDefects {
		if !hitDefects[name] {
			t.Errorf("显式例外 %s 未实际产生 error 级引用问题（%s），例外已失效", name, reason)
		}
	}
	t.Logf("已检查 %d 个样本：零 error %d，显式例外 %d，dangling info %d 条", checked, clean, withError, dangling)
}
