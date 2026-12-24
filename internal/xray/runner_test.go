package xray

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fakeBinary(t *testing.T) string {
	t.Helper()
	path := filepath.Join("testdata", "fakebin", "xray-fake")
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func withMode(t *testing.T, mode string) {
	t.Helper()
	t.Setenv("FAKE_MODE", mode)
}

func TestParseVersion(t *testing.T) {
	cases := []struct {
		out  string
		want string
		ok   bool
	}{
		{"Xray 26.12.22 (Xray, Penetrates Everything.) Custom (go1.27.5 darwin/arm64)\nA unified platform", "26.12.22", true},
		{"Xray 1.2.3-dirty (x)", "1.2.3", true},
		{"not xray", "", false},
	}
	for _, tc := range cases {
		v, ok := ParseVersion(tc.out)
		if ok != tc.ok || ok && v.String() != tc.want {
			t.Errorf("ParseVersion(%q) = %s,%v", tc.out, v, ok)
		}
	}
}

func TestProbeStates(t *testing.T) {
	if got := Probe(context.Background(), ""); got.State != StateUnset {
		t.Errorf("空路径状态 = %v", got.State)
	}
	if got := Probe(context.Background(), "/definitely/not/here"); got.State != StateNotFound {
		t.Errorf("不存在路径状态 = %v", got.State)
	}
	dir := t.TempDir()
	notExec := filepath.Join(dir, "plain")
	if err := os.WriteFile(notExec, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Probe(context.Background(), notExec); got.State != StateNotExecutable {
		t.Errorf("无执行位状态 = %v", got.State)
	}
	withMode(t, "version")
	got := Probe(context.Background(), fakeBinary(t))
	if got.State != StateReady || got.Version.String() != "26.12.22" {
		t.Errorf("fake xray 探测 = %#v", got)
	}
}

// OQ-22 事实基线（2026-12-24 以 26.12.22 实测）：26.11.9 二进制曾兼容数字端口的旧形态，
// 26.12.22 起已按迁移提示彻底拒绝 vnext / servers；源码出站结构也早已没有这两个 JSON 键。
// 因此旧形态必须经 Ctrl+K 迁移为扁平 settings 才能通过原生校验（见下一个测试）。
func TestLegacyOutboundFormsNativeStatus(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	cases := []struct {
		name    string
		config  string
		wantOK  bool
		wantMsg string
	}{
		{
			name: "vnext 数字端口",
			config: `{"outbounds":[{"protocol":"vmess","settings":{"vnext":[` +
				`{"address":"example.com","port":443,"users":[` +
				`{"id":"b831381d-6324-4d53-ad4f-8cda48b30811","security":"auto"}]}]}}]}`,
			wantMsg: `The feature VMess outbound "settings.vnext" has been removed`,
		},
		{
			name: "servers 数字端口",
			config: `{"outbounds":[{"protocol":"shadowsocks","settings":{"servers":[` +
				`{"address":"example.com","port":8388,"method":"aes-256-gcm","password":"pw"}]}}]}`,
			wantMsg: `The feature Shadowsocks outbound "settings.servers" has been removed`,
		},
		{
			name: "servers 字符串端口（官方样本形态）",
			config: `{"outbounds":[{"protocol":"shadowsocks","settings":{"servers":[` +
				`{"address":"example.com","port":"8388","method":"aes-256-gcm","password":"pw"}]}}]}`,
			wantMsg: `The feature Shadowsocks outbound "settings.servers" has been removed`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRunner(bin)
			r.TempParent = t.TempDir()
			res := r.Check(context.Background(), []byte(tc.config))
			if res.OK != tc.wantOK {
				t.Fatalf("结果 = %#v, wantOK=%v", res, tc.wantOK)
			}
			if tc.wantMsg != "" && !strings.Contains(res.Message, tc.wantMsg) {
				t.Fatalf("消息 %q 不含 %q", res.Message, tc.wantMsg)
			}
		})
	}
}

// 迁移目标：扁平 settings 必须通过同一个原生校验，否则迁移没有意义。
func TestMigratedFlatOutboundPassesNativeValidation(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	cases := []struct {
		name   string
		config string
	}{
		{"vmess", `{"outbounds":[{"protocol":"vmess","settings":{"address":"example.com","port":443,"id":"b831381d-6324-4d53-ad4f-8cda48b30811","security":"auto"}}]}`},
		{"vless", `{"outbounds":[{"protocol":"vless","settings":{"address":"127.0.0.1","port":443,"id":"b831381d-6324-4d53-ad4f-8cda48b30811","encryption":"none"}}]}`},
		{"shadowsocks", `{"outbounds":[{"protocol":"shadowsocks","settings":{"address":"example.com","port":8388,"method":"aes-256-gcm","password":"pw"}}]}`},
		{"trojan", `{"outbounds":[{"protocol":"trojan","settings":{"address":"127.0.0.1","port":443,"password":"pw"}}]}`},
		{"socks", `{"outbounds":[{"protocol":"socks","settings":{"address":"example.com","port":1080}}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRunner(bin)
			r.TempParent = t.TempDir()
			res := r.Check(context.Background(), []byte(tc.config))
			if !res.OK {
				t.Fatalf("扁平 %s 应通过原生校验，结果 = %#v", tc.name, res)
			}
		})
	}
}

func TestCheckBranchesAndCleanup(t *testing.T) {
	bin := fakeBinary(t)
	cases := []struct {
		mode string
		code string
		ok   bool
	}{
		{"ok", "", true},
		{"rejected", "xray.config_rejected", false},
		// 环境分类在 validation；Runner 必须保留 config_rejected 与原始输出。
		{"env_missing", "xray.config_rejected", false},
		{"unknown_exit", "xray.unknown_result", false},
		{"unrecognized_exit", "xray.unknown_result", false},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			withMode(t, tc.mode)
			parent := t.TempDir()
			r := NewRunner(bin)
			r.TempParent = parent
			res := r.Check(context.Background(), []byte(`{}`))
			if res.OK != tc.ok || (!tc.ok && res.Code != tc.code) {
				t.Fatalf("result = %#v, want ok=%v code=%s", res, tc.ok, tc.code)
			}
			entries, _ := os.ReadDir(parent)
			if len(entries) != 0 {
				t.Errorf("临时目录未清理: %v", entries)
			}
		})
	}
}

func TestRejectedMessageRetainedForEnvClassification(t *testing.T) {
	withMode(t, "env_missing")
	res := NewRunner(fakeBinary(t)).Check(context.Background(), []byte(`{}`))
	if res.Code != "xray.config_rejected" || !strings.Contains(res.Message, "geoip.dat") {
		t.Fatalf("result = %#v", res)
	}
}

func TestProbeRejectsNonXrayAndMissingBinary(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "not-xray")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho 'not xray'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := Probe(context.Background(), script); got.State != StateNotXray {
		t.Fatalf("非 Xray 状态 = %#v", got)
	}
	r := NewRunner(filepath.Join(dir, "missing"))
	if res := r.Check(context.Background(), []byte(`{}`)); res.Code != "xray.unavailable" {
		t.Fatalf("缺失路径 result = %#v", res)
	}
}

func TestCheckTimeoutKillsProcessGroup(t *testing.T) {
	withMode(t, "timeout")
	parent := t.TempDir()
	r := NewRunner(fakeBinary(t))
	r.Timeout = 400 * time.Millisecond
	r.TempParent = parent
	start := time.Now()
	res := r.Check(context.Background(), []byte(`{}`))
	if res.Code != "xray.timeout" {
		t.Fatalf("result = %#v", res)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("超时返回过慢: %v", time.Since(start))
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 0 {
		t.Errorf("超时后临时目录未清理: %v", entries)
	}
}

func TestSafeEnvExcludesConfDir(t *testing.T) {
	withMode(t, "env")
	t.Setenv("XRAY_LOCATION_CONF", "/should/not/leak")
	r := NewRunner(fakeBinary(t))
	r.AssetDir = "/assets"
	res := r.Check(context.Background(), []byte(`{}`))
	if !res.OK {
		t.Fatalf("env 模式应成功: %#v", res)
	}
	// 输出在成功时被丢弃；直接验证 safeEnv 白名单。
	for _, v := range r.safeEnv() {
		if strings.HasPrefix(v, "XRAY_LOCATION_CONF=") {
			t.Fatalf("XRAY_LOCATION_CONF 泄漏: %s", v)
		}
	}
	foundAsset := false
	for _, v := range r.safeEnv() {
		if v == "XRAY_LOCATION_ASSET=/assets" {
			foundAsset = true
		}
	}
	if !foundAsset {
		t.Error("资产目录未传入")
	}
}

func TestRealBinaryIntegration(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制集成测试")
	}
	if got := Probe(context.Background(), bin); got.State != StateReady {
		t.Fatalf("真实 xray 探测失败: %#v", got)
	}
	r := NewRunner(bin)
	res := r.Check(context.Background(), []byte(`{
  "inbounds": [{"listen":"127.0.0.1","port":0,"protocol":"socks","settings":{}}],
  "outbounds": [{"protocol":"freedom","settings":{}}]
}`))
	if !res.OK {
		t.Fatalf("真实 xray 校验失败: %#v", res)
	}

	rejected := r.Check(context.Background(), []byte(`{"routing":{"rules":[{}]},"outbounds":[]}`))
	if rejected.Code != "xray.config_rejected" || !strings.Contains(rejected.Message, "outboundTag") {
		t.Fatalf("无效 routing 未被拒绝: %#v", rejected)
	}

	certConfig := []byte(`{
	  "inbounds": [{
	    "listen":"127.0.0.1","port":443,"protocol":"vless",
	    "settings":{"decryption":"none","clients":[{"id":"00000000-0000-0000-0000-000000000000"}]},
	    "streamSettings":{"network":"tcp","security":"tls","tlsSettings":{
	      "certificates":[{"certificateFile":"/definitely/missing/xrayforge.pem","keyFile":"/definitely/missing/xrayforge.key"}]
	    }}
	  }],
	  "outbounds": [{"protocol":"freedom","settings":{}}]
	}`)
	cert := r.Check(context.Background(), certConfig)
	if cert.Code != "xray.config_rejected" || !looksLikeCertificateFailure(cert.Message) {
		t.Fatalf("缺失证书未按预期失败: %#v", cert)
	}
}

func looksLikeCertificateFailure(message string) bool {
	lower := strings.ToLower(message)
	return strings.Contains(lower, "certificate") && strings.Contains(lower, "no such file")
}
