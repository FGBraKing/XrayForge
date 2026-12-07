package app

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/storage"
	"XrayForge/internal/xray"
)

const richSample = `{
  "log": {"logLevel": "warning"},
  "inbounds": [
    {"protocol":"socks","port":1080,"tag":"socks-in","sniffing":{"enabled":true,"destOverride":["http","tls"]},
     "streamSettings":{"network":"ws","tlsSettings":{"serverName":"example.com"}}}
  ],
  "outbounds": [
    {"protocol":"freedom","tag":"direct"},
    {"protocol":"vless","tag":"proxy","settings":{"address":"example.com","port":443,"id":"abc","encryption":"none"}}
  ],
  "routing": {
    "domainStrategy":"AsIs",
    "rules":[
      {"domain":["example.com"],"outboundTag":"direct"},
      {"ip":["1.2.3.4"],"balancerTag":"lb"}
    ],
    "balancers":[{"tag":"lb","selector":["proxy"],"strategy":{"type":"roundRobin"},"fallbackTag":"direct"}]
  },
  "dns": {"servers":["1.1.1.1",{"address":"8.8.8.8","tag":"dns-out","clientIp":"1.1.1.1"}]},
  "policy": {"levels":{"0":{"handshake":4,"connIdle":300},"1":{"handshake":5}}},
  "stats": {},
  "reverse": null,
  "transport": {},
  "metrics": {}
}`

