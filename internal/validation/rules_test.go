package validation

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
)

func issueAt(issues []Issue, code, path string) (Issue, bool) {
	for _, is := range issues {
		if is.Code == code && (path == "" || is.Path == path) {
			return is, true
		}
	}
	return Issue{}, false
}

func TestTypedUserIDRulesAndClientsOverride(t *testing.T) {
	badID := strings.Repeat("a", 31)
	goodID := "aaaaaaaabbbbccccddddeeeeffff0000"
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none",
		"users":[{"id":"`+badID+`"}]}}],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	if _, ok := issueAt(issues, "field.pattern", "$.inbounds[0].settings.users[0].id"); !ok {
		t.Fatalf("无效用户 id 未报 pattern: %#v", issues)
	}

	cfg = decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none",
		"users":[{"id":"`+badID+`"}],"clients":[{"id":"`+goodID+`"}]}}],"outbounds":[]}`)
	issues = NewEngine().ValidateLocal(cfg)
	if _, ok := issueAt(issues, "field.pattern", "$.inbounds[0].settings.users[0].id"); ok {
		t.Fatalf("clients 覆盖 users 后不应再报 users 的 pattern: %#v", issues)
	}
	if _, ok := issueAt(issues, "field.pattern", "$.inbounds[0].settings.clients[0].id"); ok {
		t.Fatalf("合法 clients id 不应报错: %#v", issues)
	}
}

func TestFieldRequiredEnumRangePattern(t *testing.T) {
	cfg := decodeCfg(t, `{
	  "inbounds": [{"protocol":"vless","settings":{"decryption":"none","clients":[{"id":"abc"}]}}],
	  "outbounds": [{
	    "protocol":"vless",
	    "settings":{"address":"example.com","port":0,"id":"12345678-1234-1234-1234-12345678901","encryption":"none","flow":"bad-flow"},
	    "streamSettings":{"network":"quic","security":"reality"}
	  }]
	}`)
	issues := NewEngine().ValidateLocal(cfg)
	cases := []struct {
		code, path string
		severity   Severity
	}{
		{"field.range", "$.outbounds[0].settings.port", SeverityError},
		{"field.pattern", "$.outbounds[0].settings.id", SeverityError},
		{"field.enum", "$.outbounds[0].settings.flow", SeverityError},
		{"field.enum", "$.outbounds[0].streamSettings.network", SeverityError},
		{"field.condition", "$.outbounds[0].streamSettings.realitySettings", SeverityError},
	}
	for _, tc := range cases {
		is, ok := issueAt(issues, tc.code, tc.path)
		if !ok {
			t.Errorf("缺少 %s %s: %#v", tc.code, tc.path, issues)
			continue
		}
		if is.Severity != tc.severity {
			t.Errorf("%s %s severity=%v", tc.code, tc.path, is.Severity)
		}
	}
	if _, ok := issueAt(issues, "field.pattern", "$.inbounds[0].settings.clients[0].id"); ok {
		t.Error("1~30 字符的派生 UUID 不应报错")
	}
}

func TestFieldPositiveExamples(t *testing.T) {
	cfg := decodeCfg(t, `{
	  "log":{"logLevel":"warning"},
	  "inbounds":[
	    {"protocol":"vless","port":443,"listen":"127.0.0.1","settings":{"decryption":"none","clients":[{"id":"00000000-0000-0000-0000-000000000000"}]}},
	    {"protocol":"socks","port":1080,"settings":{"auth":"noauth","udp":true}},
	    {"protocol":"shadowsocks","port":8388,"settings":{"method":"aes-256-gcm","password":"secret"}}
	  ],
	  "outbounds":[
	    {"protocol":"vless","settings":{"address":"example.com","port":443,"id":"abc","encryption":"none","flow":"xtls-rprx-vision"}},
	    {"protocol":"trojan","settings":{"address":"example.com","port":443,"password":"secret"}},
	    {"protocol":"shadowsocks","settings":{"address":"example.com","port":443,"method":"2022-blake3-aes-256-gcm","password":"secret"}},
	    {"protocol":"freedom","tag":"direct","settings":{"targetStrategy":"UseIP"}}
	  ],
	  "routing":{"domainStrategy":"AsIs","rules":[{"outboundTag":"direct"}]}
	}`)
	issues := NewEngine().ValidateLocal(cfg)
	for _, is := range issues {
		if is.Severity == SeverityError {
			t.Errorf("合法样本出现 error: %#v", is)
		}
	}
}

func TestEnumFallbackWarnings(t *testing.T) {
	cfg := decodeCfg(t, `{"log":{"logLevel":"verbose"},"dns":{"queryStrategy":"guess"},"outbounds":[{"protocol":"vmess","settings":{"security":"weird"}}]}`)
	issues := NewEngine().ValidateLocal(cfg)
	for _, path := range []string{"$.log.logLevel", "$.dns.queryStrategy", "$.outbounds[0].settings.security"} {
		is, ok := issueAt(issues, "field.enum_fallback", path)
		if !ok || is.Severity != SeverityWarning {
			t.Errorf("缺少回退 warning %s: %#v", path, issues)
		}
	}
}

func TestIntegerOverflowGetsSpecificRangeIssue(t *testing.T) {
	cfg := decodeCfg(t, `{"outbounds":[{"protocol":"trojan","settings":{"address":"a","port":70000,"password":"p"}}]}`)
	issues := NewEngine().ValidateLocal(cfg)
	is, ok := issueAt(issues, "field.range", "$.outbounds[0].settings.port")
	if !ok {
		t.Fatalf("缺少 port range: %#v", issues)
	}
	if !strings.Contains(is.Message, "uint16") {
		t.Fatalf("应说明目标整数宽度: %s", is.Message)
	}
}

func TestUnverifiedFieldProducesNoRules(t *testing.T) {
	// fallbacks 的内部结构尚未核实；任意 Raw 值都不应产生 field.* 规则。
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none","fallbacks":42}}],"outbounds":[]}`)
	for _, is := range NewEngine().ValidateLocal(cfg) {
		if strings.Contains(is.Path, "fallbacks") && strings.HasPrefix(is.Code, "field.") {
			t.Fatalf("未核实字段不应产生规则: %#v", is)
		}
	}
}

