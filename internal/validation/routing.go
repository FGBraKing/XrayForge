package validation

import (
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

type routingRule struct {
	index       int
	path        *domain.Cursor
	outboundTag string
	balancerTag string
	hasOutbound bool
	hasBalancer bool
}

// routingRules 处理 Raw 保存的 rules/balancers。字段名匹配沿用 Xray 的大小写不敏感行为。
func routingRules(cfg *domain.Config) []Issue {
	if cfg.Routing == nil {
		return nil
	}
	var issues []Issue
	root := (&domain.Cursor{}).Field("routing")
	rules := parseRoutingRules(cfg.Routing.Rules, root.Field("rules"))
	balancers := parseBalancers(cfg.Routing.Balancers, root.Field("balancers"))
	balancerTags := map[string]bool{}
	for _, b := range balancers {
		if b.tag != "" {
			balancerTags[b.tag] = true
		}
	}
	outboundTags := cfg.OutboundTags()

	for _, rule := range rules {
		if !rule.hasOutbound && !rule.hasBalancer {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.condition", Path: rule.path.String(), Source: SourceField,
				Message:    "routing rule 必须填写 outboundTag 或 balancerTag",
				Suggestion: "指定一个出站标签或负载均衡器标签",
			})
		}
		if rule.hasOutbound && rule.hasBalancer {
			issues = append(issues, Issue{
				Severity: SeverityWarning, Code: "semantic.target_conflict", Path: rule.path.String(), Source: SourceSemantic,
				Message:    "同时写了 outboundTag 和 balancerTag；Xray 优先使用 outboundTag",
				Suggestion: "删除不生效的 balancerTag，避免误解",
			})
		}
		if rule.hasBalancer && rule.balancerTag != "" && !balancerTags[rule.balancerTag] {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "reference.unknown_balancer_tag",
				Path: rule.path.Field("balancerTag").String(), Source: SourceReference,
				Message:    "引用的负载均衡器不存在：" + rule.balancerTag,
				Suggestion: "检查拼写，或先在 routing.balancers 中创建对应标签",
			})
		}
	}

	for _, b := range balancers {
		if b.tag == "" {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.required", Path: b.path.Field("tag").String(), Source: SourceField,
				Message: "balancer 缺少 tag", Suggestion: "填写唯一的负载均衡器标签",
			})
		}
		if len(b.selectors) == 0 {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.required", Path: b.path.Field("selector").String(), Source: SourceField,
				Message: "balancer 的 selector 不能为空", Suggestion: "填写一个或多个出站标签前缀",
			})
		} else if !selectorMatchesAny(b.selectors, outboundTags) {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "reference.empty_selector", Path: b.path.Field("selector").String(), Source: SourceReference,
				Message: "selector 按前缀匹配不到任何出站标签", Suggestion: "检查 selector 拼写，或先创建匹配的出站",
			})
		}
		if b.strategy != "" {
			switch strings.ToLower(b.strategy) {
			case "random", "leastload", "leastping", "roundrobin":
			default:
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "field.enum", Path: b.path.Field("strategy").Field("type").String(), Source: SourceField,
					Message:    "未知负载均衡策略 " + b.strategy,
					Suggestion: "使用 random、leastLoad、leastPing 或 roundRobin",
				})
			}
		}
		if b.fallbackTag != "" && !containsString(outboundTags, b.fallbackTag) {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "reference.unknown_outbound_tag",
				Path: b.path.Field("fallbackTag").String(), Source: SourceReference,
				Message: "fallbackTag 引用的出站不存在：" + b.fallbackTag,
			})
		}
	}

	if cfg.Routing.Script != "" {
		_, hasStrategy := cfg.Routing.DomainStrategy.Value()
		if hasStrategy || arrayLen(cfg.Routing.Rules) > 0 {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.condition", Path: root.Field("script").String(), Source: SourceField,
				Message:    "routing.script 不能与 domainStrategy 或 rules 同时使用",
				Suggestion: "删除互斥配置，只保留一种路由方式",
			})
		}
	}
	return issues
}

func parseRoutingRules(v jsonx.Value, root *domain.Cursor) []routingRule {
	arr, ok := v.(*jsonx.Array)
	if !ok {
		return nil
	}
	var out []routingRule
	for i, item := range arr.Items {
		obj, ok := item.(*jsonx.Object)
		if !ok {
			continue
		}
		cur := root.Index(i)
		rule := routingRule{index: i, path: cur}
		if value, exists := objectValueOK(obj, "outboundTag"); exists {
			rule.hasOutbound = true
			rule.outboundTag = jsonString(value)
		}
		if value, exists := objectValueOK(obj, "balancerTag"); exists {
			rule.hasBalancer = true
			rule.balancerTag = jsonString(value)
		}
		out = append(out, rule)
	}
	return out
}

type balancerInfo struct {
	tag         string
	selectors   []string
	strategy    string
	fallbackTag string
	path        *domain.Cursor
}

func parseBalancers(v jsonx.Value, root *domain.Cursor) []balancerInfo {
	arr, ok := v.(*jsonx.Array)
	if !ok {
		return nil
	}
	var out []balancerInfo
	for i, item := range arr.Items {
		obj, ok := item.(*jsonx.Object)
		if !ok {
			continue
		}
		cur := root.Index(i)
		b := balancerInfo{path: cur}
		b.tag = jsonStringField(obj, "tag")
		b.fallbackTag = jsonStringField(obj, "fallbackTag")
		b.selectors = stringArrayField(obj, "selector")
		if strategy := objectValue(obj, "strategy"); strategy != nil {
			if strategyObj, ok := strategy.(*jsonx.Object); ok {
				b.strategy = jsonStringField(strategyObj, "type")
			} else if s, ok := strategy.(*jsonx.String); ok {
				b.strategy = s.Decoded
			}
		}
		out = append(out, b)
	}
	return out
}

func objectValueOK(obj *jsonx.Object, key string) (jsonx.Value, bool) {
	for _, k := range obj.Keys {
		if strings.EqualFold(k.Name, key) {
			return k.Value, true
		}
	}
	return nil, false
}

func jsonStringField(obj *jsonx.Object, key string) string {
	v, _ := objectValueOK(obj, key)
	return jsonString(v)
}

func jsonString(v jsonx.Value) string {
	if s, ok := v.(*jsonx.String); ok {
		return s.Decoded
	}
	return ""
}

func selectorMatchesAny(selectors, outboundTags []string) bool {
	for _, selector := range selectors {
		for _, tag := range outboundTags {
			if strings.HasPrefix(tag, selector) {
				return true
			}
		}
	}
	return false
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func arrayLen(v jsonx.Value) int {
	if arr, ok := v.(*jsonx.Array); ok {
		return len(arr.Items)
	}
	return 0
}
