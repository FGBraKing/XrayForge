package domain

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// ValueShape 描述一个标量值的形态，决定编辑与校验方式。
// 声明表用同一套形态描述强类型字段与 Raw 子对象字段。
type ValueShape string

const (
	// ValueText 是自由文本：不做形态校验，只做长度与空值处理。
	ValueText ValueShape = "text"
	// ValueNumber 是 JSON 数字（可为整数或小数）。
	ValueNumber ValueShape = "number"
	// ValueBool 是 JSON 布尔。
	ValueBool ValueShape = "bool"
	// ValueInt 是 JSON 整数（不接受小数与指数形式）。
	ValueInt ValueShape = "int"
	// ValuePort 是 0..65535 的整数端口。
	ValuePort ValueShape = "port"
	// ValuePortList 是端口列表：数字、逗号分隔数字或区间。
	ValuePortList ValueShape = "port-list"
	// ValueIP 是 IPv4 或 IPv6 字面量。
	ValueIP ValueShape = "ip"
	// ValueIPv4 是点分十进制 IPv4 字面量。
	ValueIPv4 ValueShape = "ipv4"
	// ValueDomain 是域名或主机名。
	ValueDomain ValueShape = "domain"
	// ValueHex 是十六进制字符串。
	ValueHex ValueShape = "hex"
	// ValueHexList 是逗号分隔的十六进制串列表。
	ValueHexList ValueShape = "hex-list"
	// ValueDuration 是带单位的 Go duration 字符串。
	ValueDuration ValueShape = "duration"
	// ValueBase64 是 base64 字符串。
	ValueBase64 ValueShape = "base64"
	// ValueJSON 是任意合法 JSON 字面量。
	ValueJSON ValueShape = "json"
	// ValueListen 是监听地址：Xray 接受 IP 字面量、localhost 与 Unix socket 路径。
	ValueListen ValueShape = "listen"
)

// ValueRule 描述一个标量值必须满足的约束。
// 声明表只登记已核实的约束；未登记字段不参与校验。
type ValueRule struct {
	// Kind 是值的形态；空串表示不校验形态。
	Kind ValueShape
	// Enum 列出全部合法取值；为空表示取值自由。
	// 与 Pattern 同时存在时，Pattern 负责判定合法性，Enum 只作为选值屏的可选集合。
	Enum []string
	// EnumFold 表示 Xray 比较前会做大小写折叠。
	EnumFold bool
	// Min 与 Max 是数值范围；nil 表示该侧不限。
	Min *float64
	Max *float64
	// Pattern 引用命名规则，如 "xray-uuid"。
	Pattern string
}

