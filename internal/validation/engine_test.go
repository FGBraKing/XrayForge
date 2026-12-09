package validation

import (
	"context"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
)

func decodeCfg(t *testing.T, src string) *domain.Config {
	t.Helper()
	v, err := jsonx.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := serialization.Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func hasCode(issues []Issue, code string) bool {
	for _, is := range issues {
		if is.Code == code {
			return true
		}
	}
	return false
}

func TestRemovedSectionTriggers(t *testing.T) {
	cases := []struct {
		name      string
		transport string
		reverse   string
		want      bool
	}{
		{"transport null", `null`, `null`, false},
		{"transport empty object", `{}`, `null`, false},
		{"transport nonempty", `{"x":1}`, `null`, true},
		{"reverse null", `null`, `null`, false},
		{"reverse empty object", `null`, `{}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := decodeCfg(t, `{"inbounds":[],"outbounds":[],"transport":`+tc.transport+`,"reverse":`+tc.reverse+`}`)
			issues := NewEngine().ValidateLocal(cfg)
			if got := hasCode(issues, "structure.removed_section"); got != tc.want {
				t.Fatalf("removed_section = %v, want %v: %#v", got, tc.want, issues)
			}
		})
	}
}

func TestUnknownVersusUnsupportedProtocol(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[
	  {"protocol":"definitely-not-a-protocol","settings":{}},
	  {"protocol":"wireguard","settings":{"secret":"x"}}
	],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	if !hasCode(issues, "structure.unknown_protocol") {
		t.Fatalf("未知协议应报错: %#v", issues)
	}
	count := 0
	for _, is := range issues {
		if is.Code == "structure.unknown_protocol" {
			count++
			if is.Path != "$.inbounds[0].protocol" {
				t.Errorf("path = %s", is.Path)
			}
		}
	}
	if count != 1 {
		t.Fatalf("wireguard 不应报未知协议，共 %d 条", count)
	}
}

func TestRequiredDecryptionAndPath(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{}}],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	found := false
	for _, is := range issues {
		if is.Code == "field.required" && is.Path == "$.inbounds[0].settings.decryption" {
			found = true
		}
	}
	if !found {
		t.Fatalf("缺少 decryption 未在准确路径报错: %#v", issues)
	}
}

func TestDowngradeOnlyFieldAndSemantic(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{}},{"protocol":"bad","settings":{}}],"outbounds":[]}`)
	issues := NewEngine().Validate(context.Background(), cfg, Options{DetectedVersion: "25.1.1"})
	for _, is := range issues {
		if is.Code == "field.required" && (!is.Downgraded || is.Severity != SeverityWarning) {
			t.Errorf("field.required 未降级: %#v", is)
		}
		if is.Code == "structure.unknown_protocol" && is.Downgraded {
			t.Errorf("structure 不应降级: %#v", is)
		}
	}
	if !hasCode(issues, "version.binary_mismatch") {
		t.Error("缺少版本不一致提示")
	}
}

func TestDuplicateKeyWarnings(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"},"tag":"a","tag":"b","TAG":"c"}],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(cfg)
	if !hasCode(issues, "structure.duplicate_key") || !hasCode(issues, "structure.duplicate_key_ci") {
		t.Fatalf("重复键/大小写重复键未告警: %#v", issues)
	}
}

func TestReferenceUnknownTagsInRawRouting(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"},"tag":"in"}],"outbounds":[{"protocol":"freedom","tag":"direct"}],"routing":{"rules":[{"inboundTag":["missing"],"outboundTag":["direct"]},{"outboundTag":"ghost"}]}}`)
	issues := NewEngine().ValidateLocal(cfg)
	var paths []string
	for _, is := range issues {
		if is.Code == "reference.unknown_inbound_tag" || is.Code == "reference.unknown_outbound_tag" {
			paths = append(paths, is.Path)
		}
	}
	if len(paths) != 2 {
		t.Fatalf("应有 2 条未知标签引用，实际 %v: %#v", paths, issues)
	}
}

func TestRedactTransparentProtocolAndRealitySecrets(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"wireguard","settings":{"privateKey":"abcdefghijk-secret","peers":[{"presharedKey":"psk-value"}]},
	  "streamSettings":{"security":"reality","realitySettings":{"privateKey":"reality-private-secret","shortId":"0123456789abcdef"}}}],"outbounds":[]}`)
	out := Redact(cfg, `privateKey=abcdefghijk-secret psk-value reality-private-secret 0123456789abcdef`)
	for _, secret := range []string{"abcdefghijk-secret", "psk-value", "reality-private-secret", "0123456789abcdef"} {
		if contains(out, secret) {
			t.Errorf("敏感值 %q 未脱敏: %s", secret, out)
		}
	}
}

func TestRedactSecretValueAndKey(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none","users":[{"id":"12345678-abcd"}]}}],"outbounds":[]}`)
	text := `user 12345678-abcd rejected; config {"password":"supersecret"}`
	out := Redact(cfg, text)
	if contains(out, "12345678-abcd") || contains(out, "supersecret") {
		t.Fatalf("脱敏不完整: %s", out)
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})())
}

