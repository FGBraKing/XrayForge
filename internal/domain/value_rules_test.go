package domain

import "testing"

func TestValidateValueAcceptsLegalValues(t *testing.T) {
	cases := []struct {
		name  string
		rule  ValueRule
		value string
	}{
		{"端口", ValueRule{Kind: ValuePort}, "443"},
		{"端口上界", ValueRule{Kind: ValuePort}, "65535"},
		{"端口列表", ValueRule{Kind: ValuePortList}, "80,443,8000-8010"},
		{"整数", ValueRule{Kind: ValueInt}, "42"},
		{"数字", ValueRule{Kind: ValueNumber}, "1.5"},
		{"布尔", ValueRule{Kind: ValueBool}, "true"},
		{"IPv4", ValueRule{Kind: ValueIPv4}, "0.0.0.0"},
		{"IPv6", ValueRule{Kind: ValueIP}, "::1"},
		{"域名", ValueRule{Kind: ValueDomain}, "example.com"},
		{"十六进制", ValueRule{Kind: ValueHex}, "deadbeef"},
		{"带冒号十六进制", ValueRule{Kind: ValueHex}, "de:ad:be:ef"},
		{"十六进制列表", ValueRule{Kind: ValueHexList}, "aabb,ccdd"},
		{"时长", ValueRule{Kind: ValueDuration}, "30s"},
		{"base64", ValueRule{Kind: ValueBase64}, "aGVsbG8="},
		{"JSON 对象", ValueRule{Kind: ValueJSON}, `{"a":1}`},
		{"枚举", ValueRule{Enum: []string{"tls", "reality"}}, "tls"},
		{"枚举大小写折叠", ValueRule{Enum: []string{"TLS"}, EnumFold: true}, "tls"},
		{"UUID", ValueRule{Pattern: "xray-uuid"}, "27848739-7e62-4138-9fd3-098a63964b6b"},
		{"VLESS decryption none", ValueRule{Pattern: "vless-decryption"}, "none"},
	}
	for _, tc := range cases {
		if err := ValidateValue("field", tc.rule, tc.value); err != nil {
			t.Errorf("%s：%q 应合法，实际 %v", tc.name, tc.value, err)
		}
	}
}

func TestValidateValueRejectsIllegalValues(t *testing.T) {
	cases := []struct {
		name  string
		rule  ValueRule
		value string
	}{
		{"端口含字母", ValueRule{Kind: ValuePort}, "abc"},
		{"端口超界", ValueRule{Kind: ValuePort}, "70000"},
		{"端口列表含字母", ValueRule{Kind: ValuePortList}, "80,abc"},
		{"整数含小数", ValueRule{Kind: ValueInt}, "1.5"},
		{"布尔非法", ValueRule{Kind: ValueBool}, "yes"},
		{"非 IPv4", ValueRule{Kind: ValueIPv4}, "::1"},
		{"非 IPv4 点分十进制", ValueRule{Kind: ValueIPv4}, "256.1.1.1"},
		{"域名含协议", ValueRule{Kind: ValueDomain}, "http://example.com"},
		{"域名含端口", ValueRule{Kind: ValueDomain}, "example.com:443"},
		{"十六进制非法", ValueRule{Kind: ValueHex}, "zz"},
		{"时长缺单位", ValueRule{Kind: ValueDuration}, "30"},
		{"JSON 非法", ValueRule{Kind: ValueJSON}, "{a:1}"},
		{"枚举未登记", ValueRule{Enum: []string{"tls", "reality"}}, "xtls"},
		{"枚举大小写敏感", ValueRule{Enum: []string{"TLS"}}, "tls"},
		{"VLESS decryption 非法", ValueRule{Pattern: "vless-decryption"}, "mlkem768x25519plus.bogus.600s.aaaa"},
		{"UUID 非法长度", ValueRule{Pattern: "xray-uuid"}, "0123456789abcdef0123456789abcde"},
		{"低于下限", ValueRule{Kind: ValueInt, Min: RuleNumber(21)}, "10"},
		{"高于上限", ValueRule{Kind: ValueInt, Max: RuleNumber(1000)}, "5000"},
	}
	for _, tc := range cases {
		err := ValidateValue("field", tc.rule, tc.value)
		if err == nil {
			t.Errorf("%s：%q 应被拒绝", tc.name, tc.value)
			continue
		}
		var valueErr *ValueError
		if !asValueError(err, &valueErr) {
			t.Errorf("%s：错误类型应为 *ValueError，实际 %T", tc.name, err)
			continue
		}
		if valueErr.Reason == "" || valueErr.Next == "" {
			t.Errorf("%s：错误应含原因与下一步，实际 %+v", tc.name, valueErr)
		}
	}
}

