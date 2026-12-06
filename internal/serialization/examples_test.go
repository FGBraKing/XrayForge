package serialization

import (
	"embed"
	"strings"
	"testing"

	"XrayForge/internal/jsonx"
)

//go:embed testdata/configs/*.jsonc
var exampleConfigs embed.FS

func TestEmbeddedExamplesCodecRoundTrip(t *testing.T) {
	entries, err := exampleConfigs.ReadDir("testdata/configs")
	if err != nil {
		t.Fatal(err)
	}
	invalidUpstream := map[string]bool{
		"VLESS-GRPC__client.jsonc":               true,
		"Trojan-gRPC-Caddy2_Nginx__client.jsonc": true,
	}
	failures := 0
	checked := 0
	invalid := 0
	for _, entry := range entries {
		name := entry.Name()
		if invalidUpstream[name] {
			invalid++
			continue
		}
		src, err := exampleConfigs.ReadFile("testdata/configs/" + name)
		if err != nil {
			t.Fatal(err)
		}
		v, err := jsonx.Parse(src)
		if err != nil {
			t.Errorf("%s parse: %v", name, err)
			failures++
			continue
		}
		cfg, err := Decode(v)
		if err != nil {
			t.Errorf("%s decode: %v", name, err)
			failures++
			continue
		}
		out, err := Encode(cfg)
		if err != nil {
			t.Errorf("%s encode: %v", name, err)
			failures++
			continue
		}
		text := jsonx.Stringify(out)
		v2, err := jsonx.Parse(text)
		if err != nil {
			t.Errorf("%s 写出后无法解析: %v", name, err)
			failures++
			continue
		}
		cfg2, err := Decode(v2)
		if err != nil {
			t.Errorf("%s 二次 decode: %v", name, err)
			failures++
			continue
		}
		out2, err := Encode(cfg2)
		if err != nil {
			t.Errorf("%s 二次 encode: %v", name, err)
			failures++
			continue
		}
		if !jsonx.Equal(v, out) || !jsonx.Equal(out, out2) {
			t.Errorf("%s 往返不等价", name)
			failures++
		}
		checked++
	}
	if failures > 0 {
		t.Fatalf("%d/%d 个样本失败", failures, checked)
	}
	if checked != 96 || invalid != 2 {
		t.Fatalf("样本数量漂移：checked=%d invalid=%d，期望 96/2", checked, invalid)
	}
}

func TestInvalidUpstreamSamplesRemainSyntaxErrors(t *testing.T) {
	for name := range map[string]bool{
		"VLESS-GRPC__client.jsonc":               true,
		"Trojan-gRPC-Caddy2_Nginx__client.jsonc": true,
	} {
		src, err := exampleConfigs.ReadFile("testdata/configs/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := jsonx.Parse(src); err == nil || !strings.Contains(err.Error(), "第") {
			t.Errorf("%s 应继续被拒绝并带行列: %v", name, err)
		}
	}
}
