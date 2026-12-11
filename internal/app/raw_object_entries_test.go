package app

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
)

func rawObjectSession(t *testing.T) *Session {
	t.Helper()
	session, err := (&ConfigService{}).ParseSession([]byte(`{"inbounds":[{"protocol":"vless",
		"settings":{"decryption":"none"},
		"streamSettings":{"network":"ws","security":"tls","tlsSettings":{
			"serverName":"example.com","certificates":[{"certificateFile":"/a.pem"}],
			"allowInsecure":false,"x-extra":"keep"}}}],"outbounds":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestRawObjectEntriesPreserveOrderAndUnknownKeys(t *testing.T) {
	session := rawObjectSession(t)
	stream := session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if stream == nil {
		t.Fatal("streamSettings 未解析")
	}
	entries, err := session.RawObjectEntries(stream, "TLSSettings")
	if err != nil {
		t.Fatal(err)
	}
	wantKeys := []string{"serverName", "certificates", "allowInsecure", "x-extra"}
	if len(entries) != len(wantKeys) {
		t.Fatalf("entries=%#v", entries)
	}
	for i, want := range wantKeys {
		if entries[i].Key != want {
			t.Fatalf("第 %d 个键 = %q，期望 %q", i, entries[i].Key, want)
		}
	}
	if entries[0].Kind != "string" || entries[0].Value != "example.com" {
		t.Fatalf("serverName = %#v", entries[0])
	}
	if entries[1].Kind != "array" || !strings.Contains(entries[1].Value, "certificateFile") {
		t.Fatalf("certificates = %#v", entries[1])
	}
	if entries[2].Kind != "bool" || entries[2].Value != "false" {
		t.Fatalf("allowInsecure = %#v", entries[2])
	}
}

func TestRawObjectEntryWritesKeepOtherKeys(t *testing.T) {
	session := rawObjectSession(t)
	stream := session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := session.SetRawObjectEntry(stream, "TLSSettings", "serverName", "string", "other.example"); err != nil {
		t.Fatal(err)
	}
	if err := session.SetRawObjectEntry(stream, "TLSSettings", "allowInsecure", "bool", "true"); err != nil {
		t.Fatal(err)
	}
	if err := session.AddRawObjectEntry(stream, "TLSSettings", "customPort", "8443"); err != nil {
		t.Fatal(err)
	}
	raw := session.RawFieldJSON(stream, "TLSSettings")
	for _, want := range []string{`"serverName": "other.example"`, `"allowInsecure": true`, `"customPort": 8443`, `"x-extra": "keep"`} {
		if !strings.Contains(raw, want) {
			t.Fatalf("写回后缺少 %s：\n%s", want, raw)
		}
	}
	if err := session.DeleteRawObjectEntry(stream, "TLSSettings", "certificates"); err != nil {
		t.Fatal(err)
	}
	raw = session.RawFieldJSON(stream, "TLSSettings")
	if strings.Contains(raw, "certificates") {
		t.Fatalf("删除后仍存在 certificates：\n%s", raw)
	}
	if !strings.Contains(raw, `"x-extra": "keep"`) {
		t.Fatalf("删除其他键时未知键被丢弃：\n%s", raw)
	}
}

func TestRawObjectEntryValidation(t *testing.T) {
	session := rawObjectSession(t)
	stream := session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if err := session.SetRawObjectEntry(stream, "TLSSettings", "serverName", "number", "not-a-number"); err == nil {
		t.Fatal("非法数字应报错")
	}
	if err := session.AddRawObjectEntry(stream, "TLSSettings", "serverName", `"dup"`); err == nil {
		t.Fatal("重复键应报错")
	}
	if err := session.AddRawObjectEntry(stream, "TLSSettings", "", `"x"`); err == nil {
		t.Fatal("空键名应报错")
	}
	entries, err := session.RawObjectEntries(nil, "TLSSettings")
	if err != nil || len(entries) != 0 {
		t.Fatalf("未配置的子对象应返回空列表：entries=%#v err=%v", entries, err)
	}
}

func TestRawObjectEntriesSupportRootArray(t *testing.T) {
	session := rawObjectSession(t)
	if err := session.SetStreamRaw(domain.ProtocolInbound, 0, "tlsSettings", `["one","two"]`); err != nil {
		t.Fatal(err)
	}
	stream := session.ExistingStreamSettings(domain.ProtocolInbound, 0)
	entries, err := session.RawObjectEntries(stream, "TLSSettings")
	if err != nil {
		t.Fatalf("数组根节点应可展开：%v", err)
	}
	if len(entries) != 2 || entries[0].Index != 0 || entries[1].Value != "two" {
		t.Fatalf("entries=%#v", entries)
	}
}
