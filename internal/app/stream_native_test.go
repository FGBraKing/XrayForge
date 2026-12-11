package app

import (
	"context"
	"os"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

// 真实 Xray 验证结构化写回的 TLS / WS / sockopt 仍是合法配置。
// 使用私网地址与占位证书路径；原生校验只解析并检查文件存在性时会报证书缺失，
// 因此这里使用不触发证书加载的无证书 TLS 配置。
func TestStructuredStreamObjectPassesNativeValidation(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	s := newActionSession(t, `{"inbounds":[{"protocol":"vless","listen":"127.0.0.1","port":18443,
		"settings":{"decryption":"none"},"streamSettings":{"network":"ws","security":"tls"}}],
		"outbounds":[{"protocol":"freedom","settings":{}}]}`)
	stream := s.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := s.SetRawObjectEntry(stream, "TLSSettings", "serverName", "string", "example.com"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRawObjectEntry(stream, "TLSSettings", "alpn", "array", `["h2","http/1.1"]`); err == nil {
		t.Fatal("数组应使用 JSON 写入接口")
	}
	if err := s.SetRawObjectEntryJSON(stream, "TLSSettings", "alpn", `["h2","http/1.1"]`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRawObjectEntryJSON(stream, "WSSettings", "path", `"/structured"`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRawObjectEntry(stream, "SocketSettings", "domainStrategy", "string", "useip"); err != nil {
		t.Fatal(err)
	}
	runner := xray.NewRunner(bin)
	s.SetNativeChecker(NewNativeAdapter(runner), validation.AlignedVersion)
	issues, err := s.ValidateAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range issues {
		if issue.Severity == validation.SeverityError && issue.Source != validation.SourceXray {
			t.Fatalf("本地校验出现 error: %#v", issue)
		}
		if issue.Severity == validation.SeverityError && issue.Code == "xray.config_rejected" {
			t.Fatalf("真实 Xray 拒绝结构化写回配置: %s", issue.Message)
		}
	}
}
