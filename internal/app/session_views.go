package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

// ImportSummary 是导入确认页的摘要数据。
type ImportSummary struct {
	Inbounds  int
	Outbounds int
	Rules     int
	Comments  int
	Unknown   int
}

func (s *Session) ImportSummary() ImportSummary {
	summary := ImportSummary{
		Inbounds: len(s.Working.Inbounds), Outbounds: len(s.Working.Outbounds),
		Comments: jsonx.CountComments(s.source), Unknown: len(s.Working.Extra),
	}
	if s.Working.Routing != nil {
		if arr, ok := s.Working.Routing.Rules.(*jsonx.Array); ok {
			summary.Rules = len(arr.Items)
		}
	}
	return summary
}

// RoutingRuleView 是路由列表所需的只读摘要。
type RoutingRuleView struct {
	Index  int
	Target string
	JSON   string
}

func (s *Session) RoutingRules() []RoutingRuleView {
	if s.Working.Routing == nil {
		return nil
	}
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok {
		return nil
	}
	out := make([]RoutingRuleView, 0, len(arr.Items))
	for i, item := range arr.Items {
		view := RoutingRuleView{Index: i, JSON: string(jsonx.Stringify(item))}
		if obj, ok := item.(*jsonx.Object); ok {
			view.Target = rawJSONStringField(obj, "outboundTag")
			if view.Target == "" {
				view.Target = rawJSONStringField(obj, "balancerTag")
			}
		}
		out = append(out, view)
	}
	return out
}

// RoutingRuleJSON 返回单条规则的原始 JSON，供通用编辑器使用。
func (s *Session) RoutingRuleJSON(index int) string {
	arr, ok := s.routingRulesArray(false)
	if !ok || index < 0 || index >= len(arr.Items) {
		return ""
	}
	return string(jsonx.Stringify(arr.Items[index]))
}

func (s *Session) routingRulesArray(create bool) (*jsonx.Array, bool) {
	if s.Working.Routing == nil {
		if !create {
			return nil, false
		}
		s.Working.Routing = &domain.RoutingConfig{}
	}
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok {
		if !create {
			return nil, false
		}
		arr = &jsonx.Array{}
		s.Working.Routing.Rules = arr
	}
	return arr, true
}

func (s *Session) RoutingBalancerCount() int {
	if s.Working.Routing == nil {
		return 0
	}
	if arr, ok := s.Working.Routing.Balancers.(*jsonx.Array); ok {
		return len(arr.Items)
	}
	return 0
}

func (s *Session) AddRoutingRule(raw string) error {
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	obj, ok := v.(*jsonx.Object)
	if !ok {
		return errors.New("routing rule 必须是 JSON 对象")
	}
	if s.Working.Routing == nil {
		s.Working.Routing = &domain.RoutingConfig{}
	}
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok {
		arr = &jsonx.Array{}
	}
	arr.Items = append(arr.Items, obj)
	s.Working.Routing.Rules = arr
	s.Dirty = true
	return nil
}

func (s *Session) UpdateRoutingRule(index int, raw string) error {
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	if _, ok := v.(*jsonx.Object); !ok {
		return errors.New("routing rule 必须是 JSON 对象")
	}
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok || index < 0 || index >= len(arr.Items) {
		return errors.New("routing rule 不存在")
	}
	arr.Items[index] = v
	s.Dirty = true
	return nil
}

// DuplicateRoutingRule 深拷贝规则并插入源规则之后；匹配条件、目标与未知键全部保留。
func (s *Session) DuplicateRoutingRule(index int) (int, error) {
	arr, ok := s.routingRulesArray(false)
	if !ok || index < 0 || index >= len(arr.Items) {
		return 0, errors.New("routing rule 不存在")
	}
	clone := jsonx.Clone(arr.Items[index])
	arr.Items = append(arr.Items, nil)
	copy(arr.Items[index+2:], arr.Items[index+1:])
	arr.Items[index+1] = clone
	s.Dirty = true
	return index + 1, nil
}

// RoutingRuleIndexesForInboundTag 返回 inboundTag 精确包含 tag 的规则下标。
func (s *Session) RoutingRuleIndexesForInboundTag(tag string) []int {
	if tag == "" {
		return nil
	}
	arr, ok := s.routingRulesArray(false)
	if !ok {
		return nil
	}
	var out []int
	for i, item := range arr.Items {
		obj, ok := item.(*jsonx.Object)
		if ok && stringListContains(rawJSONStringListField(obj, "inboundTag"), tag) {
			out = append(out, i)
		}
	}
	return out
}

