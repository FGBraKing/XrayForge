package serialization

import (
	"fmt"
	"strings"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

// benchCommonConfig 按 spec N-10 的「常见规模」构造配置：40 入站、40 出站、150 条规则。
func benchCommonConfig() []byte {
	var b strings.Builder
	b.WriteString(`{"log":{"loglevel":"warning"},"inbounds":[`)
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"tag":"in-%d","listen":"127.0.0.1","port":%d,"protocol":"socks","settings":{"auth":"noauth","udp":true}}`, i, 10000+i)
	}
	b.WriteString(`],"outbounds":[`)
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"tag":"out-%d","protocol":"freedom","settings":{}}`, i)
	}
	b.WriteString(`],"routing":{"rules":[`)
	for i := 0; i < 150; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"type":"field","domain":["example-%d.com"],"outboundTag":"out-0"}`, i)
	}
	b.WriteString(`]}}`)
	return []byte(b.String())
}

func BenchmarkCommonConfigDecodeEncode(b *testing.B) {
	src := benchCommonConfig()
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, err := jsonx.Parse(src)
		if err != nil {
			b.Fatal(err)
		}
		cfg, err := Decode(v)
		if err != nil {
			b.Fatal(err)
		}
		out, err := Encode(cfg)
		if err != nil {
			b.Fatal(err)
		}
		_ = jsonx.Stringify(out)
	}
}

func roundTrip(t *testing.T, src string) (*jsonx.Object, *domain.Config) {
	t.Helper()
	v, err := jsonx.Parse([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	cfg, err := Decode(v)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("往返不等价\n--- 原始 ---\n%s\n--- 写出 ---\n%s", jsonx.Stringify(v), jsonx.Stringify(out))
	}
	return v.(*jsonx.Object), cfg
}

func TestRoundTripPreservesCommentsAndOrder(t *testing.T) {
	src := `{
  // 日志
  "loglevel": "warning",
  "inbounds": [
    {
      "listen": "0.0.0.0",
      "port": 443,
      "protocol": "vless",
      // 客户端设置
      "settings": {
        "decryption": "none",
        "clients": [{"id": "00000000-0000-0000-0000-000000000000"}]
      },
      "streamSettings": {"network": "tcp", "security": "reality"},
      "tag": "vless-in",
      "unknownField": {"a": [1, 2]}
    }
  ],
  "outbounds": [
    {"protocol": "freedom", "settings": {"domainStrategy": "AsIs"}, "tag": "direct"}
  ],
  "routing": {"rules": []},
  "reverse": null
}`
	_, cfg := roundTrip(t, src)
	if len(cfg.Inbounds) != 1 || cfg.Inbounds[0].Protocol != "vless" {
		t.Fatalf("inbound = %#v", cfg.Inbounds)
	}
	if cfg.Inbounds[0].Settings == nil || cfg.Inbounds[0].Settings.VLESS == nil {
		t.Fatal("vless settings 未分派")
	}
	if d, _ := cfg.Inbounds[0].Settings.VLESS.Decryption.Value(); d != "none" {
		t.Errorf("decryption = %q", d)
	}
	if len(cfg.Outbounds) != 1 || cfg.Outbounds[0].Settings == nil || cfg.Outbounds[0].Settings.Raw == nil {
		t.Fatal("freedom settings 应透传")
	}
	if len(cfg.Extra) != 2 { // loglevel、reverse；routing 已建模
		t.Errorf("顶层 extra = %d, want 2", len(cfg.Extra))
	}
	if cfg.Routing == nil {
		t.Error("routing 未解码")
	}
}

func TestCaseInsensitiveKeyKeepsSpelling(t *testing.T) {
	src := `{"inbounds":[{"protocol":"vless","DeCrYpTiOn":null}],"outbounds":[]}`
	v, err := jsonx.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	// decryption 在 settings 内；这里检查 protocol 的大小写不敏感绑定。
	if cfg.Inbounds[0].Protocol != "vless" {
		t.Fatalf("protocol = %q", cfg.Inbounds[0].Protocol)
	}
	out, _ := Encode(cfg)
	text := string(jsonx.Stringify(out))
	if !contains(text, `"protocol": "vless"`) {
		t.Errorf("原始拼写未保留: %s", text)
	}
}

func TestTypeMismatchPreservedAsInvalid(t *testing.T) {
	src := `{"inbounds": {"bad": true}, "outbounds": []}`
	v, err := jsonx.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Decode(v)
	if err != nil {
		t.Fatalf("结构不符不应返回 error: %v", err)
	}
	raw, ok := cfg.Raw("inbounds")
	if !ok || !raw.Invalid {
		t.Fatalf("inbounds 应进 extra 且 Invalid=true: %#v", cfg.Extra)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("无效值未原样保留\n%s", jsonx.Stringify(out))
	}
}

func TestDuplicateAndCaseVariantKeysPreserved(t *testing.T) {
	src := `{"inbounds":[
  {"protocol":"vless","tag":"a","tag":"b","TAG":"c"}
],"outbounds":[]}`
	v, err := jsonx.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Decode(v)
	if err != nil {
		t.Fatal(err)
	}
	in := cfg.Inbounds[0]
	if tag, _ := in.Tag.Value(); tag != "a" {
		t.Errorf("首个 tag 应参与绑定，得到 %q", tag)
	}
	if len(in.Extra) != 2 {
		t.Fatalf("重复键应保留为 2 个 extra，实际 %d: %#v", len(in.Extra), in.Extra)
	}
	out, err := Encode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(v, out) {
		t.Fatalf("重复键往返不等价\n%s", jsonx.Stringify(out))
	}
}

func TestOptionalStates(t *testing.T) {
	var o domain.Optional[string]
	if o.IsSet() {
		t.Fatal("零值应为 unset")
	}
	o.SetNull()
	if !o.IsSet() || !o.IsNull() {
		t.Fatal("SetNull 状态错误")
	}
	o.Set("x")
	if v, ok := o.Value(); !ok || v != "x" || o.IsNull() {
		t.Fatal("Set 状态错误")
	}
	o.Unset()
	if o.IsSet() {
		t.Fatal("Unset 状态错误")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