func TestShadowsocksConditionalRequired(t *testing.T) {
	withUsers := decodeCfg(t, `{"inbounds":[{"protocol":"shadowsocks","settings":{"users":[{"method":"aes-128-gcm","password":"p"}]}}],"outbounds":[]}`)
	for _, is := range NewEngine().ValidateLocal(withUsers) {
		if is.Code == "field.condition" && strings.Contains(is.Path, "settings.password") {
			t.Fatalf("有 users 时不应要求顶层 password: %#v", is)
		}
	}
	single := decodeCfg(t, `{"inbounds":[{"protocol":"shadowsocks","settings":{}}],"outbounds":[]}`)
	if _, ok := issueAt(NewEngine().ValidateLocal(single), "field.condition", "$.inbounds[0].settings.password"); !ok {
		t.Fatal("单用户模式缺少 password 应报 condition")
	}
}

func TestPortConflictAndUnixSocketExcluded(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[
	  {"protocol":"socks","listen":"127.0.0.1","port":"8000-8010"},
	  {"protocol":"http","listen":"127.0.0.1","port":8005},
	  {"protocol":"http","listen":"/tmp/xray.sock","port":8005}
	],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	is, ok := issueAt(issues, "semantic.port_conflict", "$.inbounds[1].port")
	if !ok || is.Severity != SeverityWarning {
		t.Fatalf("缺少端口冲突 warning: %#v", issues)
	}
	if _, ok := issueAt(issues, "semantic.port_conflict", "$.inbounds[2].port"); ok {
		t.Fatal("Unix socket 不应参与端口冲突")
	}
}

func TestRoutingTargetBalancerAndSelectorRules(t *testing.T) {
	cfg := decodeCfg(t, `{
	  "inbounds":[],"outbounds":[{"protocol":"freedom","tag":"proxy-a"},{"protocol":"freedom","tag":"direct"}],
	  "routing":{
	    "rules":[
	      {"inboundTag":["missing"]},
	      {"outboundTag":"ghost","balancerTag":"b1"},
	      {"balancerTag":"missing-b"}
	    ],
	    "balancers":[
	      {"tag":"b1","selector":["proxy-"],"strategy":{"type":"roundRobin"},"fallbackTag":"direct"},
	      {"tag":"b2","selector":["no-such-prefix"],"strategy":{"type":"weird"}}
	    ]
	  }
	}`)
	issues := NewEngine().ValidateLocal(cfg)
	for _, tc := range []struct{ code, path string }{
		{"field.condition", "$.routing.rules[0]"},
		{"semantic.target_conflict", "$.routing.rules[1]"},
		{"reference.unknown_outbound_tag", "$.routing.rules[1].outboundTag"},
		{"reference.unknown_balancer_tag", "$.routing.rules[2].balancerTag"},
		{"reference.empty_selector", "$.routing.balancers[1].selector"},
		{"field.enum", "$.routing.balancers[1].strategy.type"},
	} {
		if _, ok := issueAt(issues, tc.code, tc.path); !ok {
			t.Errorf("缺少 %s %s: %#v", tc.code, tc.path, issues)
		}
	}
}

