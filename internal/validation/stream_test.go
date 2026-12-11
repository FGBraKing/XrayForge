package validation

import (
	"testing"
)

// 与 TUI 共用 domain.StreamSettingActive；触发侧必须给出 warning，匹配组合不得误报。
func TestStreamCompatibilityRulesBothExamples(t *testing.T) {
	trigger := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"},
		"streamSettings":{"network":"ws","security":"tls",
			"tlsSettings":{"serverName":"example.com"},"wsSettings":{"path":"/ws"},
			"grpcSettings":{},"realitySettings":{}}}],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(trigger)
	if _, ok := issueAt(issues, "semantic.inactive_stream_setting", "$.inbounds[0].streamSettings.grpcSettings"); !ok {
		t.Fatalf("network=ws 下的 grpcSettings 未报不生效: %#v", issues)
	}
	if _, ok := issueAt(issues, "semantic.inactive_stream_setting", "$.inbounds[0].streamSettings.realitySettings"); !ok {
		t.Fatalf("security=tls 下的 realitySettings 未报不生效: %#v", issues)
	}
	if _, ok := issueAt(issues, "semantic.inactive_stream_setting", "$.inbounds[0].streamSettings.tlsSettings"); ok {
		t.Fatalf("security=tls 下的 tlsSettings 不应报不生效: %#v", issues)
	}
	if _, ok := issueAt(issues, "semantic.inactive_stream_setting", "$.inbounds[0].streamSettings.wsSettings"); ok {
		t.Fatalf("network=ws 下的 wsSettings 不应报不生效: %#v", issues)
	}

	clean := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"},
		"streamSettings":{"network":"ws","security":"tls",
			"tlsSettings":{"serverName":"example.com"},"wsSettings":{"path":"/ws"}}}],"outbounds":[]}`)
	for _, issue := range NewEngine().ValidateLocal(clean) {
		if issue.Code == "semantic.inactive_stream_setting" {
			t.Fatalf("匹配组合不应报不生效: %#v", issue)
		}
	}
}

func TestStreamCompatibilityFollowsMethodOverride(t *testing.T) {
	cfg := decodeCfg(t, `{"outbounds":[{"protocol":"freedom","settings":{},
		"streamSettings":{"network":"ws","method":"grpc","wsSettings":{"path":"/ws"},"grpcSettings":{}}}],"inbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	if _, ok := issueAt(issues, "semantic.inactive_stream_setting", "$.outbounds[0].streamSettings.wsSettings"); !ok {
		t.Fatalf("method=grpc 时 wsSettings 应报不生效: %#v", issues)
	}
	if _, ok := issueAt(issues, "semantic.inactive_stream_setting", "$.outbounds[0].streamSettings.grpcSettings"); ok {
		t.Fatalf("method=grpc 时 grpcSettings 不应报不生效: %#v", issues)
	}
}

func TestStreamRealityNetworkRuleBothExamples(t *testing.T) {
	bad := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"},
		"streamSettings":{"network":"ws","security":"reality","realitySettings":{"serverNames":["example.com"]}}}],"outbounds":[]}`)
	issue, ok := issueAt(NewEngine().ValidateLocal(bad), "semantic.reality_network", "$.inbounds[0].streamSettings.network")
	if !ok {
		t.Fatalf("reality + ws 未报网络限制")
	}
	if issue.Severity != SeverityError {
		t.Fatalf("REALITY 网络限制应为 error，实际 %v", issue.Severity)
	}

	good := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"},
		"streamSettings":{"network":"grpc","security":"reality","realitySettings":{"serverNames":["example.com"]}}}],"outbounds":[]}`)
	for _, is := range NewEngine().ValidateLocal(good) {
		if is.Code == "semantic.reality_network" {
			t.Fatalf("reality + grpc 不应报网络限制: %#v", is)
		}
	}
}