func newRichSession(t *testing.T) *Session {
	t.Helper()
	svc := &ConfigService{}
	s, err := svc.ParseSession([]byte(richSample))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSessionSummaryViews(t *testing.T) {
	s := newRichSession(t)
	sum := s.ImportSummary()
	if sum.Inbounds != 1 || sum.Outbounds != 2 || sum.Rules != 2 || sum.Comments != 0 {
		t.Errorf("ImportSummary = %+v", sum)
	}
	if tags := s.OutboundTags(); !reflect.DeepEqual(tags, []string{"direct", "proxy"}) {
		t.Errorf("OutboundTags = %v", tags)
	}
	if got := s.RoutingBalancerCount(); got != 1 {
		t.Errorf("RoutingBalancerCount = %d", got)
	}
	if got := s.DNSserverCount(); got != 2 {
		t.Errorf("DNSserverCount = %d", got)
	}
	if got := s.SniffingSummary(); !strings.Contains(got, "1 个入站已配置") || !strings.Contains(got, "1 启用") {
		t.Errorf("SniffingSummary = %q", got)
	}
	if got := s.StatsState(); got != "已配置（空对象）" {
		t.Errorf("StatsState = %q", got)
	}
	segments := s.ExtraSegments()
	states := map[string]string{}
	for _, seg := range segments {
		states[seg.Key] = seg.State
	}
	if states["reverse"] != "empty" || states["transport"] != "empty" || states["metrics"] != "raw" {
		t.Errorf("ExtraSegments = %+v", states)
	}
}

func TestRoutingRuleViewsAndMutations(t *testing.T) {
	s := newRichSession(t)
	rules := s.RoutingRules()
	if len(rules) != 2 || rules[0].Target != "direct" || rules[1].Target != "lb" {
		t.Fatalf("RoutingRules = %+v", rules)
	}
	if json := s.RoutingRuleJSON(0); !strings.Contains(json, "example.com") {
		t.Errorf("RoutingRuleJSON = %q", json)
	}
	if json := s.RoutingRuleJSON(99); json != "" {
		t.Errorf("越界应返回空串，got %q", json)
	}
	values := s.RoutingRuleValues(0, []string{"domain", "ip"})
	if values["domain"] != "example.com" {
		t.Errorf("RoutingRuleValues = %+v", values)
	}
	if err := s.UpdateRoutingRuleValues(0, map[string]string{"domain": "new.example.com"}); err != nil {
		t.Fatal(err)
	}
	if !s.Dirty {
		t.Error("修改后应 Dirty")
	}
	if values := s.RoutingRuleValues(0, []string{"domain"}); values["domain"] != "new.example.com" {
		t.Errorf("写回后 = %+v", values)
	}
	if err := s.UpdateRoutingTarget(0, "balancer", "lb2"); err != nil {
		t.Fatal(err)
	}
	if target := s.RoutingRules()[0].Target; target != "lb2" {
		t.Errorf("UpdateRoutingTarget = %q", target)
	}
	if err := s.UpdateRoutingRule(1, `{"ip":["5.6.7.8"]}`); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateRoutingRule(1, `[]`); err == nil {
		t.Error("非对象应被拒绝")
	}
	if err := s.UpdateRoutingRule(1, `{`); err == nil {
		t.Error("语法错误应被拒绝")
	}
	if err := s.UpdateRoutingRule(99, `{}`); err == nil {
		t.Error("越界应被拒绝")
	}
	if err := s.AddRoutingRule(`{"outboundTag":"direct"}`); err != nil {
		t.Fatal(err)
	}
	if err := s.AddRoutingRule(`[]`); err == nil {
		t.Error("非对象应被拒绝")
	}
	if err := s.AddRoutingRule(`{`); err == nil {
		t.Error("语法错误应被拒绝")
	}
	if len(s.RoutingRules()) != 3 {
		t.Fatalf("AddRoutingRule 后规则数 = %d", len(s.RoutingRules()))
	}
	if !s.MoveRoutingRule(2, -1) {
		t.Error("移动应成功")
	}
	if s.MoveRoutingRule(0, -1) || s.MoveRoutingRule(0, 99) {
		t.Error("越界移动应失败")
	}
	s.DeleteRoutingRule(0)
	if len(s.RoutingRules()) != 2 {
		t.Fatalf("DeleteRoutingRule 后规则数 = %d", len(s.RoutingRules()))
	}
}

func TestDNSServerViewsAndMutations(t *testing.T) {
	s := newRichSession(t)
	if json := s.DNSJSON(); !strings.Contains(json, "1.1.1.1") {
		t.Errorf("DNSJSON = %q", json)
	}
	servers := s.DNSServers()
	if len(servers) != 2 || servers[0].Address != "1.1.1.1" || servers[1].Address != "8.8.8.8" || servers[1].Tag != "dns-out" {
		t.Fatalf("DNSServers = %+v", servers)
	}
	if values := s.DNSServerValues(1, []string{"address", "tag", "clientIp"}); values["tag"] != "dns-out" || values["clientIp"] != "1.1.1.1" {
		t.Errorf("DNSServerValues = %+v", values)
	}
	if json := strings.TrimSpace(s.DNSServerJSON(0)); json != `"1.1.1.1"` {
		t.Errorf("DNSServerJSON = %q", json)
	}
	if json := s.DNSServerJSON(99); json != "" {
		t.Errorf("越界 = %q", json)
	}
	// 简单字符串 server 不接受空地址（空地址在对象分支是删除键）。
	if err := s.UpdateDNSServerValues(0, map[string]string{"address": ""}); err == nil {
		t.Error("简单字符串 server 空地址应被拒绝")
	}
	if err := s.UpdateDNSServerValues(1, map[string]string{"address": "9.9.9.9", "tag": "renamed"}); err != nil {
		t.Fatal(err)
	}
	if got := s.DNSServers()[1]; got.Address != "9.9.9.9" || got.Tag != "renamed" {
		t.Errorf("UpdateDNSServerValues = %+v", got)
	}
	// 简单字符串 server 改为对象时，地址与附加字段一并迁移。
	if err := s.UpdateDNSServerValues(0, map[string]string{"address": "4.4.4.4", "port": "53"}); err != nil {
		t.Fatal(err)
	}
	if got := s.DNSServerJSON(0); !strings.Contains(got, "4.4.4.4") || !strings.Contains(got, "53") {
		t.Errorf("字符串升级为对象失败: %s", got)
	}
	if err := s.UpdateDNSServerValues(99, map[string]string{}); err == nil {
		t.Error("越界应被拒绝")
	}
	if err := s.UpdateDNSServer(0, `{"address":"1.0.0.1"}`); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateDNSServer(99, `{}`); err == nil || err.Error() != "DNS server 不存在" {
		t.Errorf("越界应拒绝: %v", err)
	}
	if err := s.AddDNSServer(`{"address":"8.8.4.4"}`); err != nil {
		t.Fatal(err)
	}
	if err := s.AddDNSServer(`{`); err == nil {
		t.Error("语法错误应拒绝")
	}
	s.DeleteDNSServer(0)
	if s.DNSserverCount() != 2 {
		t.Errorf("删除后 count = %d", s.DNSserverCount())
	}
}

func TestDNSServerWithoutSegment(t *testing.T) {
	s := newTestSession(t)
	if s.DNSJSON() != "" || s.DNSServers() != nil || s.DNSServerJSON(0) != "" || s.DNSserverCount() != 0 {
		t.Error("未配置 DNS 时应返回空值")
	}
	if err := s.UpdateDNSServer(0, `{}`); err == nil {
		t.Error("未配置 DNS 时更新应失败")
	}
	s.DeleteDNSServer(0)
	if err := s.AddDNSServer(`{"address":"1.1.1.1"}`); err != nil {
		t.Fatal(err)
	}
	if s.DNSserverCount() != 1 {
		t.Errorf("AddDNSServer 应创建 dns 段，count = %d", s.DNSserverCount())
	}
}

func TestBalancerViewsAndMutations(t *testing.T) {
	s := newRichSession(t)
	balancers := s.Balancers()
	if len(balancers) != 1 || balancers[0].Tag != "lb" {
		t.Fatalf("Balancers = %+v", balancers)
	}
	if json := s.BalancerJSON(0); !strings.Contains(json, "roundRobin") {
		t.Errorf("BalancerJSON = %q", json)
	}
	if json := s.BalancerJSON(99); json != "" {
		t.Errorf("越界 = %q", json)
	}
	values := s.BalancerFormValues(0)
	if values["tag"] != "lb" || values["selector"] != "proxy" || values["strategy.type"] != "roundRobin" {
		t.Fatalf("BalancerFormValues = %+v", values)
	}
	if err := s.UpdateBalancerValues(0, map[string]string{
		"tag": "lb-new", "strategy.type": "leastPing", "strategy.settings": `{"probeInterval":"1s"}`,
	}); err != nil {
		t.Fatal(err)
	}
	updated := s.BalancerFormValues(0)
	if updated["tag"] != "lb-new" || updated["strategy.type"] != "leastPing" || !strings.Contains(updated["strategy.settings"], "probeInterval") {
		t.Errorf("UpdateBalancerValues = %+v", updated)
	}
	if err := s.UpdateBalancerValues(0, map[string]string{"strategy.type": "roundRobin", "strategy.settings": ""}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s.BalancerJSON(0), "probeInterval") {
		t.Error("空 settings 应移除原值")
	}
	if err := s.UpdateBalancerJSON(0, `{"tag":"lb2"}`); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateBalancerJSON(0, `[]`); err == nil {
		t.Error("非对象应拒绝")
	}
	if err := s.UpdateBalancerJSON(99, `{}`); err == nil {
		t.Error("越界应拒绝")
	}
	if err := s.AddBalancer(`{"tag":"lb3"}`); err != nil {
		t.Fatal(err)
	}
	if err := s.AddBalancer(`[]`); err == nil {
		t.Error("非对象应拒绝")
	}
	if err := s.AddBalancer(`{`); err == nil {
		t.Error("语法错误应拒绝")
	}
	if len(s.Balancers()) != 2 {
		t.Fatalf("AddBalancer 后 = %d", len(s.Balancers()))
	}
	s.DeleteBalancer(0)
	if len(s.Balancers()) != 1 {
		t.Errorf("DeleteBalancer 后 = %d", len(s.Balancers()))
	}
}

func TestBalancerWithoutSegment(t *testing.T) {
	s := newTestSession(t)
	if s.Balancers() != nil || s.BalancerJSON(0) != "" || s.BalancerValues(0, nil) != nil || s.BalancerFormValues(0) != nil {
		t.Error("未配置 balancer 时应返回空值")
	}
	if err := s.UpdateBalancerJSON(0, `{}`); err == nil {
		t.Error("未配置 balancer 时更新应失败")
	}
	if err := s.UpdateBalancerValues(0, map[string]string{"tag": "x"}); err == nil {
		t.Error("未配置 balancer 时更新应失败")
	}
	s.DeleteBalancer(0)
	if err := s.AddBalancer(`{"tag":"lb"}`); err != nil {
		t.Fatal(err)
	}
	if len(s.Balancers()) != 1 {
		t.Error("AddBalancer 应创建段")
	}
}

func TestPolicyLevelViewsAndMutations(t *testing.T) {
	s := newRichSession(t)
	levels := s.PolicyLevels()
	if len(levels) != 2 || levels[0].Key != "0" || levels[1].Key != "1" {
		t.Fatalf("PolicyLevels = %+v", levels)
	}
	values := s.PolicyLevelValues("0", []string{"handshake", "connIdle"})
	if values["handshake"] != "4" || values["connIdle"] != "300" {
		t.Errorf("PolicyLevelValues = %+v", values)
	}
	if err := s.UpdatePolicyLevel("0", map[string]string{"handshake": "8"}); err != nil {
		t.Fatal(err)
	}
	if got := s.PolicyLevelValues("0", []string{"handshake"}); got["handshake"] != "8" {
		t.Errorf("UpdatePolicyLevel = %+v", got)
	}
	if err := s.UpdatePolicyLevel("2", map[string]string{"handshake": "6"}); err != nil {
		t.Fatal(err)
	}
	if len(s.PolicyLevels()) != 3 {
		t.Errorf("新增 level 后 = %d", len(s.PolicyLevels()))
	}
	if err := s.UpdatePolicyLevel("x", map[string]string{"handshake": "bad"}); err == nil {
		t.Error("非法整数应拒绝")
	}
	s.DeletePolicyLevel("2")
	if len(s.PolicyLevels()) != 2 {
		t.Errorf("DeletePolicyLevel 后 = %d", len(s.PolicyLevels()))
	}
}

func TestPolicyLevelWithoutSegment(t *testing.T) {
	s := newTestSession(t)
	if s.PolicyLevels() != nil || s.PolicyLevelValues("0", nil) != nil {
		t.Error("未配置 policy 时应返回空值")
	}
	s.DeletePolicyLevel("0")
	if err := s.UpdatePolicyLevel("0", map[string]string{"handshake": "4"}); err != nil {
		t.Fatal(err)
	}
	if len(s.PolicyLevels()) != 1 {
		t.Error("UpdatePolicyLevel 应创建 levels")
	}
}

func TestStatsToggle(t *testing.T) {
	s := newRichSession(t)
	s.SetStatsEnabled(false)
	if s.StatsState() != "—" {
		t.Errorf("停用后 = %q", s.StatsState())
	}
	s.SetStatsEnabled(true)
	if s.StatsState() != "已配置（空对象）" {
		t.Errorf("启用后 = %q", s.StatsState())
	}
	s.SetStatsEnabled(true) // 重复启用不应重复设置脏标记
	s.SetStatsEnabled(false)
	if s.StatsState() != "—" {
		t.Errorf("再停用后 = %q", s.StatsState())
	}
}

func TestStreamAccess(t *testing.T) {
	s := newRichSession(t)
	stream := s.ExistingStreamSettings(domain.ProtocolInbound, 0)
	if stream == nil {
		t.Fatal("应读到已有 streamSettings")
	}
	if got := s.StreamRaw(domain.ProtocolInbound, 0, "tlsSettings"); !strings.Contains(got, "example.com") {
		t.Errorf("StreamRaw = %q", got)
	}
	if got := s.StreamRaw(domain.ProtocolInbound, 0, "network"); got != "" {
		t.Errorf("非 Raw 字段应返回空: %q", got)
	}
	if got := s.StreamRaw(domain.ProtocolInbound, 99, "tlsSettings"); got != "" {
		t.Errorf("越界应返回空: %q", got)
	}
	if err := s.SetStreamRaw(domain.ProtocolInbound, 0, "tlsSettings", `{"serverName":"new.example.com"}`); err != nil {
		t.Fatal(err)
	}
	if got := s.StreamRaw(domain.ProtocolInbound, 0, "tlsSettings"); !strings.Contains(got, "new.example.com") {
		t.Errorf("SetStreamRaw 后 = %q", got)
	}
	if err := s.SetStreamRaw(domain.ProtocolInbound, 0, "tlsSettings", ""); err != nil {
		t.Fatal(err)
	}
	if got := s.StreamRaw(domain.ProtocolInbound, 0, "tlsSettings"); got != "" {
		t.Errorf("清空后应为空: %q", got)
	}
	if err := s.SetStreamRaw(domain.ProtocolInbound, 0, "network", `"ws"`); err == nil {
		t.Error("非 Raw 字段应拒绝")
	}
	if err := s.SetStreamRaw(domain.ProtocolInbound, 0, "tlsSettings", `{`); err == nil {
		t.Error("语法错误应拒绝")
	}
	if err := s.SetStreamRaw(domain.ProtocolInbound, 99, "tlsSettings", `{}`); err == nil {
		t.Error("越界应拒绝")
	}
	if s.ExistingStreamSettings(domain.ProtocolInbound, 99) != nil || s.ExistingStreamSettings(domain.ProtocolOutbound, 99) != nil {
		t.Error("越界只读应返回 nil")
	}
	if s.StreamSettings(domain.ProtocolInbound, 99) != nil {
		t.Error("越界创建应返回 nil")
	}
}

func TestStreamSettingsCreatesOnDemand(t *testing.T) {
	s := newTestSession(t)
	if s.ExistingStreamSettings(domain.ProtocolInbound, 0) != nil {
		t.Error("未配置时只读应返回 nil")
	}
	created := s.StreamSettings(domain.ProtocolInbound, 0)
	if created == nil || s.ExistingStreamSettings(domain.ProtocolInbound, 0) == nil {
		t.Fatal("StreamSettings 应创建并写回")
	}
	if !s.Dirty {
		t.Error("创建应标记 Dirty")
	}
	if err := s.SetStreamRaw(domain.ProtocolOutbound, 0, "wsSettings", `{}`); err != nil {
		t.Fatal(err)
	}
	if s.ExistingStreamSettings(domain.ProtocolOutbound, 0) == nil {
		t.Error("出站 streamSettings 应被创建")
	}
}

func TestProtocolSettingsAndRawFieldHelpers(t *testing.T) {
	s := newRichSession(t)
	if json := s.ProtocolSettingsJSON(domain.ProtocolOutbound, 1); !strings.Contains(json, "example.com") {
		t.Errorf("ProtocolSettingsJSON = %q", json)
	}
	if json := s.ProtocolSettingsJSON(domain.ProtocolInbound, 99); json != "{}" {
		t.Errorf("越界应返回 {}，got %q", json)
	}
	if err := s.SetProtocolSettingsJSON(domain.ProtocolOutbound, 0, `{"address":"x"}`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetProtocolSettingsJSON(domain.ProtocolOutbound, 0, `[]`); err == nil {
		t.Error("非对象应拒绝")
	}
	if err := s.SetProtocolSettingsJSON(domain.ProtocolInbound, 99, `{}`); err == nil {
		t.Error("越界应拒绝")
	}
	if err := s.SetProtocolSettingsJSON(domain.ProtocolOutbound, 99, `{}`); err == nil {
		t.Error("越界应拒绝")
	}
	if err := s.SetProtocolSettingsJSON(domain.ProtocolOutbound, 0, `{`); err == nil {
		t.Error("语法错误应拒绝")
	}
}

func TestRawFieldReflection(t *testing.T) {
	cfg := &domain.DNSConfig{}
	s := NewSession("id", &domain.Config{}, nil)
	if s.RawFieldJSON(nil, "Hosts") != "" {
		t.Error("nil target 应返回空")
	}
	if s.RawFieldJSON(cfg, "NoSuchField") != "" {
		t.Error("未知字段应返回空")
	}
	if s.RawFieldJSON(cfg, "Tag") != "" {
		t.Error("非 Raw 字段应返回空")
	}
	if err := s.SetStringField(cfg, "Script", "x.lua"); err != nil {
		t.Fatal(err)
	}
	if cfg.Script != "x.lua" || !s.Dirty {
		t.Errorf("SetStringField = %q, dirty=%v", cfg.Script, s.Dirty)
	}
	if err := s.SetStringField(cfg, "Script", "x.lua"); err != nil {
		t.Fatal("同值应幂等")
	}
	if err := s.SetStringField(cfg, "DisableCache", "x"); err == nil {
		t.Error("非 string 字段应拒绝")
	}
	if err := s.SetRawField(nil, "Hosts", `{}`); err == nil {
		t.Error("nil target 应拒绝")
	}
	if err := s.SetRawField(cfg, "Hosts", `{"a":"b"}`); err != nil {
		t.Fatal(err)
	}
	if got := s.RawFieldJSON(cfg, "Hosts"); !strings.Contains(got, "b") {
		t.Errorf("RawFieldJSON = %q", got)
	}
	if err := s.SetRawField(cfg, "Hosts", ""); err != nil || cfg.Hosts != nil {
		t.Errorf("清空 Raw 失败: err=%v hosts=%v", err, cfg.Hosts)
	}
	if err := s.SetRawField(cfg, "Hosts", `{`); err == nil {
		t.Error("语法错误应拒绝")
	}
	if err := s.SetRawField(cfg, "Script", `"x"`); err == nil {
		t.Error("形状不符应拒绝")
	}
}

func TestRawObjectHelpers(t *testing.T) {
	obj, err := jsonx.Parse([]byte(`{"a":"x","b":42,"c":true,"d":["p","q"],"e":{"k":"v"},"f":null}`))
	if err != nil {
		t.Fatal(err)
	}
	o := obj.(*jsonx.Object)
	values := rawObjectValues(o, []string{"a", "b", "c", "d", "e", "f", "missing"})
	if values["a"] != "x" || values["b"] != "42" || values["c"] != "true" || values["d"] != "p\nq" ||
		!strings.Contains(values["e"], "k") || values["f"] != "" || values["missing"] != "" {
		t.Fatalf("rawObjectValues = %+v", values)
	}
	if rawObjectValues(obj, []string{"a"}) == nil {
		t.Error("非对象应返回 nil（已断言上方为对象）")
	}
	if err := updateRawObject(&jsonx.String{Decoded: "x", Raw: `"x"`}, nil, nil); err == nil {
		t.Error("非对象应拒绝")
	}
	kinds := map[string]rawFieldKind{
		"a": rawString, "b": rawInteger, "c": rawBool, "d": rawStringList,
		"e": rawJSONObject, "f": rawString,
	}
	if err := updateRawObject(o, map[string]string{"a": "y", "b": "bad", "d": "r,s"}, kinds); err == nil {
		t.Error("非法整数应拒绝整批写入")
	}
	if got := rawFieldText(o, "a"); got != "x" {
		t.Errorf("失败时不应半更新: a=%q", got)
	}
	if err := updateRawObject(o, map[string]string{"a": "y", "b": "43", "f": ""}, kinds); err != nil {
		t.Fatal(err)
	}
	if rawFieldText(o, "a") != "y" || rawFieldText(o, "b") != "43" || rawFieldText(o, "f") != "" {
		t.Errorf("updateRawObject 结果: a=%q b=%q f=%q", rawFieldText(o, "a"), rawFieldText(o, "b"), rawFieldText(o, "f"))
	}
	if err := setRawField(o, "g", "", rawString); err != nil {
		t.Fatal(err)
	}
	if err := setRawField(o, "b", "bad", rawInteger); err == nil {
		t.Error("非法整数应拒绝")
	}
}

func TestParseRawFieldKinds(t *testing.T) {
	for _, tc := range []struct {
		kind rawFieldKind
		text string
		want string
	}{
		{rawString, "hello", `"hello"`},
		{rawStringList, "a,b\nc", `["a","b","c"]`},
		{rawPortList, "80", `80`},
		{rawPortList, "80-90", `"80-90"`},
		{rawAddress, "example.com", `"example.com"`},
		{rawAddress, `{"address":"x"}`, `{"address":"x"}`},
		{rawInteger, "5", `5`},
		{rawSignedInteger, "-5", `-5`},
		{rawBool, "true", `true`},
		{rawJSONObject, `{"k":1}`, `{"k":1}`},
	} {
		v, err := parseRawField(tc.text, tc.kind)
		if err != nil {
			t.Errorf("%v(%q): %v", tc.kind, tc.text, err)
			continue
		}
		want, err := jsonx.Parse([]byte(tc.want))
		if err != nil {
			t.Fatal(err)
		}
		if !jsonx.Equal(v, want) {
			t.Errorf("%v(%q) = %s, want %s", tc.kind, tc.text, jsonx.Stringify(v), tc.want)
		}
	}
	for _, tc := range []struct {
		kind rawFieldKind
		text string
	}{
		{rawAddress, `{`},
		{rawInteger, "-1"},
		{rawInteger, "x"},
		{rawSignedInteger, "-x"},
		{rawBool, "maybe"},
		{rawJSONObject, `[]`},
		{rawJSONObject, `{`},
		{rawFieldKind(99), "x"},
	} {
		if _, err := parseRawField(tc.text, tc.kind); err == nil {
			t.Errorf("%v(%q) 应失败", tc.kind, tc.text)
		}
	}
	if isDecimal("") || isDecimal("12a") || !isDecimal("123") {
		t.Error("isDecimal 判断错误")
	}
	if got := splitLinesOrComma(" a, b\nc "); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("splitLinesOrComma = %v", got)
	}
}

func TestChangeProtocolPreservesRaw(t *testing.T) {
	s := newRichSession(t)
	before := s.ProtocolSettingsJSON(domain.ProtocolOutbound, 1)
	s.ChangeOutboundProtocol(1, "trojan")
	if after := s.ProtocolSettingsJSON(domain.ProtocolOutbound, 1); after != before {
		t.Errorf("切换协议丢失 Raw: before=%s after=%s", before, after)
	}
	if s.Working.Outbounds[1].Protocol != "trojan" {
		t.Error("协议未更新")
	}
	s.ChangeInboundProtocol(0, "vless")
	if s.Working.Inbounds[0].Protocol != "vless" {
		t.Error("入站协议未更新")
	}
	s.ChangeOutboundProtocol(99, "freedom")
	s.ChangeInboundProtocol(-1, "freedom")
}

func TestUserErrorAndAdapters(t *testing.T) {
	cause := errors.New("bad")
	err := &UserError{Path: "$.inbounds[0]", Cause: cause, Hint: "检查字段"}
	if !strings.Contains(err.Error(), "$.inbounds[0]") || !strings.Contains(err.Error(), "检查字段") || !errors.Is(err, cause) {
		t.Errorf("UserError = %q", err.Error())
	}
	if msg := (&UserError{Cause: cause}).Error(); !strings.HasPrefix(msg, "$：") {
		t.Errorf("默认路径 = %q", msg)
	}
	svc := NewConfigService(storage.NewConfigStore(storage.NewLayout(t.TempDir())))
	if NewConfigServiceAdapter(svc) == nil {
		t.Error("ConfigServiceAdapter 为 nil")
	}
	settings := NewSettingsService(storage.NewSettingsStore(storage.NewLayout(t.TempDir())), xray.NewRunner(""))
	if NewSettingsServiceAdapter(settings) == nil {
		t.Error("SettingsServiceAdapter 为 nil")
	}
	native := NewNativeAdapter(xray.NewRunner(""))
	if native == nil {
		t.Error("NativeAdapter 为 nil")
	}
}
