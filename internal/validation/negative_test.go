package validation

import "testing"

// TestErrorCodesHaveNegativeExamples 用对照式写法：同一错误码先跑会触发的配置，
// 再跑只去掉该问题的最小改动配置，断言后者不再产生该码。
func TestErrorCodesHaveNegativeExamples(t *testing.T) {
	cases := []struct {
		name  string
		codes []string
		bad   string
		good  string
	}{
		{
			name:  "field.required",
			codes: []string{"field.required"},
			bad:   `{"inbounds":[{"protocol":"vless","settings":{}}]}`,
			good:  `{"inbounds":[{"protocol":"vless","settings":{"decryption":"none"}}]}`,
		},
		{
			name:  "field.enum",
			codes: []string{"field.enum"},
			bad:   `{"outbounds":[{"protocol":"vless","settings":{"address":"a","port":443,"id":"abc","encryption":"none","flow":"bad"}}]}`,
			good:  `{"outbounds":[{"protocol":"vless","settings":{"address":"a","port":443,"id":"abc","encryption":"none","flow":""}}]}`,
		},
		{
			name:  "field.range",
			codes: []string{"field.range"},
			bad:   `{"outbounds":[{"protocol":"trojan","settings":{"address":"a","port":70000,"password":"p"}}]}`,
			good:  `{"outbounds":[{"protocol":"trojan","settings":{"address":"a","port":443,"password":"p"}}]}`,
		},
		{
			name:  "field.enum_fallback",
			codes: []string{"field.enum_fallback"},
			bad:   `{"log":{"logLevel":"verbose"}}`,
			good:  `{"log":{"logLevel":"warning"}}`,
		},
		{
			name:  "semantic.duplicate_tag",
			codes: []string{"semantic.duplicate_tag"},
			bad:   `{"inbounds":[{"protocol":"socks","tag":"same","port":80},{"protocol":"http","tag":"same","port":81}],"outbounds":[]}`,
			good:  `{"inbounds":[{"protocol":"socks","tag":"a","port":80},{"protocol":"http","tag":"b","port":81}],"outbounds":[]}`,
		},
		{
			name:  "semantic.target_conflict",
			codes: []string{"semantic.target_conflict"},
			bad:   `{"outbounds":[{"protocol":"freedom","tag":"direct"}],"routing":{"rules":[{"outboundTag":"direct","balancerTag":"b"}],"balancers":[{"tag":"b","selector":["direct"]}]}}`,
			good:  `{"outbounds":[{"protocol":"freedom","tag":"direct"}],"routing":{"rules":[{"outboundTag":"direct"}],"balancers":[{"tag":"b","selector":["direct"]}]}}`,
		},
		{
			name:  "reference.unknown_inbound_tag",
			codes: []string{"reference.unknown_inbound_tag"},
			bad:   `{"inbounds":[{"protocol":"socks","tag":"in","port":1080}],"outbounds":[],"routing":{"rules":[{"inboundTag":["missing"]}]}}`,
			good:  `{"inbounds":[{"protocol":"socks","tag":"in","port":1080}],"outbounds":[],"routing":{"rules":[{"inboundTag":["in"]}]}}`,
		},
		{
			name:  "reference.unknown_outbound_tag",
			codes: []string{"reference.unknown_outbound_tag"},
			bad:   `{"outbounds":[{"protocol":"freedom","tag":"direct"}],"routing":{"rules":[{"outboundTag":"ghost"}]}}`,
			good:  `{"outbounds":[{"protocol":"freedom","tag":"direct"}],"routing":{"rules":[{"outboundTag":"direct"}]}}`,
		},
		{
			name:  "reference.unknown_balancer_tag",
			codes: []string{"reference.unknown_balancer_tag"},
			bad:   `{"outbounds":[{"protocol":"freedom","tag":"proxy-a"}],"routing":{"rules":[{"balancerTag":"missing"}],"balancers":[{"tag":"b","selector":["proxy-"]}]}}`,
			good:  `{"outbounds":[{"protocol":"freedom","tag":"proxy-a"}],"routing":{"rules":[{"balancerTag":"b"}],"balancers":[{"tag":"b","selector":["proxy-"]}]}}`,
		},
		{
			name:  "reference.empty_selector",
			codes: []string{"reference.empty_selector"},
			bad:   `{"outbounds":[{"protocol":"freedom","tag":"proxy-a"}],"routing":{"rules":[{"balancerTag":"b"}],"balancers":[{"tag":"b","selector":["no-match"]}]}}`,
			good:  `{"outbounds":[{"protocol":"freedom","tag":"proxy-a"}],"routing":{"rules":[{"balancerTag":"b"}],"balancers":[{"tag":"b","selector":["proxy-"]}]}}`,
		},
		{
			name:  "structure.duplicate_key",
			codes: []string{"structure.duplicate_key", "structure.duplicate_key_ci"},
			bad:   `{"inbounds":[{"protocol":"socks","tag":"a","tag":"b","TAG":"c","port":1080}]}`,
			good:  `{"inbounds":[{"protocol":"socks","tag":"a","port":1080}]}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			badIssues := NewEngine().ValidateLocal(decodeCfg(t, tc.bad))
			for _, code := range tc.codes {
				if !hasCode(badIssues, code) {
					t.Errorf("触发侧缺少 %s: %#v", code, badIssues)
				}
			}
			goodIssues := NewEngine().ValidateLocal(decodeCfg(t, tc.good))
			for _, code := range tc.codes {
				if hasCode(goodIssues, code) {
					t.Errorf("去掉问题后仍触发 %s: %#v", code, goodIssues)
				}
			}
		})
	}
}

func TestBinaryMismatchHasBothExamples(t *testing.T) {
	cfg := decodeCfg(t, `{"inbounds":[],"outbounds":[]}`)
	bad := NewEngine().Validate(t.Context(), cfg, Options{DetectedVersion: "25.1.1"})
	if !hasCode(bad, "version.binary_mismatch") {
		t.Fatalf("版本不一致应报 binary_mismatch: %#v", bad)
	}
	good := NewEngine().Validate(t.Context(), cfg, Options{DetectedVersion: AlignedVersion})
	if hasCode(good, "version.binary_mismatch") {
		t.Fatalf("对齐版本不应报 binary_mismatch: %#v", good)
	}
}