// AddRoutingRuleForDNS 追加仅预填 inboundTag 的规则，返回新下标。
// 不根据 DNS domains 臆造 outboundTag 或其他匹配条件。
func (s *Session) AddRoutingRuleForDNS(tag string) (int, error) {
	if tag == "" {
		return 0, errors.New("DNS server 尚未设置 tag")
	}
	rule := &jsonx.Object{Keys: []jsonx.Key{{
		Name:  "inboundTag",
		Value: &jsonx.Array{Items: []jsonx.Value{&jsonx.String{Decoded: tag}}},
	}}}
	arr, _ := s.routingRulesArray(true)
	arr.Items = append(arr.Items, rule)
	s.Working.Routing.Rules = arr
	s.Dirty = true
	return len(arr.Items) - 1, nil
}

func (s *Session) DeleteRoutingRule(index int) {
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok || index < 0 || index >= len(arr.Items) {
		return
	}
	arr.Items = append(arr.Items[:index], arr.Items[index+1:]...)
	s.Dirty = true
}

func (s *Session) MoveRoutingRule(index, delta int) bool {
	if s.Working.Routing == nil {
		return false
	}
	arr, ok := s.Working.Routing.Rules.(*jsonx.Array)
	if !ok {
		return false
	}
	target := index + delta
	if index < 0 || target < 0 || target >= len(arr.Items) {
		return false
	}
	arr.Items[index], arr.Items[target] = arr.Items[target], arr.Items[index]
	s.Dirty = true
	return true
}

func (s *Session) DNSJSON() string {
	if s.Working.DNS == nil {
		return ""
	}
	return string(jsonx.Stringify(s.Working.DNS.Servers))
}

func (s *Session) dnsServersArray(create bool) (*jsonx.Array, error) {
	if s.Working.DNS == nil {
		if !create {
			return nil, errors.New("dns 段未配置")
		}
		s.Working.DNS = &domain.DNSConfig{}
	}
	arr, ok := s.Working.DNS.Servers.(*jsonx.Array)
	if !ok {
		if !create {
			return nil, errors.New("dns.servers 不是数组")
		}
		arr = &jsonx.Array{}
		s.Working.DNS.Servers = arr
	}
	return arr, nil
}

func (s *Session) AddDNSServer(raw string) error {
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	arr, err := s.dnsServersArray(true)
	if err != nil {
		return err
	}
	arr.Items = append(arr.Items, v)
	s.Dirty = true
	return nil
}

func (s *Session) UpdateDNSServer(index int, raw string) error {
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	arr, err := s.dnsServersArray(false)
	if err != nil || index < 0 || index >= len(arr.Items) {
		return errors.New("DNS server 不存在")
	}
	arr.Items[index] = v
	s.Dirty = true
	return nil
}

func (s *Session) DeleteDNSServer(index int) {
	arr, err := s.dnsServersArray(false)
	if err != nil || index < 0 || index >= len(arr.Items) {
		return
	}
	arr.Items = append(arr.Items[:index], arr.Items[index+1:]...)
	s.Dirty = true
}

func (s *Session) DNSServerJSON(index int) string {
	arr, err := s.dnsServersArray(false)
	if err != nil || index < 0 || index >= len(arr.Items) {
		return ""
	}
	return string(jsonx.Stringify(arr.Items[index]))
}

// DNSServerView 是 DNS server 列表所需的摘要。
type DNSServerView struct {
	Index      int
	Address    string
	Tag        string
	Domains    int
	References int
}

func (s *Session) DNSServers() []DNSServerView {
	arr, err := s.dnsServersArray(false)
	if err != nil {
		return nil
	}
	out := make([]DNSServerView, 0, len(arr.Items))
	for i, item := range arr.Items {
		view := DNSServerView{Index: i}
		if obj, ok := item.(*jsonx.Object); ok {
			view.Address = rawFieldText(obj, "address")
			view.Tag = rawJSONStringField(obj, "tag")
			view.Domains = len(rawJSONStringListField(obj, "domains"))
		} else {
			view.Address = rawFieldText(&jsonx.Object{Keys: []jsonx.Key{{Name: "address", Value: item}}}, "address")
		}
		if view.Tag != "" {
			view.References = len(s.ReferencesToTag(domain.ProtocolInbound, view.Tag).Rules)
		}
		out = append(out, view)
	}
	return out
}

