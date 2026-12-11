package validation

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

// fieldRules 执行声明表中已核实的通用约束，以及少量依赖原始 JSON 形态的规则。
func fieldRules(cfg *domain.Config) []Issue {
	var issues []Issue
	// 注意：inbound.settings 可省略或为 null，Xray 以 "{}" 载入（xray.go:174-177 实测），不是必填项。
	walkKnownStructs(cfg, func(v reflect.Value, spec *domain.TypeSpec, cur *domain.Cursor) {
		issues = append(issues, validateStruct(v, spec, cur)...)
	})
	issues = append(issues, rawShapeRules(cfg)...)
	issues = append(issues, nestedIdentityRules(cfg)...)
	return issues
}

func validateStruct(v reflect.Value, spec *domain.TypeSpec, cur *domain.Cursor) []Issue {
	base := baseOfValue(v)
	var issues []Issue
	for _, field := range spec.Fields() {
		if !field.Verified {
			continue
		}
		fv := v.FieldByName(field.GoName)
		path := cur.Field(field.Name).String()
		present := fieldPresent(base, field.Name)
		raw := base.Meta[field.Name].OriginalValue

		if present {
			if isNullValue(raw) {
				if field.Required {
					issues = append(issues, requiredIssue(path, field))
				}
				continue
			}
			if field.Required && rawEmptyString(raw) {
				issues = append(issues, requiredIssue(path, field))
				continue
			}
			if rawInvalid(base, field.Name) {
				// 结构级已报 type_mismatch；整型溢出额外给出更具体的 field.range。
				if issue, ok := integerLiteralRange(field, fv, raw, path); ok {
					issues = append(issues, issue)
				}
				continue
			}
			if issue, ok := scalarConstraint(field, fv, raw, path); ok {
				issues = append(issues, issue)
			}
		} else if field.Required && zeroForRequired(field, fv) {
			issues = append(issues, requiredIssue(path, field))
		}

		if field.Condition != nil && field.Condition.When != "" {
			if issue, ok := conditionIssue(v, spec, base, field, cur); ok {
				issues = append(issues, issue)
			}
		}
	}
	return issues
}

func fieldPresent(base *domain.Base, name string) bool {
	if _, ok := base.Meta[name]; ok {
		return true
	}
	return hasOrder(base, name)
}

func rawInvalid(base *domain.Base, name string) bool {
	for _, raw := range base.Extra {
		if raw.Invalid && strings.EqualFold(raw.Key, name) {
			return true
		}
	}
	return false
}

func isNullValue(v jsonx.Value) bool {
	_, ok := v.(*jsonx.Null)
	return ok
}

func requiredIssue(path string, field domain.FieldSpec) Issue {
	return Issue{
		Severity: SeverityError, Code: "field.required", Path: path, Source: SourceField,
		Message: "缺少必填字段 " + field.Name, Suggestion: requiredSuggestion(field),
	}
}

func requiredSuggestion(field domain.FieldSpec) string {
	switch field.Name {
	case "decryption":
		return "通常填写 none；启用 VLESS Encryption 时按其参数填写"
	case "id":
		return "填写客户端 UUID；也可使用 Xray 支持的短标识派生形式"
	case "address":
		return "填写服务器地址（IP、域名或 env: 变量名）"
	case "password":
		return "填写密码"
	case "port":
		return "填写 1..65535 的远端端口"
	case "method":
		return "填写受支持的加密方法"
	default:
		return "填写该字段；如确实不需要，请核对官方配置结构"
	}
}

func zeroForRequired(field domain.FieldSpec, fv reflect.Value) bool {
	if isOptionalType(fv.Type()) {
		if fv.Addr().MethodByName("IsSet").Call(nil)[0].Bool() {
			return fv.Addr().MethodByName("IsNull").Call(nil)[0].Bool()
		}
		return true
	}
	switch fv.Kind() {
	case reflect.String:
		return fv.String() == ""
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fv.Uint() == 0
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fv.Int() == 0
	case reflect.Pointer, reflect.Interface, reflect.Slice:
		return fv.IsNil()
	default:
		return false
	}
}