func TestStructuralTypeMismatchHasBothExamples(t *testing.T) {
	clean := decodeCfg(t, `{"inbounds":[{"protocol":"socks","port":1080}],"outbounds":[]}`)
	if issues := NewEngine().ValidateLocal(clean); hasCode(issues, "structure.type_mismatch") {
		t.Fatalf("合法配置不应报 structure.type_mismatch: %#v", issues)
	}

	// protocol 声明为字符串，解码时形状不符 → 已知字段进 Extra.Invalid，原值保留。
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":123}],"outbounds":[]}`)
	is, ok := issueAt(NewEngine().ValidateLocal(cfg), "structure.type_mismatch", "$.inbounds[0].protocol")
	if !ok {
		t.Fatalf("类型不符未报 structure.type_mismatch: %#v", NewEngine().ValidateLocal(cfg))
	}
	if is.Severity != SeverityError || is.Source != SourceStructural {
		t.Errorf("severity/source = %v/%v", is.Severity, is.Source)
	}
}

func TestStructuralNotObjectHasBothExamples(t *testing.T) {
	clean := decodeCfg(t, `{"inbounds":[{"protocol":"socks","port":1080,"settings":{}}],"outbounds":[]}`)
	issues := NewEngine().ValidateLocal(clean)
	if hasCode(issues, "structure.not_object") {
		t.Fatalf("合法配置不应报 structure.not_object: %#v", issues)
	}

	// 期望对象的 settings 收到标量 → not_object。
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"socks","settings":42}],"outbounds":[]}`)
	issues = NewEngine().ValidateLocal(cfg)
	is, ok := issueAt(issues, "structure.not_object", "$.inbounds[0].settings")
	if !ok {
		t.Fatalf("对象位置收到标量未报 structure.not_object: %#v", issues)
	}
	if is.Severity != SeverityError || is.Source != SourceStructural {
		t.Errorf("severity/source = %v/%v", is.Severity, is.Source)
	}
	if hasCode(issues, "structure.type_mismatch") {
		t.Errorf("not_object 不应同时报 structure.type_mismatch: %#v", issues)
	}

	// 反例：期望数组的 inbounds 收到对象 → type_mismatch，且不是 not_object。
	cfg = decodeCfg(t, `{"inbounds":{"protocol":"socks"},"outbounds":[]}`)
	issues = NewEngine().ValidateLocal(cfg)
	if !hasCode(issues, "structure.type_mismatch") {
		t.Fatalf("期望数组收到对象未报 structure.type_mismatch: %#v", issues)
	}
	if hasCode(issues, "structure.not_object") {
		t.Errorf("期望数组收到对象不应报 structure.not_object: %#v", issues)
	}
}

func TestFieldTypeMismatchHasBothExamples(t *testing.T) {
	clean := decodeCfg(t, `{"inbounds":[{"protocol":"dokodemo-door","port":1080,"settings":{"address":"example.com"}}],"outbounds":[]}`)
	if issues := NewEngine().ValidateLocal(clean); hasCode(issues, "field.type_mismatch") {
		t.Fatalf("合法地址不应报 field.type_mismatch: %#v", issues)
	}

	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"dokodemo-door","port":1080,"settings":{"address":42}}],"outbounds":[]}`)
	is, ok := issueAt(NewEngine().ValidateLocal(cfg), "field.type_mismatch", "$.inbounds[0].settings.address")
	if !ok {
		t.Fatalf("数字地址未报 field.type_mismatch: %#v", NewEngine().ValidateLocal(cfg))
	}
	if is.Severity != SeverityError || is.Source != SourceField {
		t.Errorf("severity/source = %v/%v", is.Severity, is.Source)
	}
}

func TestInboundPortRequiredHasBothExamples(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"socks","listen":"127.0.0.1"}],"outbounds":[]}`)
	is, ok := issueAt(NewEngine().ValidateLocal(cfg), "structure.inbound_port_required", "$.inbounds[0].port")
	if !ok {
		t.Fatalf("监听 IP 缺端口未报: %#v", NewEngine().ValidateLocal(cfg))
	}
	if is.Severity != SeverityError || is.Source != SourceStructural {
		t.Errorf("severity/source = %v/%v", is.Severity, is.Source)
	}

	for _, tc := range []struct{ name, src string }{
		{"有端口", `{"inbounds":[{"protocol":"socks","port":1080}],"outbounds":[]}`},
		{"tun 免端口", `{"inbounds":[{"protocol":"tun"}],"outbounds":[]}`},
		{"绝对路径 Unix socket", `{"inbounds":[{"protocol":"socks","listen":"/tmp/xray.sock"}],"outbounds":[]}`},
		{"抽象 Unix socket", `{"inbounds":[{"protocol":"socks","listen":"@xray"}],"outbounds":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			issues := NewEngine().ValidateLocal(decodeCfg(t, tc.src))
			if hasCode(issues, "structure.inbound_port_required") {
				t.Fatalf("不应要求端口: %#v", issues)
			}
		})
	}
}
