package tui

import (
	"strings"
	"testing"

	"XrayForge/internal/domain"
)

// 兼容矩阵依据 reference 快照 infra/conf/transport_internet.go:18-48,82-152。
func TestStreamFieldCompatibilityMatrix(t *testing.T) {
	cases := []struct {
		name     string
		network  string
		security string
		want     bool
	}{
		{"network", "ws", "", true},
		{"security", "ws", "", true},
		{"sockopt", "ws", "reality", true},
		{"tlsSettings", "", "tls", true},
		{"tlsSettings", "grpc", "tls", true},
		{"tlsSettings", "ws", "", false},
		{"tlsSettings", "ws", "reality", false},
		{"realitySettings", "raw", "reality", true},
		{"realitySettings", "grpc", "reality", true},
		{"realitySettings", "ws", "reality", true},
		{"realitySettings", "ws", "tls", false},
		{"rawSettings", "", "", true},
		{"tcpSettings", "raw", "", true},
		{"xhttpSettings", "splithttp", "", true},
		{"splithttpSettings", "xhttp", "", true},
		{"kcpSettings", "mkcp", "", true},
		{"kcpSettings", "kcp", "", true},
		{"grpcSettings", "tcp", "", false},
		{"wsSettings", "websocket", "", true},
		{"wsSettings", "grpc", "", false},
		{"httpupgradeSettings", "ws", "", false},
		{"hysteriaSettings", "hysteria", "", true},
		{"masqueSettings", "masque", "", true},
		{"xdriveSettings", "xdrive", "", true},
	}
	for _, tc := range cases {
		got, reason := streamFieldCompatibility(tc.name, tc.network, tc.security)
		if got != tc.want {
			t.Errorf("%s network=%q security=%q = %v，期望 %v（原因 %q）",
				tc.name, tc.network, tc.security, got, tc.want, reason)
		}
		if !got && reason == "" {
			t.Errorf("%s network=%q security=%q 不兼容但缺少原因", tc.name, tc.network, tc.security)
		}
	}
}

func TestStreamProtocolAliases(t *testing.T) {
	cases := map[string]string{
		"":          "tcp",
		"raw":       "tcp",
		"tcp":       "tcp",
		"xhttp":     "splithttp",
		"splithttp": "splithttp",
		"kcp":       "mkcp",
		"mkcp":      "mkcp",
		"ws":        "websocket",
		"websocket": "websocket",
		"grpc":      "grpc",
	}
	for in, want := range cases {
		if got := domain.StreamProtocolName(in); got != want {
			t.Errorf("StreamProtocolName(%q) = %q，期望 %q", in, got, want)
		}
	}
}

// 默认视图只显示与当前 network / security 兼容的字段，a 可展开全量并标注原因。
func TestStreamScreenFiltersIncompatibleFields(t *testing.T) {
	a := testApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	stream.applyScalar("network", "ws")
	stream.applyScalar("security", "tls")

	visible := stream.visibleFields()
	for _, want := range []string{"network", "security", "tlsSettings", "wsSettings", "sockopt"} {
		if !containsString(visible, want) {
			t.Errorf("兼容字段缺少 %q：%v", want, visible)
		}
	}
	for _, hidden := range []string{"realitySettings", "grpcSettings", "rawSettings", "tcpSettings", "kcpSettings"} {
		if containsString(visible, hidden) {
			t.Errorf("network=ws security=tls 时不应显示 %q：%v", hidden, visible)
		}
	}
	if view := stripANSI(stream.View(120)); strings.Contains(view, "grpcSettings") {
		t.Errorf("默认视图显示了不兼容字段：\n%s", view)
	}
	if footer := stripANSI(stream.Footer()); !strings.Contains(footer, "已隐藏") {
		t.Errorf("底部未提示隐藏字段数：%q", footer)
	}

	pressKey(a, "a")
	if len(stream.visibleFields()) != len(streamEditableFields()) {
		t.Fatalf("a 未展开全部字段：%v", stream.visibleFields())
	}
	view := stripANSI(stream.View(120))
	if !strings.Contains(view, "grpcSettings") || !strings.Contains(view, "[仅 network=grpc 时生效]") {
		t.Fatalf("全部字段视图缺少不生效原因：\n%s", view)
	}
	if footer := stripANSI(stream.Footer()); !strings.Contains(footer, "已显示全部字段") {
		t.Errorf("底部未提示已显示全部：%q", footer)
	}

	pressKey(a, "a")
	if containsString(stream.visibleFields(), "grpcSettings") {
		t.Fatal("再次按 a 未恢复兼容过滤")
	}
}

// method 非空时覆盖 network，过滤与标题都应反映实际生效的传输。
func TestStreamEffectiveNetworkFollowsMethod(t *testing.T) {
	a := testApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	stream.applyScalar("network", "ws")
	stream.applyScalar("method", "grpc")

	visible := stream.visibleFields()
	if !containsString(visible, "grpcSettings") || containsString(visible, "wsSettings") {
		t.Fatalf("method 未覆盖 network：%v", visible)
	}
	if view := stripANSI(stream.View(160)); !strings.Contains(view, "method=grpc（覆盖 network）") {
		t.Fatalf("标题未说明 method 覆盖：\n%s", view)
	}
}

// security=reality 且 network 不受支持时给出醒目警告，但不隐藏 realitySettings。
func TestStreamScreenWarnsRealityOnUnsupportedNetwork(t *testing.T) {
	a := testApp(t)
	a.push(newStreamScreen(a, domain.ProtocolInbound, 0))
	stream := a.stack[len(a.stack)-1].(*streamScreen)
	stream.applyScalar("network", "ws")
	stream.applyScalar("security", "reality")

	if !containsString(stream.visibleFields(), "realitySettings") {
		t.Fatal("security=reality 时 realitySettings 应保持可见")
	}
	view := stripANSI(stream.View(160))
	if !strings.Contains(view, "不支持 network=ws") {
		t.Fatalf("未提示 REALITY 网络限制：\n%s", view)
	}
}
