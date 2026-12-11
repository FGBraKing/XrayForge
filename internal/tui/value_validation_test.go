package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
)

// appWithConfig 从 JSON 文本构造会话并打开第一个入站表单。
func appWithConfig(t *testing.T, cfg string) *App {
	t.Helper()
	session, err := (&app.ConfigService{}).ParseSession([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(session)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.openInbound(0)
	return a
}

// protocolFormOf 取栈顶的协议表单；入站表单是 protocolForm 的包装。
func protocolFormOf(a *App) *protocolForm {
	top := a.stack[len(a.stack)-1]
	switch form := top.(type) {
	case *protocolForm:
		return form
	case *inboundForm:
		return form.protocolForm
	}
	return nil
}

// inboundWithSettings 构造一个只含 vless 入站的会话，便于测试协议表单校验。
func inboundWithSettings(t *testing.T, settings string) *App {
	t.Helper()
	return appWithConfig(t, `{"inbounds":[{"protocol":"vless","listen":"0.0.0.0","port":443,
    "settings":{"decryption":"none"},"tag":"in"}],"outbounds":[{"protocol":"freedom","settings":{}}]}`)
}

func TestProtocolFormRejectsLetterPort(t *testing.T) {
	a := inboundWithSettings(t, "")
	form := protocolFormOf(a)
	form.values["port"] = strPtr("443a")
	err := form.commit()
	if err == nil {
		t.Fatal("端口含字母应被拒绝")
	}
	if !strings.Contains(err.Error(), "端口") {
		t.Fatalf("错误信息应说明是端口问题，实际 %q", err.Error())
	}
	in := a.session.Working.Inbounds[0]
	if in.PortText() != "443" {
		t.Fatalf("非法端口不应写回，实际 %q", in.PortText())
	}
}

func TestProtocolFormRejectsInvalidListenAddress(t *testing.T) {
	a := inboundWithSettings(t, "")
	form := protocolFormOf(a)
	form.values["listen"] = strPtr("not-an-ip")
	err := form.commit()
	if err == nil {
		t.Fatal("非法监听地址应被拒绝")
	}
	if !strings.Contains(err.Error(), "监听地址") {
		t.Fatalf("错误信息应说明是监听地址问题，实际 %q", err.Error())
	}
	in := a.session.Working.Inbounds[0]
	if got := optionalStringValue(in.Listen); got != "0.0.0.0" {
		t.Fatalf("非法监听地址不应写回，实际 %q", got)
	}
}

func TestProtocolFormAcceptsValidListenForms(t *testing.T) {
	for _, value := range []string{"0.0.0.0", "127.0.0.1", "::1", "localhost", "/run/xray.sock", "@xray"} {
		a := inboundWithSettings(t, "")
		form := protocolFormOf(a)
		form.values["listen"] = strPtr(value)
		if err := form.commit(); err != nil {
			t.Errorf("监听地址 %q 应被接受，实际 %v", value, err)
		}
	}
}

func TestProtocolFormRejectsInvalidDecryption(t *testing.T) {
	a := inboundWithSettings(t, "")
	form := protocolFormOf(a)
	form.values["settings.decryption"] = strPtr("mlkem768x25519plus.bogus.600s.key")
	err := form.commit()
	if err == nil {
		t.Fatal("非法 decryption 应被拒绝")
	}
	if !strings.Contains(err.Error(), "decryption") {
		t.Fatalf("错误信息应指明是 decryption，实际 %q", err.Error())
	}
}

func TestProtocolFormAcceptsGeneratedDecryption(t *testing.T) {
	// 形态取自上游 infra/conf/transport_test.go:518。
	value := "mlkem768x25519plus.native.600s.UKfUEMDdjlEnycTMBP0a08acky8vRRKSrM1MRnaYk3s"
	a := inboundWithSettings(t, "")
	form := protocolFormOf(a)
	form.values["settings.decryption"] = strPtr(value)
	if err := form.commit(); err != nil {
		t.Fatalf("vlessenc 生成的 decryption 应被接受，实际 %v", err)
	}
}

func TestProtocolFormAcceptsValidPortList(t *testing.T) {
	for _, value := range []string{"443", "80,443", "8000-8010"} {
		a := inboundWithSettings(t, "")
		form := protocolFormOf(a)
		form.values["port"] = strPtr(value)
		if err := form.commit(); err != nil {
			t.Errorf("端口 %q 应被接受，实际 %v", value, err)
		}
	}
}

// strPtr 返回指向文本的指针，供测试直接设置表单值。
func strPtr(text string) *string {
	return &text
}
