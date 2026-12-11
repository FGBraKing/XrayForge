package app

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

func parseDefaultTestSession(t *testing.T, text string) *Session {
	t.Helper()
	s, err := (&ConfigService{}).ParseSession([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestProtocolDefaultCoversSupportedProtocols(t *testing.T) {
	for _, kind := range []domain.ProtocolKind{domain.ProtocolInbound, domain.ProtocolOutbound} {
		for _, name := range domain.ProtocolNames(kind) {
			info, ok := domain.ProtocolInfoFor(kind, name)
			if !ok || !info.Supported {
				continue
			}
			if raw, ok := ProtocolDefault(kind, name); !ok || strings.TrimSpace(raw) == "" {
				t.Errorf("%v/%s 缺少默认 settings", kind, name)
			}
		}
	}
	if _, ok := ProtocolDefault(domain.ProtocolInbound, "not-a-protocol"); ok {
		t.Fatal("未知协议不应返回默认模板")
	}
}

func TestApplyProtocolDefaultOnlyToBlankSettings(t *testing.T) {
	s := parseDefaultTestSession(t, `{"inbounds":[{"protocol":"socks"}],"outbounds":[{"protocol":"freedom"}]}`)
	if !s.ProtocolSettingsEmpty(domain.ProtocolInbound, 0) || !s.ProtocolSettingsEmpty(domain.ProtocolOutbound, 0) {
		t.Fatal("新建条目应被判定为空白 settings")
	}
	raw, ok := ProtocolDefault(domain.ProtocolInbound, "vmess")
	if !ok {
		t.Fatal("缺少 VMess 入站默认模板")
	}
	if err := s.ApplyProtocolDefault(domain.ProtocolInbound, 0, "vmess", raw); err != nil {
		t.Fatal(err)
	}
	entry := s.Working.Inbounds[0]
	if entry.Protocol != "vmess" || entry.Settings == nil || entry.Settings.Raw == nil {
		t.Fatalf("默认模板未写入: %+v", entry)
	}
	if !strings.Contains(string(jsonx.Stringify(entry.Settings.Raw)), "00000000-0000-0000-0000-000000000000") {
		t.Fatalf("默认 settings 未生效: %s", jsonx.Stringify(entry.Settings.Raw))
	}
	if s.ProtocolSettingsEmpty(domain.ProtocolInbound, 0) {
		t.Fatal("套用模板后不应再被判定为空白")
	}

	custom := parseDefaultTestSession(t, `{"inbounds":[{"protocol":"socks","settings":{"custom":"keep","x-extra":{"a":1}}}]}`)
	rawOut, _ := ProtocolDefault(domain.ProtocolInbound, "vmess")
	if err := custom.ApplyProtocolDefault(domain.ProtocolInbound, 0, "vmess", rawOut); err != nil {
		t.Fatal(err)
	}
	got := string(jsonx.Stringify(custom.Working.Inbounds[0].Settings.Raw))
	if !strings.Contains(got, "custom") || !strings.Contains(got, "x-extra") {
		t.Fatalf("已有 Raw 不应被覆盖: %s", got)
	}
	if strings.Contains(got, "00000000-0000-0000-0000-000000000000") {
		t.Fatalf("已有配置不应被套用默认模板: %s", got)
	}
}
