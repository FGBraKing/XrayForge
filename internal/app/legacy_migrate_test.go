package app

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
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
