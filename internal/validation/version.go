package validation

import (
	"reflect"
	"strconv"
	"strings"

	"XrayForge/internal/domain"
)

// parseVersion 解析严格的 x.y.z（三段十进制）；任何非法输入都返回 ok=false。
func parseVersion(s string) (v [3]int, ok bool) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return v, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		v[i] = n
	}
	return v, true
}

// compareVersion 逐段数值比较：a < b 返回 -1，a > b 返回 1，相等返回 0。
func compareVersion(a, b [3]int) int {
	for i := range a {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

// versionBoundIssue 按 [Since, Until) 语义判断字段在当前二进制下是否不受支持。
// Since 含、Until 不含；任一端为空或解析失败都不产生该端告警。
func versionBoundIssue(field domain.FieldSpec, path, detected string) (Issue, bool) {
	current, ok := parseVersion(detected)
	if !ok {
		return Issue{}, false
	}
	var since, until [3]int
	hasSince, hasUntil := false, false
	if field.Since != "" {
		since, hasSince = parseVersion(field.Since)
	}
	if field.Until != "" {
		until, hasUntil = parseVersion(field.Until)
	}
	if !hasSince && !hasUntil {
		return Issue{}, false
	}
	issue := Issue{
		Severity: SeverityWarning, Code: "version.unsupported_field", Path: path, Source: SourceVersion,
	}
	if hasSince && compareVersion(current, since) < 0 {
		issue.Message = "字段 " + field.Name + " 自 " + field.Since + " 起才被支持，当前二进制为 " + detected
		issue.Suggestion = "升级 Xray 到 " + field.Since + " 或更高版本，或删除该字段"
		return issue, true
	}
	if hasUntil && compareVersion(current, until) >= 0 {
		issue.Message = "字段 " + field.Name + " 自 " + field.Until + " 起不再被支持，当前二进制为 " + detected
		issue.Suggestion = "改用替代字段，或将 Xray 降级到 " + field.Until + " 之前"
		return issue, true
	}
	return Issue{}, false
}

// unsupportedFieldRules 遍历已声明且已核实的字段，只对配置中显式写出的非 null 字段告警。
// 版本未知（DetectedVersion 为空或无法解析）时不执行，与现有版本提示一致。
func unsupportedFieldRules(cfg *domain.Config, detected string) []Issue {
	if detected == "" {
		return nil
	}
	if _, ok := parseVersion(detected); !ok {
		return nil
	}
	var issues []Issue
	walkKnownStructs(cfg, func(v reflect.Value, spec *domain.TypeSpec, cur *domain.Cursor) {
		base := baseOfValue(v)
		for _, field := range spec.Fields() {
			if !field.Verified || field.Since == "" && field.Until == "" {
				continue
			}
			if !fieldPresent(base, field.Name) || isNullValue(base.Meta[field.Name].OriginalValue) {
				continue
			}
			if issue, ok := versionBoundIssue(field, cur.Field(field.Name).String(), detected); ok {
				issues = append(issues, issue)
			}
		}
	})
	return issues
}