// DNSServerValues 读取单个 server 的表单文本。
func (s *Session) DNSServerValues(index int, keys []string) map[string]string {
	arr, err := s.dnsServersArray(false)
	if err != nil || index < 0 || index >= len(arr.Items) {
		return nil
	}
	obj, ok := arr.Items[index].(*jsonx.Object)
	if !ok {
		wrapped := &jsonx.Object{Keys: []jsonx.Key{{Name: "address", Value: arr.Items[index]}}}
		return rawObjectValues(wrapped, keys)
	}
	return rawObjectValues(obj, keys)
}

// UpdateDNSServerValues 只修改给定键，其他字段与注释保持原样。
func (s *Session) UpdateDNSServerValues(index int, values map[string]string) error {
	arr, err := s.dnsServersArray(false)
	if err != nil || index < 0 || index >= len(arr.Items) {
		return errors.New("DNS server 不存在")
	}
	original := jsonx.Clone(arr.Items[index])
	kinds := dnsServerFieldKinds()
	if _, ok := arr.Items[index].(*jsonx.Object); !ok {
		wrapped := &jsonx.Object{Keys: []jsonx.Key{{Name: "address", Value: arr.Items[index]}}}
		changed := false
		for key, text := range values {
			if key == "address" {
				continue
			}
			if strings.TrimSpace(text) != rawFieldText(wrapped, key) {
				changed = true
				break
			}
		}
		addressChanged := false
		if text, ok := values["address"]; ok {
			addressChanged = strings.TrimSpace(text) != rawFieldText(wrapped, "address")
		}
		if !changed && !addressChanged {
			return nil
		}
		address := values["address"]
		if strings.TrimSpace(address) == "" {
			return errors.New("DNS server 地址不能为空")
		}
		v, err := parseRawField(address, rawAddress)
		if err != nil {
			return err
		}
		obj := &jsonx.Object{Keys: []jsonx.Key{{Name: "address", Value: v}}}
		candidate := jsonx.Value(obj)
		if err := updateRawObject(candidate, values, kinds); err != nil {
			return err
		}
		arr.Items[index] = candidate
	} else if err := updateRawObject(arr.Items[index], values, kinds); err != nil {
		return err
	}
	if !jsonx.Equal(original, arr.Items[index]) {
		s.Dirty = true
	}
	return nil
}

func dnsServerFieldKinds() map[string]rawFieldKind {
	kinds := map[string]rawFieldKind{
		"address": rawAddress, "clientIp": rawAddress, "port": rawInteger,
		"timeoutMs": rawInteger, "serveExpiredTTL": rawInteger,
		"skipFallback": rawBool, "disableCache": rawBool, "serveStale": rawBool,
		"finalQuery": rawBool,
	}
	for _, key := range []string{"domains", "expectedIPs", "expectIPs", "unexpectedIPs"} {
		kinds[key] = rawStringList
	}
	for _, key := range []string{"id", "tag", "queryStrategy"} {
		kinds[key] = rawString
	}
	return kinds
}

func (s *Session) DNSserverCount() int {
	if s.Working.DNS == nil {
		return 0
	}
	if arr, ok := s.Working.DNS.Servers.(*jsonx.Array); ok {
		return len(arr.Items)
	}
	return 0
}

// SniffingSummary 汇总所有入站的 sniffing 状态；出站也可配置时一并计数。
func (s *Session) SniffingSummary() string {
	enabled := 0
	configured := 0
	for _, in := range s.Working.Inbounds {
		if sniff, ok := in.Sniffing.Value(); ok && sniff != nil {
			configured++
			if sniff.Enabled {
				enabled++
			}
		}
	}
	if configured == 0 {
		return "—"
	}
	return fmt.Sprintf("%d 个入站已配置 · %d 启用", configured, enabled)
}

// StatsState 返回 stats 段在总览中的状态。
func (s *Session) StatsState() string {
	if s.Working.Stats == nil {
		return "—"
	}
	if _, ok := s.Working.Stats.(*jsonx.Null); ok {
		return "null（不生效）"
	}
	if obj, ok := s.Working.Stats.(*jsonx.Object); ok {
		if len(obj.Keys) == 0 {
			return "已配置（空对象）"
		}
		return "原样保留"
	}
	return "原样保留"
}