func TestBalancerSelectorUsesPrefixMatch(t *testing.T) {
	cfg := decodeCfg(t, `{"outbounds":[{"protocol":"freedom","tag":"proxy-a"}],"routing":{"rules":[{"balancerTag":"b"}],"balancers":[{"tag":"b","selector":["proxy-"]}]}}`)
	if is, ok := issueAt(NewEngine().ValidateLocal(cfg), "reference.empty_selector", ""); ok {
		t.Fatalf("前缀匹配应命中 proxy-a: %#v", is)
	}
}

func TestRoutingScriptMutexAndBalancerRequired(t *testing.T) {
	cfg := decodeCfg(t, `{"routing":{"script":"x.lua","domainStrategy":"AsIs","rules":[]},"outbounds":[]}`)
	if _, ok := issueAt(NewEngine().ValidateLocal(cfg), "field.condition", "$.routing.script"); !ok {
		t.Fatal("script 与 domainStrategy 共存应报错")
	}
	cfg = decodeCfg(t, `{"routing":{"balancers":[{"selector":["x"]}]},"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	if _, ok := issueAt(issues, "field.required", "$.routing.balancers[0].tag"); !ok {
		t.Fatal("缺少 balancer tag 应报错")
	}
}

func TestDNSAndAddressRules(t *testing.T) {
	cfg := decodeCfg(t, `{"dns":{"clientIp":"not-ip","servers":[{"queryStrategy":"guess"},""]},"inbounds":[{"protocol":"dokodemo-door","settings":{"address":42}}],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	for _, path := range []string{"$.dns.clientIp", "$.dns.servers[0].address", "$.dns.servers[1]", "$.inbounds[0].settings.address"} {
		found := false
		for _, is := range issues {
			if is.Path == path && strings.HasPrefix(is.Code, "field.") {
				found = true
			}
		}
		if !found {
			t.Errorf("缺少 %s 的字段问题: %#v", path, issues)
		}
	}
}

// 已声明的 api.tag 仍是合法引用；已移除 reverse 段的标签不再被隐式登记。
func TestDeclaredAPITagResolvedAndRemovedReverseTagUnknown(t *testing.T) {
	cfg := decodeCfg(t, `{
	  "api":{"tag":"api"},
	  "outbounds":[],
	  "routing":{"rules":[
	    {"inboundTag":["api"],"outboundTag":"api"}
	  ]}
	}`)
	for _, is := range NewEngine().ValidateLocal(cfg) {
		if strings.HasPrefix(is.Code, "reference.unknown_") {
			t.Fatalf("已声明的 api.tag 不应报未知引用: %#v", is)
		}
	}
	cfg2 := decodeCfg(t, `{
	  "reverse":{"portals":[{"tag":"portal"}]},
	  "outbounds":[],
	  "routing":{"rules":[{"inboundTag":["portal"],"outboundTag":"portal"}]}
	}`)
	issues := NewEngine().ValidateLocal(cfg2)
	if !hasCode(issues, "reference.unknown_inbound_tag") || !hasCode(issues, "reference.unknown_outbound_tag") {
		t.Fatalf("reverse 段的 tag 不应再被隐式登记: %#v", issues)
	}
}

func TestDowngradeAppliesToSemanticErrors(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"socks","tag":"same","port":80},{"protocol":"http","tag":"same","port":81}],"outbounds":[]}`)
	issues := NewEngine().Validate(t.Context(), cfg, Options{DetectedVersion: "25.1.1"})
	is, ok := issueAt(issues, "semantic.duplicate_tag", "")
	if !ok || !is.Downgraded || is.Severity != SeverityWarning {
		t.Fatalf("semantic error 应参与降级: %#v", is)
	}
}

func TestCursorPathsUseDomainCursor(t *testing.T) {
	path := (&domain.Cursor{}).Field("routing").Field("rules").Index(2).Field("inboundTag").String()
	if path != "$.routing.rules[2].inboundTag" {
		t.Fatal(path)
	}
}
