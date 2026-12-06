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
		{"Xray 26.11.9 (Xray, Penetrates Everything.) Custom (go1.27.3 darwin/arm64)\nA unified platform", "26.11.9", true},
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
	if got.State != StateReady || got.Version.String() != "26.11.9" {
		t.Errorf("fake xray 探测 = %#v", got)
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
		{"env_missing", "xray.env_missing", false},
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
	r := NewRunner(bin)
	res := r.Check(context.Background(), []byte(`{
  "inbounds": [{"listen":"127.0.0.1","port":0,"protocol":"socks","settings":{}}],
  "outbounds": [{"protocol":"freedom","settings":{}}]
}`))
	if !res.OK {
		t.Fatalf("真实 xray 校验失败: %#v", res)
	}
}