// SetStatsEnabled 启用时写空对象；停用仅在 stats 为空对象时删除，避免误删未知内容。
func (s *Session) SetStatsEnabled(enabled bool) {
	if !enabled {
		if obj, ok := s.Working.Stats.(*jsonx.Object); ok && len(obj.Keys) == 0 {
			s.Working.Stats = nil
			s.Dirty = true
		}
		return
	}
	if _, isNull := s.Working.Stats.(*jsonx.Null); isNull {
		s.Working.Stats = nil
	}
	if s.Working.Stats == nil {
		s.Working.Stats = &jsonx.Object{}
		s.Dirty = true
	}
}

// PolicyLevelView 是 levels 映射中的一项；键按文本保留，排序仅用于稳定显示。
type PolicyLevelView struct {
	Key  string
	JSON string
}

func (s *Session) PolicyLevels() []PolicyLevelView {
	if s.Working.Policy == nil {
		return nil
	}
	obj, ok := s.Working.Policy.Levels.(*jsonx.Object)
	if !ok {
		return nil
	}
	out := make([]PolicyLevelView, 0, len(obj.Keys))
	for _, key := range obj.Keys {
		out = append(out, PolicyLevelView{Key: key.Name, JSON: strings.TrimSpace(string(jsonx.Stringify(key.Value)))})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func (s *Session) PolicyLevelValues(key string, names []string) map[string]string {
	obj := s.policyLevelsObject(false)
	if obj == nil {
		return nil
	}
	for _, item := range obj.Keys {
		if item.Name == key {
			return rawObjectValues(item.Value, names)
		}
	}
	return nil
}

func (s *Session) UpdatePolicyLevel(key string, values map[string]string) error {
	obj := s.policyLevelsObject(true)
	if obj == nil {
		return errors.New("policy.levels 不可用")
	}
	kinds := map[string]rawFieldKind{
		"handshake": rawInteger, "connIdle": rawInteger, "uplinkOnly": rawInteger,
		"downlinkOnly": rawInteger, "bufferSize": rawSignedInteger,
		"statsUserUplink": rawBool, "statsUserDownlink": rawBool, "statsUserOnline": rawBool,
	}
	for i := range obj.Keys {
		if obj.Keys[i].Name != key {
			continue
		}
		original := jsonx.Clone(obj.Keys[i].Value)
		if _, ok := obj.Keys[i].Value.(*jsonx.Object); !ok {
			obj.Keys[i].Value = &jsonx.Object{}
		}
		if err := updateRawObject(obj.Keys[i].Value, values, kinds); err != nil {
			return err
		}
		if !jsonx.Equal(original, obj.Keys[i].Value) {
			s.Dirty = true
		}
		return nil
	}
	level := &jsonx.Object{}
	if err := updateRawObject(level, values, kinds); err != nil {
		return err
	}
	if len(level.Keys) == 0 {
		return nil
	}
	obj.Keys = append(obj.Keys, jsonx.Key{Name: key, Value: level})
	s.Dirty = true
	return nil
}

func (s *Session) DeletePolicyLevel(key string) {
	obj := s.policyLevelsObject(false)
	if obj == nil {
		return
	}
	removeRawObjectKey(obj, key)
	s.Dirty = true
}

func (s *Session) policyLevelsObject(create bool) *jsonx.Object {
	if s.Working.Policy == nil {
		if !create {
			return nil
		}
		s.Working.Policy = &domain.PolicyConfig{}
	}
	obj, ok := s.Working.Policy.Levels.(*jsonx.Object)
	if !ok {
		if !create {
			return nil
		}
		obj = &jsonx.Object{}
		s.Working.Policy.Levels = obj
	}
	return obj
}

// ExtraSegmentView 标记未建模顶层段的界面状态。
type ExtraSegmentView struct {
	Key   string
	State string // removed / empty / raw
}

func (s *Session) ExtraSegments() []ExtraSegmentView {
	var out []ExtraSegmentView
	for _, raw := range s.Working.Extra {
		switch raw.Key {
		case "reverse":
			if _, ok := raw.Value.(*jsonx.Null); ok {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "empty"})
			} else {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "removed"})
			}
		case "transport":
			if obj, ok := raw.Value.(*jsonx.Object); ok && len(obj.Keys) == 0 {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "empty"})
			} else {
				out = append(out, ExtraSegmentView{Key: raw.Key, State: "removed"})
			}
		case "metrics", "stats":
			out = append(out, ExtraSegmentView{Key: raw.Key, State: "raw"})
		}
	}
	return out
}