// ValidateValue 按规则校验一个标量的文本形态。
// text 为空表示未设置：除非规则显式要求非空，否则一律通过。
// 返回的错误已带位置、原因与下一步，可直接展示给用户。
func ValidateValue(field string, rule ValueRule, text string) error {
	if text == "" {
		return nil
	}
	if len(rule.Enum) > 0 && rule.Pattern == "" {
		if !enumValueAllowed(rule, text) {
			allowed := make([]string, 0, len(rule.Enum))
			for _, value := range rule.Enum {
				allowed = append(allowed, value)
			}
			return &ValueError{
				Field:  field,
				Reason: "取值 " + text + " 不受支持",
				Next:   "改为受支持的取值：" + strings.Join(allowed, " / "),
			}
		}
	}
	if rule.Pattern != "" {
		if err := validatePattern(field, rule.Pattern, text); err != nil {
			return err
		}
	}
	switch rule.Kind {
	case ValuePort:
		n, err := strconv.ParseUint(text, 10, 16)
		if err != nil || n > 65535 {
			return &ValueError{
				Field:  field,
				Reason: "端口 " + text + " 不是 0..65535 的整数",
				Next:   "填写 1..65535 的数字端口，不要填字母或端口区间",
			}
		}
	case ValuePortList:
		// 端口列表在配置里是字符串形态（数字或逗号分隔的数字/区间）。
		if _, err := ParsePortList(newRawString(text)); err != nil {
			// ParsePortList 的错误已带字段名前缀，这里只取原因部分避免重复。
			reason := err.Error()
			if trimmed, ok := strings.CutPrefix(reason, "port: "); ok {
				reason = trimmed
			}
			return &ValueError{
				Field:  field,
				Reason: reason,
				Next:   "填写数字、逗号分隔的端口或端口区间",
			}
		}
	case ValueInt:
		if _, err := strconv.ParseInt(text, 10, 64); err != nil {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是整数",
				Next:   "填写整数；Xray 的整型字段不接受小数或指数形式",
			}
		}
	case ValueNumber:
		if _, err := strconv.ParseFloat(text, 64); err != nil {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是数字",
				Next:   "填写数字",
			}
		}
	case ValueBool:
		if _, err := strconv.ParseBool(text); err != nil {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是布尔值",
				Next:   "填写 true 或 false",
			}
		}
	case ValueIP:
		if _, err := netip.ParseAddr(text); err != nil {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是合法的 IP 地址",
				Next:   "填写 IPv4 或 IPv6 字面量，如 0.0.0.0 或 ::1",
			}
		}
	case ValueIPv4:
		addr, err := netip.ParseAddr(text)
		if err != nil || !addr.Is4() {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是点分十进制 IPv4 地址",
				Next:   "填写点分十进制 IPv4，如 0.0.0.0、127.0.0.1",
			}
		}
	case ValueDomain:
		if !validDomain(text) {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是合法的主机名",
				Next:   "填写域名或主机名，不要带协议、端口或路径",
			}
		}
	case ValueHex:
		if !isHexText(text) {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是十六进制字符串",
				Next:   "填写十六进制字符，可用冒号分隔字节",
			}
		}
	case ValueHexList:
		for _, part := range strings.Split(text, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if !isHexText(part) {
				return &ValueError{
					Field:  field,
					Reason: "值 " + text + " 含非十六进制片段 " + part,
					Next:   "每项填写十六进制字符，逗号分隔",
				}
			}
		}
	case ValueDuration:
		if _, err := ParseDuration(newRawString(text)); err != nil {
			return &ValueError{
				Field:  field,
				Reason: err.Error(),
				Next:   "填写带单位的时长字符串，如 30s、5m",
			}
		}
	case ValueBase64:
		if !isBase64Text(text) {
			return &ValueError{
				Field:  field,
				Reason: "值 " + text + " 不是合法 base64",
				Next:   "填写 base64 字符串",
			}
		}
	case ValueJSON:
		if !isJSONText(text) {
			return &ValueError{
				Field:  field,
				Reason: "值不是合法 JSON",
				Next:   "填写合法 JSON 字面量",
			}
		}
	case ValueListen:
		if !validListenAddress(text) {
			return &ValueError{
				Field:  field,
				Reason: "监听地址 " + text + " 不是合法形态",
				Next:   "填写 IP 字面量（0.0.0.0 / ::1）、localhost，或 Unix socket 路径（/run/xray.sock 或 @xray）",
			}
		}
	}
	if rule.Min != nil || rule.Max != nil {
		n, err := strconv.ParseFloat(text, 64)
		if err == nil {
			if rule.Min != nil && n < *rule.Min {
				return &ValueError{
					Field:  field,
					Reason: fmt.Sprintf("数值 %s 小于允许下限 %s", text, formatRuleNumber(*rule.Min)),
					Next:   "调整数值到允许范围内",
				}
			}
			if rule.Max != nil && n > *rule.Max {
				return &ValueError{
					Field:  field,
					Reason: fmt.Sprintf("数值 %s 大于允许上限 %s", text, formatRuleNumber(*rule.Max)),
					Next:   "调整数值到允许范围内",
				}
			}
		}
	}
	return nil
}

// enumValueAllowed 判断取值是否在枚举内；空串在枚举包含空串时合法。
func enumValueAllowed(rule ValueRule, value string) bool {
	for _, candidate := range rule.Enum {
		if candidate == value {
			return true
		}
		if rule.EnumFold && strings.EqualFold(candidate, value) {
			return true
		}
	}
	return false
}

