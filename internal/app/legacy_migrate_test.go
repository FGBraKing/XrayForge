package app

import (
	"context"
	"os"
	"strings"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/xray"
)

const legacyUUID = "b831381d-6324-4d53-ad4f-8cda48b30811"

func legacySession(t *testing.T, protocol, settings string) *Session {
	t.Helper()
	config := `{"inbounds":[],"outbounds":[{"protocol":"` + protocol + `","tag":"proxy","settings":` + settings + `}]}`
	s, err := (&ConfigService{}).ParseSession([]byte(config))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMigrateLegacySettingsByProtocol(t *testing.T) {
	cases := []struct {
		protocol string
		settings string
		want     []string
	}{
		{"vmess", `{"vnext":[{"address":"example.com","port":443,"users":[{"id":"` + legacyUUID + `","security":"auto"}]}]}`,
			[]string{`"address"`, `"port"`, `"id"`, `"security"`}},
		{"vless", `{"vnext":[{"address":"example.com","port":443,"users":[{"id":"` + legacyUUID + `","flow":""}]}]}`,
			[]string{`"address"`, `"port"`, `"id"`, `"flow"`, `"encryption": "none"`}},
		{"shadowsocks", `{"servers":[{"address":"example.com","port":8388,"method":"aes-256-gcm","password":"pw"}]}`,
			[]string{`"address"`, `"port"`, `"method"`, `"password"`}},
		{"trojan", `{"servers":[{"address":"example.com","port":443,"password":"pw"}]}`,
			[]string{`"address"`, `"port"`, `"password"`}},
		{"socks", `{"servers":[{"address":"example.com","port":1080,"user":"u","pass":"p"}]}`,
			[]string{`"address"`, `"port"`, `"user"`, `"pass"`}},
	}
	for _, tc := range cases {
		t.Run(tc.protocol, func(t *testing.T) {
			s := legacySession(t, tc.protocol, tc.settings)
			preview, err := s.PreviewOutboundMigration(0)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.want {
				if !strings.Contains(preview.JSON, want) {
					t.Errorf("迁移结果缺少 %s:\n%s", want, preview.JSON)
				}
			}
			if strings.Contains(preview.JSON, `"vnext"`) || strings.Contains(preview.JSON, `"servers"`) {
				t.Errorf("迁移结果仍含旧形态键:\n%s", preview.JSON)
			}
			if len(preview.Added) == 0 {
				t.Error("Added 不应为空")
			}
		})
	}
}

func TestMigrateLegacySettingsPreservesCommentsAndUnknownKeys(t *testing.T) {
	settings := `{
  // 旧配置，迁移后请核对
  "vnext": [
    {/* 地址待核对 */ "address":"example.com", /* 端口由用户核对 */ "port":443,"users":[{"id":"` + legacyUUID + `","alterId":0}]}
  ],
  "note": "keep"
}`
	s := legacySession(t, "vmess", settings)
	preview, err := s.PreviewOutboundMigration(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// 旧配置，迁移后请核对", "/* 地址待核对 */", "/* 端口由用户核对 */", `"alterId"`, `"note": "keep"`} {
		if !strings.Contains(preview.JSON, want) {
			t.Errorf("迁移结果缺少 %q:\n%s", want, preview.JSON)
		}
	}
	if len(preview.Unmapped) != 1 || preview.Unmapped[0] != "alterId" {
		t.Errorf("Unmapped = %v, want [alterId]", preview.Unmapped)
	}
	if strings.Index(preview.JSON, `"note"`) < strings.Index(preview.JSON, `"address"`) {
		t.Errorf("未在原 vnext 位置展开新键:\n%s", preview.JSON)
	}
}

func TestMigrateLegacySettingsUnsafeShapes(t *testing.T) {
	cases := []struct {
		name     string
		protocol string
		settings string
		wantMsg  string
	}{
		{"多元素", "shadowsocks", `{"servers":[{"address":"a"},{"address":"b"}]}`, "恰好一个元素"},
		{"空数组", "shadowsocks", `{"servers":[]}`, "恰好一个元素"},
		{"非对象", "shadowsocks", `{"servers":["x"]}`, "必须是对象"},
		{"用户多元素", "vmess", `{"vnext":[{"address":"a","port":1,"users":[{"id":"x"},{"id":"y"}]}]}`, "users"},
		{"顶层冲突", "trojan", `{"password":"top","servers":[{"address":"a","port":1,"password":"pw"}]}`, "顶层已存在 password"},
		{"无旧键", "trojan", `{"address":"a","port":1,"password":"pw"}`, "无需迁移"},
		{"不支持协议", "freedom", `{"servers":[{"address":"a"}]}`, "不支持"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := legacySession(t, tc.protocol, tc.settings)
			_, err := s.PreviewOutboundMigration(0)
			if err == nil {
				t.Fatal("应拒绝迁移")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("错误 %q 不含 %q", err, tc.wantMsg)
			}
			if strings.Contains(err.Error(), "pw") || strings.Contains(err.Error(), "secret") {
				t.Errorf("错误中泄露凭据: %q", err)
			}
		})
	}
}

