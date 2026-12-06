package validation

import (
	"context"
	"strings"
	"testing"
)

type stubNative struct {
	result NativeResult
	text   string
}

func (s *stubNative) Check(_ context.Context, text []byte) NativeResult {
	s.text = string(text)
	return s.result
}

func TestNativeResultCodesAndSeverities(t *testing.T) {
	cfg := decodeCfg(t, `{"outbounds":[]}`)
	cases := []struct {
		code     string
		message  string
		wantCode string
		severity Severity
	}{
		{"xray.config_rejected", "Failed to start: bad field", "xray.config_rejected", SeverityError},
		{"xray.config_rejected", "failed to parse certificate: no such file or directory", "xray.env_missing", SeverityWarning},
		{"xray.env_missing", "geoip.dat missing", "xray.env_missing", SeverityWarning},
		{"xray.unavailable", "no binary", "xray.unavailable", SeverityError},
		{"xray.timeout", "", "xray.timeout", SeverityError},
		{"xray.unknown_result", "mystery", "xray.unknown_result", SeverityWarning},
	}
	for _, tc := range cases {
		native := &stubNative{result: NativeResult{Code: tc.code, Message: tc.message, ExitCode: 23}}
		issues := NewEngine().Validate(context.Background(), cfg, Options{Native: native, NativeText: []byte(`{}`)})
		is, ok := issueAt(issues, tc.wantCode, "$")
		if !ok {
			t.Errorf("%s → %s 未找到: %#v", tc.code, tc.wantCode, issues)
			continue
		}
		if is.Severity != tc.severity {
			t.Errorf("%s severity=%v want %v", tc.wantCode, is.Severity, tc.severity)
		}
	}
}

func TestNativePathExtractionAndFallback(t *testing.T) {
	cfg := decodeCfg(t, `{"outbounds":[]}`)
	native := &stubNative{result: NativeResult{
		Code:    "xray.config_rejected",
		Message: `Failed to start: infra/conf: failed to build inbound config > inbounds[2].settings.clients[0].id invalid`,
	}}
	issues := NewEngine().Validate(context.Background(), cfg, Options{Native: native, NativeText: []byte(`{}`)})
	if _, ok := issueAt(issues, "xray.config_rejected", "$.inbounds[2].settings.clients[0].id"); !ok {
		t.Fatalf("未提取到嵌套路径: %#v", issues)
	}
	native.result.Message = "Failed to start: no location clue"
	issues = NewEngine().Validate(context.Background(), cfg, Options{Native: native, NativeText: []byte(`{}`)})
	if _, ok := issueAt(issues, "xray.config_rejected", "$"); !ok {
		t.Fatalf("无法定位时应回退 $: %#v", issues)
	}
}

func TestNativeOutputIsRedacted(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none","clients":[{"id":"secret-native-uuid"}]}}],"outbounds":[]}`)
	native := &stubNative{result: NativeResult{Code: "xray.config_rejected", Message: "bad uuid secret-native-uuid"}}
	issues := NewEngine().Validate(context.Background(), cfg, Options{Native: native, NativeText: []byte(`{}`)})
	for _, is := range issues {
		if strings.Contains(is.Message, "secret-native-uuid") {
			t.Fatalf("原生输出中的凭据未脱敏: %#v", is)
		}
	}
}

func TestNativeSkippedOnStructuralError(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":{"bad":true},"outbounds":[]}`)
	native := &stubNative{result: NativeResult{OK: true}}
	issues := NewEngine().Validate(context.Background(), cfg, Options{Native: native, NativeText: []byte(`{}`)})
	if native.text != "" {
		t.Fatal("结构 error 时不应调用原生校验")
	}
	if len(issues) == 0 {
		t.Fatal("应保留结构问题")
	}
}