// RoutingRuleValues 读取表单字段的可编辑文本；未列出的键不会被修改。
func (s *Session) RoutingRuleValues(index int, keys []string) map[string]string {
	arr, ok := s.routingRulesArray(false)
	if !ok || index < 0 || index >= len(arr.Items) {
		return nil
	}
	return rawObjectValues(arr.Items[index], keys)
}

// UpdateRoutingRuleValues 按 Xray RawFieldRule 的字段类型写回；未变化的键保留原字面量与注释。
func (s *Session) UpdateRoutingRuleValues(index int, values map[string]string) error {
	arr, ok := s.routingRulesArray(false)
	if !ok || index < 0 || index >= len(arr.Items) {
		return errors.New("routing rule 不存在")
	}
	original := jsonx.Clone(arr.Items[index])
	kinds := map[string]rawFieldKind{}
	for _, key := range []string{"domain", "domains", "ip", "sourceIP", "source", "user", "inboundTag", "protocol", "localIP", "process", "localOS"} {
		kinds[key] = rawStringList
	}
	for _, key := range []string{"port", "sourcePort", "vlessRoute", "localPort"} {
		kinds[key] = rawPortList
	}
	kinds["network"] = rawStringList
	kinds["attrs"] = rawJSONObject
	kinds["webhook"] = rawJSONObject
	if err := updateRawObject(arr.Items[index], values, kinds); err != nil {
		return err
	}
	if !jsonx.Equal(original, arr.Items[index]) {
		s.Dirty = true
	}
	return nil
}

// UpdateRoutingTarget 保证 outboundTag / balancerTag 互斥。
func (s *Session) UpdateRoutingTarget(index int, target, tag string) error {
	values := map[string]string{"outboundTag": "", "balancerTag": ""}
	if target == "balancer" {
		values["balancerTag"] = tag
	} else {
		values["outboundTag"] = tag
	}
	return s.UpdateRoutingRuleValues(index, values)
}

// BalancerViews 返回 balancer 列表摘要。
type BalancerViews struct {
	Index int
	Tag   string
}

func (s *Session) Balancers() []BalancerViews {
	arr := s.balancersArray(false)
	if arr == nil {
		return nil
	}
	out := make([]BalancerViews, 0, len(arr.Items))
	for i, item := range arr.Items {
		tag := ""
		if obj, ok := item.(*jsonx.Object); ok {
			tag = rawJSONStringField(obj, "tag")
		}
		out = append(out, BalancerViews{Index: i, Tag: tag})
	}
	return out
}

func (s *Session) BalancerJSON(index int) string {
	arr := s.balancersArray(false)
	if arr == nil || index < 0 || index >= len(arr.Items) {
		return ""
	}
	return string(jsonx.Stringify(arr.Items[index]))
}

func (s *Session) BalancerValues(index int, keys []string) map[string]string {
	arr := s.balancersArray(false)
	if arr == nil || index < 0 || index >= len(arr.Items) {
		return nil
	}
	return rawObjectValues(arr.Items[index], keys)
}

func (s *Session) UpdateBalancerValues(index int, values map[string]string) error {
	arr := s.balancersArray(true)
	if arr == nil || index < 0 || index >= len(arr.Items) {
		return errors.New("balancer 不存在")
	}
	original := jsonx.Clone(arr.Items[index])
	kinds := map[string]rawFieldKind{
		"tag": rawString, "selector": rawStringList, "fallbackTag": rawString,
		"strategy": rawJSONObject,
	}
	if _, hasType := values["strategy.type"]; hasType {
		obj, ok := arr.Items[index].(*jsonx.Object)
		if !ok {
			return errors.New("balancer 必须是对象")
		}
		typeText := values["strategy.type"]
		settingsText := values["strategy.settings"]
		strategy := jsonObjectField(obj, "strategy", false)
		if strategy == nil && (typeText != "" || settingsText != "") {
			strategy = jsonObjectField(obj, "strategy", true)
		}
		if strategy != nil {
			if err := setRawField(strategy, "type", typeText, rawString); err != nil {
				return err
			}
			if settingsText == "" {
				removeRawObjectKey(strategy, "settings")
			} else {
				v, err := parseRawField(settingsText, rawJSONObject)
				if err != nil {
					return err
				}
				setRawJSONValue(strategy, "settings", v)
			}
		}
		delete(values, "strategy.type")
		delete(values, "strategy.settings")
	}
	if err := updateRawObject(arr.Items[index], values, kinds); err != nil {
		return err
	}
	if !jsonx.Equal(original, arr.Items[index]) {
		s.Dirty = true
	}
	return nil
}