func scalarConstraint(field domain.FieldSpec, fv reflect.Value, raw jsonx.Value, path string) (Issue, bool) {
	if isOptionalType(fv.Type()) {
		if fv.Addr().MethodByName("IsNull").Call(nil)[0].Bool() {
			return Issue{}, false
		}
		inner := fv.Addr().MethodByName("Value").Call(nil)[0]
		if !inner.IsValid() {
			return Issue{}, false
		}
		fv = inner
	}
	for fv.Kind() == reflect.Pointer || fv.Kind() == reflect.Interface {
		if fv.IsNil() {
			return Issue{}, false
		}
		fv = fv.Elem()
	}

	// Enum 与 Pattern 同时存在时由 Pattern 判定合法性：
	// decryption / encryption 既接受 none，也接受 xray vlessenc 生成的复杂形态，
	// 此时枚举只是选值屏的可选集合，不能据此判错。
	if len(field.Enum) > 0 && field.Pattern == "" && fv.Kind() == reflect.String {
		value := fv.String()
		if value != "" || !enumContains(field.Enum, "", field.EnumFold) {
			matched := enumContains(field.Enum, value, field.EnumFold)
			removed := enumContains(field.RemovedEnum, value, true)
			if removed || (!matched && !field.EnumFallback) {
				message := "取值 " + value + " 不受支持" + enumExpectation(field)
				suggestion := "改为受支持的取值；未知传输/安全协议会被 Xray 拒绝"
				if removed {
					message = "取值 " + value + " 在 26.11.9 已被移除，Build 会直接报错"
					suggestion = removedSuggestion(field.Name, value)
				}
				return Issue{
					Severity: SeverityError, Code: "field.enum", Path: path, Source: SourceField,
					Message: message, Suggestion: suggestion,
				}, true
			}
			if !matched && field.EnumFallback {
				return Issue{
					Severity: SeverityWarning, Code: "field.enum_fallback", Path: path, Source: SourceField,
					Message:    "取值 " + value + " 无法识别，Xray 会静默回退到默认行为",
					Suggestion: "确认拼写；若依赖默认行为，可删除该字段或改为默认值",
				}, true
			}
		}
	}

	if field.Pattern == "xray-uuid" && fv.Kind() == reflect.String {
		value := fv.String()
		if value != "" && !domain.ValidXrayUUID(value) {
			return Issue{
				Severity: SeverityError, Code: "field.pattern", Path: path, Source: SourceField,
				Message:    "不是有效的 Xray UUID：" + value,
				Suggestion: "填写 32/36 位十六进制 UUID，或 1~30 字符的派生标识；不要填 31/33~35 字符的截断 UUID",
			}, true
		}
	}

	// VLESS decryption / encryption 的形态规则由 domain 统一实现，
	// 与编辑层的输入校验共用同一份判定，避免两处漂移。
	if (field.Pattern == "vless-decryption" || field.Pattern == "vless-encryption") && fv.Kind() == reflect.String {
		value := fv.String()
		var err error
		if field.Pattern == "vless-decryption" {
			err = domain.ValidateVLESSDecryption(value)
		} else {
			err = domain.ValidateVLESSEncryption(value)
		}
		if err != nil {
			return Issue{
				Severity: SeverityError, Code: "field.pattern", Path: path, Source: SourceField,
				Message:    err.Error(),
				Suggestion: "填写 none，或用 xray vlessenc 生成的参数（Ctrl+N 生成）",
			}, true
		}
	}

	if fv.Kind() >= reflect.Int && fv.Kind() <= reflect.Int64 || fv.Kind() >= reflect.Uint && fv.Kind() <= reflect.Uint64 {
		if issue, ok := numericRange(field, fv, raw, path); ok {
			return issue, true
		}
	}
	return Issue{}, false
}

func rawEmptyString(raw jsonx.Value) bool {
	s, ok := raw.(*jsonx.String)
	return ok && s.Decoded == ""
}

func enumContains(values []string, value string, fold bool) bool {
	for _, candidate := range values {
		if candidate == value || fold && strings.EqualFold(candidate, value) {
			return true
		}
	}
	return false
}

func enumExpectation(field domain.FieldSpec) string {
	allowed := make([]string, 0, len(field.Enum))
	for _, value := range field.Enum {
		if !enumContains(field.RemovedEnum, value, true) {
			allowed = append(allowed, value)
		}
	}
	if len(allowed) == 0 {
		return ""
	}
	return "；允许：" + strings.Join(allowed, ", ")
}

func removedSuggestion(fieldName, value string) string {
	switch strings.ToLower(value) {
	case "h2", "http":
		return "改用 xhttp/raw；旧 HTTP transport 已移除（transport_internet.go:35-36）"
	case "h3", "quic":
		return "改用 xhttp/raw；旧 HTTP/QUIC transport 已移除（transport_internet.go:37-38）"
	case "xtls":
		return "改用 TLS 或 REALITY，并将 flow 设为 xtls-rprx-vision（transport_internet.go:131-132）"
	default:
		return "按 Xray 26.11.9 的迁移说明替换该取值"
	}
}

func numericRange(field domain.FieldSpec, fv reflect.Value, raw jsonx.Value, path string) (Issue, bool) {
	var number float64
	isUint := fv.Kind() >= reflect.Uint && fv.Kind() <= reflect.Uint64
	if isUint {
		number = float64(fv.Uint())
	} else {
		number = float64(fv.Int())
	}
	if field.Min != nil && number < *field.Min || field.Max != nil && number > *field.Max {
		return Issue{
			Severity: SeverityError, Code: "field.range", Path: path, Source: SourceField,
			Message:    fmt.Sprintf("数值 %s 超出允许范围", formatNumber(number)),
			Suggestion: rangeSuggestion(field),
		}, true
	}
	return integerLiteralRange(field, fv, raw, path)
}