// Xray 的 UUID 解析是宽松的：1~30 字符按派生标识接受，只有 31 与 33~35 字符被拒。
func TestValidXrayUUIDLenientRules(t *testing.T) {
	if !ValidXrayUUID("not-a-uuid") {
		t.Error("短标识应按派生 UUID 接受")
	}
	if ValidXrayUUID("0123456789abcdef0123456789abcde") {
		t.Error("31 字符应被拒绝")
	}
}

func TestValidateValueAllowsEmptyForUnset(t *testing.T) {
	if err := ValidateValue("field", ValueRule{Kind: ValuePort, Enum: []string{"443"}}, ""); err != nil {
		t.Fatalf("空值表示未设置，应放行，实际 %v", err)
	}
}

func TestValidateVLESSDecryptionAcceptsGeneratedForm(t *testing.T) {
	// 形态与 xray vlessenc 输出一致：mlkem768x25519plus.native.600s.<32 字节 base64>
	// 密钥取自上游 infra/conf/transport_test.go:518 的样本。
	value := "mlkem768x25519plus.native.600s.UKfUEMDdjlEnycTMBP0a08acky8vRRKSrM1MRnaYk3s"
	if err := ValidateVLESSDecryption(value); err != nil {
		t.Fatalf("vlessenc 形态应合法，实际 %v", err)
	}
}

func TestValidateVLESSEncryptionRequiresRTTSegment(t *testing.T) {
	if err := ValidateVLESSEncryption("mlkem768x25519plus.native.600s.key"); err == nil {
		t.Fatal("出站 encryption 的秒数段应为 1rtt / 0rtt")
	}
	if err := ValidateVLESSEncryption("mlkem768x25519plus.native.1rtt.key"); err == nil {
		t.Fatal("缺少密钥段时应报错")
	}
}

func TestFindFieldExclusiveIsBidirectional(t *testing.T) {
	spec := MustRegister[exclusiveProbe]("ExclusiveProbe", []FieldSpec{
		{Name: "a", GoName: "A", Shape: ShapeScalar, Exclusive: []string{"b"}, Source: "probe.go:1", Verified: true},
		{Name: "b", GoName: "B", Shape: ShapeScalar, Source: "probe.go:2", Verified: true},
	})
	other, ok := FindFieldExclusive(spec, "a", map[string]bool{"b": true})
	if !ok || other != "b" {
		t.Fatalf("a 与 b 互斥应被检出，实际 (%q, %v)", other, ok)
	}
	other, ok = FindFieldExclusive(spec, "b", map[string]bool{"a": true})
	if !ok || other != "a" {
		t.Fatalf("互斥应双向生效，实际 (%q, %v)", other, ok)
	}
	if _, ok := FindFieldExclusive(spec, "a", map[string]bool{"b": false}); ok {
		t.Fatal("对方不存在时不应报冲突")
	}
}

func TestFindRawExclusiveDetectsConflict(t *testing.T) {
	spec := RawObjectSpec{Fields: []RawFieldSpec{
		{Name: "x", Kind: RawFieldText, Exclusive: []string{"y"}},
		{Name: "y", Kind: RawFieldText},
	}}
	other, ok := FindRawExclusive(spec, "x", map[string]bool{"y": true})
	if !ok || other != "y" {
		t.Fatalf("x 与 y 互斥应被检出，实际 (%q, %v)", other, ok)
	}
	other, ok = FindRawExclusive(spec, "y", map[string]bool{"x": true})
	if !ok || other != "x" {
		t.Fatalf("互斥应双向生效，实际 (%q, %v)", other, ok)
	}
}

// asValueError 是 errors.As 的本地包装，避免测试额外导入。
func asValueError(err error, target **ValueError) bool {
	if e, ok := err.(*ValueError); ok {
		*target = e
		return true
	}
	return false
}

// exclusiveProbe 是互斥声明测试用的结构体。
type exclusiveProbe struct {
	Base
	A string
	B string
}