func jsonObjectField(obj *jsonx.Object, key string, create bool) *jsonx.Object {
	for i := range obj.Keys {
		if obj.Keys[i].Name == key {
			if child, ok := obj.Keys[i].Value.(*jsonx.Object); ok {
				return child
			}
			if create {
				child := &jsonx.Object{}
				obj.Keys[i].Value = child
				return child
			}
			return nil
		}
	}
	if !create {
		return nil
	}
	child := &jsonx.Object{}
	obj.Keys = append(obj.Keys, jsonx.Key{Name: key, Value: child})
	return child
}

func setRawJSONValue(obj *jsonx.Object, key string, value jsonx.Value) {
	for i := range obj.Keys {
		if obj.Keys[i].Name == key {
			obj.Keys[i].Value = value
			return
		}
	}
	obj.Keys = append(obj.Keys, jsonx.Key{Name: key, Value: value})
}

func (s *Session) AddBalancer(raw string) error {
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	if _, ok := v.(*jsonx.Object); !ok {
		return errors.New("balancer 必须是 JSON 对象")
	}
	arr := s.balancersArray(true)
	arr.Items = append(arr.Items, v)
	s.Dirty = true
	return nil
}

func (s *Session) UpdateBalancerJSON(index int, raw string) error {
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return err
	}
	if _, ok := v.(*jsonx.Object); !ok {
		return errors.New("balancer 必须是 JSON 对象")
	}
	arr := s.balancersArray(false)
	if arr == nil || index < 0 || index >= len(arr.Items) {
		return errors.New("balancer 不存在")
	}
	arr.Items[index] = v
	s.Dirty = true
	return nil
}

func (s *Session) DeleteBalancer(index int) {
	arr := s.balancersArray(false)
	if arr == nil || index < 0 || index >= len(arr.Items) {
		return
	}
	arr.Items = append(arr.Items[:index], arr.Items[index+1:]...)
	s.Dirty = true
}

func (s *Session) balancersArray(create bool) *jsonx.Array {
	if s.Working.Routing == nil {
		if !create {
			return nil
		}
		s.Working.Routing = &domain.RoutingConfig{}
	}
	arr, ok := s.Working.Routing.Balancers.(*jsonx.Array)
	if !ok {
		if !create {
			return nil
		}
		arr = &jsonx.Array{}
		s.Working.Routing.Balancers = arr
	}
	return arr
}

// BalancerFormValues 展开 strategy.type / strategy.settings 两个表单键。
func (s *Session) BalancerFormValues(index int) map[string]string {
	values := s.BalancerValues(index, []string{"tag", "selector", "fallbackTag"})
	arr := s.balancersArray(false)
	if values == nil || arr == nil || index < 0 || index >= len(arr.Items) {
		return nil
	}
	if obj, ok := arr.Items[index].(*jsonx.Object); ok {
		if strategy := jsonObjectField(obj, "strategy", false); strategy != nil {
			values["strategy.type"] = rawFieldText(strategy, "type")
			values["strategy.settings"] = rawFieldText(strategy, "settings")
		}
	}
	if _, ok := values["strategy.type"]; !ok {
		values["strategy.type"] = ""
		values["strategy.settings"] = ""
	}
	return values
}

// OutboundTags 返回当前出站标签，供目标字段补全。
func (s *Session) OutboundTags() []string {
	tags := make([]string, 0, len(s.Working.Outbounds))
	for _, out := range s.Working.Outbounds {
		if tag, ok := out.Tag.Value(); ok && tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

func rawJSONStringField(obj *jsonx.Object, key string) string {
	for _, k := range obj.Keys {
		if strings.EqualFold(k.Name, key) {
			if str, ok := k.Value.(*jsonx.String); ok {
				return str.Decoded
			}
		}
	}
	return ""
}