// integerLiteralRange 用原始字面量复核声明的整数宽度，避免反射 SetUint 静默截断。
func integerLiteralRange(field domain.FieldSpec, fv reflect.Value, raw jsonx.Value, path string) (Issue, bool) {
	n, ok := raw.(*jsonx.Number)
	if !ok || field.Shape != domain.ShapeScalar {
		return Issue{}, false
	}
	t := fv.Type()
	if isOptionalType(t) {
		t = fv.FieldByName("value").Type()
	}
	isInt := t.Kind() >= reflect.Int && t.Kind() <= reflect.Int64
	isUint := t.Kind() >= reflect.Uint && t.Kind() <= reflect.Uint64
	if !isInt && !isUint {
		return Issue{}, false
	}
	bits := t.Bits()
	invalid := false
	detail := ""
	if isUint {
		if _, err := strconv.ParseUint(n.Raw, 10, bits); err != nil {
			invalid = true
			max := uint64(1)<<bits - 1
			detail = fmt.Sprintf("超出 %s 范围（0..%d）", t, max)
		}
	} else if _, err := strconv.ParseInt(n.Raw, 10, bits); err != nil {
		invalid = true
		detail = fmt.Sprintf("超出 %s 的有符号整数范围", t)
	}
	if !invalid {
		return Issue{}, false
	}
	return Issue{
		Severity: SeverityError, Code: "field.range", Path: path, Source: SourceField,
		Message:    fmt.Sprintf("整数 %s %s", n.Raw, detail),
		Suggestion: "改为范围内的整数；Xray 的整型字段不接受浮点或指数形式",
	}, true
}

func formatNumber(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}

func rangeSuggestion(field domain.FieldSpec) string {
	switch field.Name {
	case "port":
		return "填写 1..65535 的整数端口"
	default:
		if field.Min != nil && field.Max != nil {
			return fmt.Sprintf("填写 %s..%s 之间的数值", formatNumber(*field.Min), formatNumber(*field.Max))
		}
		return "调整数值到声明范围内"
	}
}

func conditionIssue(v reflect.Value, spec *domain.TypeSpec, base *domain.Base, field domain.FieldSpec, cur *domain.Cursor) (Issue, bool) {
	c := field.Condition
	triggered := false
	whenSpec, ok := spec.Field(c.When)
	if !ok {
		return Issue{}, false
	}
	whenValue := v.FieldByName(whenSpec.GoName)
	if !whenValue.IsValid() {
		return Issue{}, false
	}
	whenPresent := fieldPresent(base, c.When)
	for _, override := range c.UnlessPresent {
		if value, ok := rawField(*base, override); ok && !rawIsNull(value) {
			return Issue{}, false
		}
	}
	if len(c.Is) == 1 && c.Is[0] == "nil" {
		triggered = !whenPresent || rawIsNull(base.Meta[c.When].OriginalValue) || isNilValue(whenValue)
	} else if len(c.Is) == 1 && c.Is[0] == "empty" {
		triggered = !whenPresent || isEmptyContainer(whenValue)
	} else if whenPresent && len(c.Is) > 0 {
		text := valueAsString(whenValue)
		triggered = enumContains(c.Is, text, true)
	} else if whenPresent && len(c.Is) == 0 {
		triggered = true
	}
	if !triggered {
		return Issue{}, false
	}
	for _, required := range c.Require {
		if fieldPresent(base, required) {
			requiredRaw := base.Meta[required].OriginalValue
			if !rawIsNull(requiredRaw) && !rawEmptyString(requiredRaw) {
				continue
			}
		}
		return Issue{
			Severity: SeverityError, Code: "field.condition",
			Path: cur.Field(required).String(), Source: SourceField,
			Message:    fmt.Sprintf("当 %s 满足条件时必须填写 %s", c.When, required),
			Suggestion: "补齐依赖字段，或调整触发条件字段",
		}, true
	}
	for _, forbidden := range c.Forbid {
		if !fieldPresent(base, forbidden) {
			continue
		}
		return Issue{
			Severity: SeverityError, Code: "field.condition",
			Path: cur.Field(forbidden).String(), Source: SourceField,
			Message:    fmt.Sprintf("当 %s 满足条件时不能同时填写 %s", c.When, forbidden),
			Suggestion: "删除冲突字段",
		}, true
	}
	return Issue{}, false
}

func isNilValue(v reflect.Value) bool {
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		return v.IsNil()
	}
	return false
}

func isEmptyContainer(v reflect.Value) bool {
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Slice, reflect.Map, reflect.Array:
		return v.Len() == 0
	case reflect.String:
		return v.String() == ""
	case reflect.Invalid:
		return true
	default:
		return false
	}
}

func valueAsString(v reflect.Value) string {
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	if isOptionalType(v.Type()) {
		value := v.Addr().MethodByName("Value").Call(nil)[0]
		return valueAsString(value)
	}
	if v.Kind() == reflect.String {
		return v.String()
	}
	return ""
}

func isOptionalType(t reflect.Type) bool {
	return t.Kind() == reflect.Struct && strings.HasPrefix(t.Name(), "Optional[")
}

func rawIsNull(v jsonx.Value) bool {
	_, ok := v.(*jsonx.Null)
	return ok
}