// validatePattern 执行命名规则；未登记的规则名不报错（保持未知规则放行）。
func validatePattern(field, pattern, text string) error {
	switch pattern {
	case "xray-uuid":
		if !ValidXrayUUID(text) {
			return &ValueError{
				Field:  field,
				Reason: "不是有效的 Xray UUID：" + text,
				Next:   "填写 32/36 位十六进制 UUID，或 1~30 字符的派生标识",
			}
		}
	case "vless-decryption":
		if err := ValidateVLESSDecryption(text); err != nil {
			return &ValueError{Field: field, Reason: err.Error(), Next: "填写 none 或 xray vlessenc 生成的解密参数"}
		}
	case "vless-encryption":
		if err := ValidateVLESSEncryption(text); err != nil {
			return &ValueError{Field: field, Reason: err.Error(), Next: "填写 none 或 xray vlessenc 生成的加密参数"}
		}
	}
	return nil
}

// validListenAddress 判定监听地址形态。
// 事实出处：infra/conf/xray.go:136-151（26.11.9）。
// Xray 接受三类：IP 字面量、域名 localhost、Unix socket 路径（绝对路径或 @ 开头）。
// 其他域名会在 Build 阶段报 "unable to listen on domain address"。
func validListenAddress(text string) bool {
	if text == "" {
		return false
	}
	if strings.HasPrefix(text, "@") {
		return len(text) > 1
	}
	if strings.HasPrefix(text, "/") {
		return true
	}
	if text == "localhost" {
		return true
	}
	_, err := netip.ParseAddr(text)
	return err == nil
}

// validDomain 判定主机名形态：允许字母、数字、点与连字符，不允许协议、端口与路径。
func validDomain(text string) bool {
	if text == "" || len(text) > 253 {
		return false
	}
	if strings.ContainsAny(text, " \t/:?#@") {
		return false
	}
	for _, label := range strings.Split(text, ".") {
		if label == "" || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			switch {
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			case c == '-':
			default:
				return false
			}
		}
	}
	return true
}

// isHexText 判定十六进制字符串；允许冒号分隔字节。
func isHexText(text string) bool {
	if text == "" {
		return false
	}
	for _, part := range strings.Split(text, ":") {
		if part == "" {
			return false
		}
		for i := 0; i < len(part); i++ {
			c := part[i]
			switch {
			case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
			default:
				return false
			}
		}
	}
	return true
}

// isBase64Text 判定标准 base64 形态（含填充）。
func isBase64Text(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '+', c == '/':
		case c == '=':
			// 填充只能出现在末尾。
			if i < len(text)-2 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// isJSONText 判定文本是否为合法 JSON 字面量。
func isJSONText(text string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false
	}
	switch trimmed[0] {
	case '{', '[', '"', 't', 'f', 'n', '-':
	default:
		return false
	}
	return jsonParseOK(trimmed)
}

// formatRuleNumber 格式化规则中的数值边界。
func formatRuleNumber(n float64) string {
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// RuleNumber 返回指向数值的指针，供声明表登记 Min / Max。
func RuleNumber(n float64) *float64 {
	v := n
	return &v
}

// ExclusiveConflict 描述一对互斥键的冲突。
type ExclusiveConflict struct {
	// Current 是当前要写入的键名。
	Current string
	// Other 是与之互斥、且已经存在的键名。
	Other string
}

// FindFieldExclusive 在同层字段声明中查找与 name 互斥且已存在的键。
// 互斥关系是双向的：任一方声明即生效，因此同时检查「谁声明了 name」
// 与「name 声明了谁」两个方向。
func FindFieldExclusive(spec *TypeSpec, name string, present map[string]bool) (string, bool) {
	if spec == nil {
		return "", false
	}
	for _, field := range spec.Fields() {
		if field.Name == name {
			for _, other := range field.Exclusive {
				if present[other] {
					return other, true
				}
			}
			continue
		}
		for _, other := range field.Exclusive {
			if other == name && present[field.Name] {
				return field.Name, true
			}
		}
	}
	return "", false
}

// FindRawExclusive 在 Raw 子对象声明中查找与 key 互斥且已存在的键。
func FindRawExclusive(spec RawObjectSpec, key string, present map[string]bool) (string, bool) {
	for _, field := range spec.Fields {
		if field.Name == key {
			for _, other := range field.Exclusive {
				if present[other] {
					return other, true
				}
			}
			continue
		}
		for _, other := range field.Exclusive {
			if other == key && present[field.Name] {
				return field.Name, true
			}
		}
	}
	return "", false
}