func TestPreviewOutboundMigrationDoesNotMutateBeforeApply(t *testing.T) {
	settings := `{"vnext":[{"address":"example.com","port":443,"users":[{"id":"` + legacyUUID + `"}]}]}`
	s := legacySession(t, "vmess", settings)
	before, err := s.JSON()
	if err != nil {
		t.Fatal(err)
	}
	preview, err := s.PreviewOutboundMigration(0)
	if err != nil {
		t.Fatal(err)
	}
	afterPreview, err := s.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(afterPreview) {
		t.Fatal("预览阶段不应修改会话")
	}
	if err := s.SetProtocolSettingsJSON(domain.ProtocolOutbound, 0, preview.JSON); err != nil {
		t.Fatal(err)
	}
	if !s.Dirty {
		t.Error("应用迁移后应落脏标记")
	}
	applied := s.ProtocolSettingsJSON(domain.ProtocolOutbound, 0)
	if strings.Contains(applied, `"vnext"`) || !strings.Contains(applied, `"address"`) {
		t.Errorf("迁移未生效: %s", applied)
	}
	if _, err := s.PreviewOutboundMigration(0); err == nil {
		t.Error("已迁移的出站不应再次迁移")
	}
}

func TestMigrateLegacySettingsRejectsOutOfRange(t *testing.T) {
	s := legacySession(t, "vmess", `{"vnext":[{"address":"a","port":443,"users":[{"id":"`+legacyUUID+`"}]}]}`)
	if _, err := s.PreviewOutboundMigration(-1); err == nil {
		t.Error("负数索引应报错")
	}
	if _, err := s.PreviewOutboundMigration(1); err == nil {
		t.Error("越界索引应报错")
	}
	v, err := jsonx.Parse([]byte(`[]`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrateLegacySettings("vmess", v); err == nil {
		t.Error("settings 非对象应报错")
	}
}

// 标准 SOCKS 旧形态把认证放在 servers[0].users[0]，见官方样本
// reference/Xray-examples/Socks5-TLS/config_client.jsonc:37-47。
func TestMigrateSOCKSStandardNestedUsers(t *testing.T) {
	settings := `{"servers":[{"address":"example.com","port":1080,"users":[{"user":"alice","pass":"s3cret","level":2}]}]}`
	s := legacySession(t, "socks", settings)
	preview, err := s.PreviewOutboundMigration(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"address": "example.com"`, `"port": 1080`, `"user": "alice"`, `"pass": "s3cret"`, `"level": 2`} {
		if !strings.Contains(preview.JSON, want) {
			t.Errorf("迁移结果缺少 %s:\n%s", want, preview.JSON)
		}
	}
	for _, gone := range []string{`"servers"`, `"users"`} {
		if strings.Contains(preview.JSON, gone) {
			t.Errorf("迁移结果仍含旧形态键 %s:\n%s", gone, preview.JSON)
		}
	}
	for _, name := range []string{"address", "port", "user", "pass", "level"} {
		found := false
		for _, added := range preview.Added {
			if added == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Added 缺少 %s: %v", name, preview.Added)
		}
	}
	if len(preview.Unmapped) != 0 {
		t.Errorf("Unmapped = %v, want 空", preview.Unmapped)
	}
	if err := s.SetProtocolSettingsJSON(domain.ProtocolOutbound, 0, preview.JSON); err != nil {
		t.Fatal(err)
	}
	applied := s.ProtocolSettingsJSON(domain.ProtocolOutbound, 0)
	if !strings.Contains(applied, `"user": "alice"`) || !strings.Contains(applied, `"pass": "s3cret"`) {
		t.Errorf("应用后认证信息丢失: %s", applied)
	}
}

func TestMigrateSOCKSUnsafeUsersShapes(t *testing.T) {
	cases := []struct {
		name     string
		settings string
		wantMsg  string
	}{
		{"空 users", `{"servers":[{"address":"a","port":1,"users":[]}]}`, "servers[0].users"},
		{"两个用户", `{"servers":[{"address":"a","port":1,"users":[{"user":"u2","pass":"secret-pw"},{"user":"u3","pass":"x"}]}]}`, "servers[0].users"},
		{"非数组", `{"servers":[{"address":"a","port":1,"users":"x"}]}`, "servers[0].users"},
		{"元素非对象", `{"servers":[{"address":"a","port":1,"users":["x"]}]}`, "servers[0].users"},
		{"服务器与用户同名冲突", `{"servers":[{"address":"a","port":1,"level":1,"users":[{"user":"u","pass":"secret-pw","level":2}]}]}`, "level"},
		{"顶层已有 user", `{"user":"top","servers":[{"address":"a","port":1,"users":[{"user":"u","pass":"secret-pw"}]}]}`, "顶层已存在 user"},
		{"顶层已有 users", `{"users":[],"servers":[{"address":"a","port":1,"users":[{"user":"u","pass":"secret-pw"}]}]}`, "顶层已存在 users"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := legacySession(t, "socks", tc.settings)
			_, err := s.PreviewOutboundMigration(0)
			if err == nil {
				t.Fatal("应拒绝迁移")
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("错误 %q 不含 %q", err, tc.wantMsg)
			}
			if strings.Contains(err.Error(), "secret-pw") {
				t.Errorf("错误中泄露凭据: %q", err)
			}
		})
	}
}

// 未识别的 users 不得被无条件跳过：必须保留并进入 Unmapped 告警。
func TestMigrateUnknownUsersNotSilentlyDropped(t *testing.T) {
	settings := `{"servers":[{"address":"example.com","port":8388,"method":"aes-256-gcm","password":"pw","users":[{"user":"u"}]}]}`
	s := legacySession(t, "shadowsocks", settings)
	preview, err := s.PreviewOutboundMigration(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Unmapped) != 1 || preview.Unmapped[0] != "users" {
		t.Errorf("Unmapped = %v, want [users]", preview.Unmapped)
	}
	if !strings.Contains(preview.JSON, `"users"`) {
		t.Errorf("未识别的 users 被删除:\n%s", preview.JSON)
	}
}

// OQ-33：multiplex 属于上游 VMess/VLESS 出站结构体的 json tag，应显式展开而非告警。
func TestMigrateMultiplexField(t *testing.T) {
	cases := []struct {
		protocol string
		settings string
	}{
		{"vmess", `{"vnext":[{"address":"example.com","port":443,/* 复用配置 */"multiplex":{"enabled":true},"users":[{"id":"` + legacyUUID + `"}]}]}`},
		{"vless", `{"vnext":[{"address":"127.0.0.1","port":443,/* 复用配置 */"multiplex":{"enabled":true},"users":[{"id":"` + legacyUUID + `"}]}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.protocol, func(t *testing.T) {
			s := legacySession(t, tc.protocol, tc.settings)
			preview, err := s.PreviewOutboundMigration(0)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(preview.JSON, `"multiplex"`) || !strings.Contains(preview.JSON, `"enabled": true`) {
				t.Errorf("multiplex 未保留:\n%s", preview.JSON)
			}
			if !strings.Contains(preview.JSON, "/* 复用配置 */") {
				t.Errorf("multiplex 注释丢失:\n%s", preview.JSON)
			}
			for _, name := range preview.Unmapped {
				if name == "multiplex" {
					t.Errorf("multiplex 不应进入 Unmapped: %v", preview.Unmapped)
				}
			}
			found := false
			for _, name := range preview.Added {
				if name == "multiplex" {
					found = true
				}
			}
			if !found {
				t.Errorf("Added 缺少 multiplex: %v", preview.Added)
			}
		})
	}
}

// 迁移输出必须直接交真实 Xray 校验；五种协议均使用有旧形态依据的输入，
// SOCKS 必须携带嵌套认证（官方样本 Socks5-TLS/config_client.jsonc:37-47）。
func TestMigratedOutputPassesNativeValidation(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	cases := []struct {
		protocol string
		settings string
	}{
		{"vmess", `{"vnext":[{"address":"example.com","port":443,"users":[{"id":"` + legacyUUID + `","security":"auto"}]}]}`},
		{"vless", `{"vnext":[{"address":"127.0.0.1","port":443,"users":[{"id":"` + legacyUUID + `"}]}]}`},
		{"shadowsocks", `{"servers":[{"address":"example.com","port":8388,"method":"aes-256-gcm","password":"pw"}]}`},
		{"trojan", `{"servers":[{"address":"127.0.0.1","port":443,"password":"pw"}]}`},
		{"socks", `{"servers":[{"address":"127.0.0.1","port":1080,"users":[{"user":"u","pass":"p"}]}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.protocol, func(t *testing.T) {
			s := legacySession(t, tc.protocol, tc.settings)
			preview, err := s.PreviewOutboundMigration(0)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.SetProtocolSettingsJSON(domain.ProtocolOutbound, 0, preview.JSON); err != nil {
				t.Fatal(err)
			}
			full, err := s.JSON()
			if err != nil {
				t.Fatal(err)
			}
			r := xray.NewRunner(bin)
			r.TempParent = t.TempDir()
			if res := r.Check(context.Background(), full); !res.OK {
				t.Fatalf("迁移输出未被原生校验接受: %#v\n%s", res, full)
			}
		})
	}
}
