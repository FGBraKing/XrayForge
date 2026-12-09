package app

import (
	"context"
	"os"
	"strings"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

func newActionSession(t *testing.T, config string) *Session {
	t.Helper()
	session, err := (&ConfigService{}).ParseSession([]byte(config))
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestDuplicateOutboundCopiesAllSectionsAndUniquifiesTag(t *testing.T) {
	s := newActionSession(t, `{"outbounds":[
		{"protocol":"vless","tag":"proxy-a","settings":{"address":"example.com","port":443,"id":"`+testActionUUID+`","encryption":"none","unknownSettings":{"keep":true}},
		 "streamSettings":{"network":"tcp","security":"tls","unknownStream":"kept"},
		 "mux":{"enabled":false},"x-extra":{"keep":"yes"}}
	]}`)
	index, err := s.DuplicateOutbound(0)
	if err != nil || index != 1 {
		t.Fatalf("DuplicateOutbound = %d, %v", index, err)
	}
	if len(s.Working.Outbounds) != 2 {
		t.Fatalf("outbound 数量 = %d", len(s.Working.Outbounds))
	}
	original := s.Working.Outbounds[0]
	clone := s.Working.Outbounds[1]
	if clone == original || clone.Settings == original.Settings {
		t.Fatal("副本未与原条目分离")
	}
	if tag, _ := clone.Tag.Value(); tag != "proxy-a-copy" {
		t.Fatalf("副本 tag = %q", tag)
	}
	cloneJSON := string(mustSessionJSON(t, s))
	for _, want := range []string{`"unknownSettings"`, `"unknownStream"`, `"x-extra"`, `"mux"`, `"example.com"`} {
		if !strings.Contains(cloneJSON, want) {
			t.Errorf("复制后的配置缺少 %s：%s", want, cloneJSON)
		}
	}
	if !s.Dirty {
		t.Fatal("复制后应标记脏")
	}

	second, err := s.DuplicateOutbound(0)
	if err != nil || second != 1 {
		t.Fatalf("第二次复制 = %d, %v", second, err)
	}
	if tag, _ := s.Working.Outbounds[1].Tag.Value(); tag != "proxy-a-copy-2" {
		t.Fatalf("冲突后的 tag = %q，期望 proxy-a-copy-2", tag)
	}
	if s.Working.Outbounds[2] != clone {
		t.Fatal("第二次复制应插入到源条目之后，原副本后移")
	}
}

func TestDuplicateOutboundWithEmptyTagKeepsEmpty(t *testing.T) {
	s := newActionSession(t, `{"outbounds":[{"protocol":"freedom"}]}`)
	if _, err := s.DuplicateOutbound(0); err != nil {
		t.Fatal(err)
	}
	if tag, ok := s.Working.Outbounds[1].Tag.Value(); ok || tag != "" {
		t.Fatalf("空 tag 被改写为 %q, ok=%v", tag, ok)
	}
}

func TestDuplicateOutboundWarnsAboutPrefixBalancerMembership(t *testing.T) {
	s := newActionSession(t, `{"outbounds":[{"protocol":"vless","tag":"proxy-a","settings":{}}],
		"routing":{"balancers":[{"tag":"b1","selector":["proxy-"]},{"tag":"other","selector":["direct"]}]}}`)
	if got := s.PrefixBalancersForTag("proxy-a-copy"); len(got) != 1 || got[0] != "b1" {
		t.Fatalf("PrefixBalancersForTag = %v，期望 [b1]", got)
	}
	if got := s.PrefixBalancersForTag("zzz-copy"); len(got) != 0 {
		t.Fatalf("不应警告不匹配的 balancer: %v", got)
	}
}

func TestReferencesToTagSeparatesDirectionsAndMatcherKinds(t *testing.T) {
	s := newActionSession(t, `{"inbounds":[{"protocol":"socks","tag":"in-a","port":1080}],
		"outbounds":[{"protocol":"vless","tag":"proxy-a","settings":{}},{"protocol":"freedom","tag":"direct"}],
		"routing":{"rules":[
			{"ruleTag":"dns-in","inboundTag":["other","in-a"],"outboundTag":"direct"},
			{"inboundTag":["proxy-a"],"outboundTag":"direct"},
			{"outboundTag":"proxy-a"},
			{"outboundTag":"in-a"}
		],"balancers":[
			{"tag":"prefix-b","selector":["proxy-"]},
			{"tag":"fallback-b","selector":["other-"],"fallbackTag":"proxy-a"},
			{"tag":"unrelated","selector":["direct"],"fallbackTag":"direct"}
		]}}`)

	inboundRefs := s.ReferencesToTag(domain.ProtocolInbound, "in-a")
	if len(inboundRefs.Rules) != 1 || !strings.Contains(inboundRefs.Rules[0], "routing.rules[0]") ||
		!strings.Contains(inboundRefs.Rules[0], "dns-in") {
		t.Fatalf("inbound 引用 = %#v", inboundRefs)
	}
	if len(inboundRefs.Balancers) != 0 {
		t.Fatalf("inbound 不应收集 balancer 引用: %#v", inboundRefs.Balancers)
	}

	outboundRefs := s.ReferencesToTag(domain.ProtocolOutbound, "proxy-a")
	if len(outboundRefs.Rules) != 1 || !strings.Contains(outboundRefs.Rules[0], "routing.rules[2]") {
		t.Fatalf("outbound 规则引用 = %#v", outboundRefs.Rules)
	}
	if len(outboundRefs.Balancers) != 2 ||
		!strings.Contains(outboundRefs.Balancers[0], "prefix-b") ||
		!strings.Contains(outboundRefs.Balancers[1], "fallback-b") {
		t.Fatalf("outbound balancer 引用 = %#v", outboundRefs.Balancers)
	}
}

func TestVLESSClientsOverrideHintDistinguishesNullMissingAndEmpty(t *testing.T) {
	cases := []struct {
		name         string
		clients      string
		withUsers    bool
		wantState    VLESSClientsState
		wantOverride bool
	}{
		{"缺失", "", true, VLESSClientsMissing, false},
		{"null", `"clients":null,`, true, VLESSClientsNull, false},
		{"空数组", `"clients":[],`, true, VLESSClientsEmpty, true},
		{"非空数组", `"clients":[{"id":"` + testActionUUID + `"}],`, true, VLESSClientsNonEmpty, true},
		{"空数组但无 users", `"clients":[],`, false, VLESSClientsEmpty, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			users := ""
			if tc.withUsers {
				users = `"users":[{"id":"` + testActionUUID + `"}],`
			}
			cfg := `{"inbounds":[{"protocol":"vless","tag":"in","settings":{` + tc.clients + users + `"decryption":"none"}}]}`
			s := newActionSession(t, cfg)
			if got := s.VLESSClientsState(0); got != tc.wantState {
				t.Fatalf("state = %v，期望 %v", got, tc.wantState)
			}
			if got := s.VLESSClientsOverrideActive(0); got != tc.wantOverride {
				t.Fatalf("override = %v，期望 %v", got, tc.wantOverride)
			}
		})
	}
}

const testActionUUID = "aaaaaaaabbbbccccddddeeeeffff0000"

func TestDNSFlowConfigPassesNativeValidation(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	s := newActionSession(t, `{"dns":{"servers":[
		{"tag":"dns-a","address":"1.1.1.1","domains":["example.com"]}
	]},"outbounds":[
		{"protocol":"vless","tag":"proxy-a","settings":{"address":"10.0.0.1","port":443,"id":"`+testActionUUID+`","encryption":"none"}},
		{"protocol":"vless","tag":"proxy-b","settings":{"address":"10.0.0.2","port":443,"id":"`+testActionUUID+`","encryption":"none"}}
	],"routing":{
		"rules":[{"ruleTag":"dns-balanced","inboundTag":["dns-a"],"balancerTag":"pool"}],
		"balancers":[{"tag":"pool","selector":["proxy-"],"strategy":{"type":"roundRobin"}}]
	}}`)
	runner := xray.NewRunner(bin)
	s.SetNativeChecker(NewNativeAdapter(runner), validation.AlignedVersion)
	issues, err := s.ValidateAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range issues {
		if issue.Severity == validation.SeverityError {
			t.Fatalf("真实 Xray 校验出现 error: %#v", issue)
		}
	}
}

func mustSessionJSON(t *testing.T, s *Session) []byte {
	t.Helper()
	data, err := s.JSON()
	if err != nil {
		t.Fatal(err)
	}
	return data
}
