package domain

import (
	"strings"
	"testing"
)

type specSample struct {
	Base
	Name Optional[string]
}

func TestMustRegisterAcceptsConsistentSpec(t *testing.T) {
	spec := MustRegister[specSample]("specSample", []FieldSpec{{Name: "name", GoName: "Name", Verified: true}})
	if got, ok := spec.Field("NAME"); !ok || got.Name != "name" {
		t.Fatalf("大小写不敏感匹配失败: %#v, %v", got, ok)
	}
}

func TestMustRegisterRejectsMissingGoField(t *testing.T) {
	type missing struct {
		Base
	}
	defer func() {
		if recover() == nil {
			t.Fatal("不存在的 GoName 应 panic")
		}
	}()
	MustRegister[missing]("missingGoField", []FieldSpec{{Name: "x", GoName: "X"}})
}

func TestMustRegisterRejectsUnregisteredExportedField(t *testing.T) {
	type extra struct {
		Base
		Name string
	}
	defer func() {
		if recover() == nil {
			t.Fatal("未登记的导出字段应 panic")
		}
	}()
	MustRegister[extra]("extraField", nil)
}

func TestAllJSONFieldsVerified(t *testing.T) {
	var checked int
	for _, spec := range registry.m {
		for _, field := range spec.Fields() {
			if field.Kind == FieldKindDispatch {
				continue
			}
			checked++
			if !field.Verified {
				t.Errorf("%s.%s 仍有 Verified=false（DEBT-04 B1 后不应存在未核实的 JSON 字段）", spec.TypeName, field.Name)
			}
		}
	}
	if checked == 0 {
		t.Fatal("守护覆盖不完整：未检查任何 JSON 字段")
	}
}

func TestVLESSOutboundAndFreedomSubstructureFacts(t *testing.T) {
	cases := map[string]map[string]string{
		"VLESSOutboundSettings": {
			"multiplex": "maxInnerConns",
			"reverse":   "tag",
			"testseed":  "uint32",
		},
		"FreedomSettings": {
			"fragment":   "Int32Range",
			"noise":      "已移除",
			"noises":     "rand/str/hex/base64",
			"ipsBlocked": "StringList",
			"firewall":   "allow/block",
			"finalRules": "废弃别名",
		},
	}
	for typeName, fields := range cases {
		var spec *TypeSpec
		for _, s := range registry.m {
			if s.TypeName == typeName {
				spec = s
				break
			}
		}
		if spec == nil {
			t.Fatalf("未找到声明表 %s", typeName)
		}
		for name, token := range fields {
			field, ok := spec.Field(name)
			if !ok || !field.Verified {
				t.Errorf("%s.%s 未核实（found=%v, verified=%v）", typeName, name, ok, ok && field.Verified)
				continue
			}
			if !strings.Contains(field.ConstraintSource, token) {
				t.Errorf("%s.%s 的 ConstraintSource 缺少 %q: %s", typeName, name, token, field.ConstraintSource)
			}
		}
	}
}

func TestStreamSettingsSecuritySubstructureFacts(t *testing.T) {
	tokens := map[string]string{
		"tlsSettings":     "allowInsecure",
		"realitySettings": "target",
		"sockopt":         "tcpFastOpen",
	}
	for name, token := range tokens {
		field, ok := StreamSettingsSpec.Field(name)
		if !ok || !field.Verified {
			t.Errorf("streamSettings.%s 未核实（found=%v）", name, ok)
			continue
		}
		if !strings.Contains(field.ConstraintSource, token) {
			t.Errorf("streamSettings.%s 的 ConstraintSource 缺少 %q: %s", name, token, field.ConstraintSource)
		}
	}
}

func TestStreamSettingsTransportSubstructureFacts(t *testing.T) {
	tokens := map[string]string{
		"rawSettings":         "TCPConfig",
		"tcpSettings":         "header",
		"xhttpSettings":       "mode",
		"splithttpSettings":   "SplitHTTPConfig",
		"kcpSettings":         "mtu≥21",
		"grpcSettings":        "idle_timeout",
		"wsSettings":          "heartbeatPeriod",
		"httpupgradeSettings": "host",
		"hysteriaSettings":    "version 必须为 2",
		"masqueSettings":      "warp",
		"xdriveSettings":      "service",
	}
	for name, token := range tokens {
		field, ok := StreamSettingsSpec.Field(name)
		if !ok || !field.Verified {
			t.Errorf("streamSettings.%s 未核实（found=%v）", name, ok)
			continue
		}
		if !strings.Contains(field.ConstraintSource, token) {
			t.Errorf("streamSettings.%s 的 ConstraintSource 缺少 %q: %s", name, token, field.ConstraintSource)
		}
	}
}

func TestGeodataAndSegmentSubstructureFacts(t *testing.T) {
	checks := []struct {
		spec  *TypeSpec
		name  string
		token string
	}{
		{SniffingSpec, "domainsExcluded", "geodata"},
		{SniffingSpec, "ipsExcluded", "geoip"},
		{DNSSpec, "hosts", "Domain_Full"},
		{RoutingSpec, "rules", "outboundTag"},
	}
	for _, check := range checks {
		field, ok := check.spec.Field(check.name)
		if !ok || !field.Verified {
			t.Errorf("%s.%s 未核实（found=%v）", check.spec.TypeName, check.name, ok)
			continue
		}
		if !strings.Contains(field.ConstraintSource, check.token) {
			t.Errorf("%s.%s 的 ConstraintSource 缺少 %q: %s", check.spec.TypeName, check.name, check.token, field.ConstraintSource)
		}
	}
}

func TestRemainingRawSubstructureFacts(t *testing.T) {
	checks := []struct {
		spec  *TypeSpec
		name  string
		token string
	}{
		{OutboundSpec, "proxySettings", "已移除"},
		{PolicySpec, "levels", "bufferSize"},
		{RoutingSpec, "balancers", "Duration"},
		{TrojanUserSpec, "password", "未检查空密码"},
		{TrojanInboundSpec, "fallbacks", "同构"},
		{VMessInboundSpec, "default", "level"},
	}
	for _, check := range checks {
		field, ok := check.spec.Field(check.name)
		if !ok || !field.Verified {
			t.Errorf("%s.%s 未核实（found=%v）", check.spec.TypeName, check.name, ok)
			continue
		}
		if !strings.Contains(field.ConstraintSource, check.token) {
			t.Errorf("%s.%s 的 ConstraintSource 缺少 %q: %s", check.spec.TypeName, check.name, check.token, field.ConstraintSource)
		}
	}
}

func TestFieldSpecReturnsDeepCopy(t *testing.T) {
	min := 1.0
	spec := &TypeSpec{fields: []FieldSpec{{
		Name: "n", Enum: []string{"a"}, Min: &min,
		Condition: &Condition{Is: []string{"x"}},
	}}}
	got, _ := spec.Field("n")
	got.Enum[0] = "changed"
	*got.Min = 99
	got.Condition.Is[0] = "changed"
	again, _ := spec.Field("n")
	if again.Enum[0] != "a" || *again.Min != 1 || again.Condition.Is[0] != "x" {
		t.Fatal("调用方修改 FieldSpec 会污染声明表")
	}
}
