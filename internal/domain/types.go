package domain

import (
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"XrayForge/internal/jsonx"
)

// ValueKind 是通用值类型的合法形态（保留给后续的形态分派）。
type ValueKind uint8

const (
	KindString ValueKind = iota
	KindNumber
	KindArray
)

// PortList 保存原始 JSON 值与解析后的端口区间视图。
// 合法形态：整数、"80"、"80-90"、逗号分隔的上述项；不接受 JSON 数组（common.go:246-278）。
type PortList struct {
	Raw    jsonx.Value
	Ranges []PortRange
}

type PortRange struct {
	From int
	To   int
}

// ParsePortList 按 Xray PortList 的实际行为解析（common.go:246-278）：
// 数字原样接受（包括 0 与 >65535，不做范围检查）；字符串逐项调用 PortFromString，
// 要求 0..65535；区间不要求 From<=To（运行时按范围匹配，反序等价空区间）。
// "env:" 前缀由 Xray 从环境变量取值，本工具不展开，交给原生校验。
func ParsePortList(v jsonx.Value) (PortList, error) {
	p := PortList{Raw: v}
	switch x := v.(type) {
	case *jsonx.Number:
		n, err := strconv.ParseUint(x.Raw, 10, 32)
		if err != nil {
			return p, &ValueError{Field: "port", Reason: "端口必须是 uint32 范围内的整数：" + x.Raw}
		}
		p.Ranges = append(p.Ranges, PortRange{From: int(n), To: int(n)})
	case *jsonx.String:
		for _, part := range strings.Split(x.Decoded, ",") {
			part = strings.TrimSpace(part)
			if part == "" || strings.HasPrefix(part, "env:") {
				continue
			}
			if strings.Contains(part, "-") {
				bounds := strings.SplitN(part, "-", 2)
				from, err1 := parsePortNumber(strings.TrimSpace(bounds[0]))
				to, err2 := parsePortNumber(strings.TrimSpace(bounds[1]))
				if err1 != nil || err2 != nil {
					return p, &ValueError{Field: "port", Reason: "无效端口区间 " + part}
				}
				p.Ranges = append(p.Ranges, PortRange{From: from, To: to})
				continue
			}
			n, err := parsePortNumber(part)
			if err != nil {
				return p, err
			}
			p.Ranges = append(p.Ranges, PortRange{From: n, To: n})
		}
	default:
		return p, &ValueError{Field: "port", Reason: "应为端口数字或逗号分隔的端口/区间字符串，不接受数组"}
	}
	return p, nil
}

func parsePortNumber(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 65535 {
		return 0, &ValueError{Field: "port", Reason: "字符串形式的端口必须是 0..65535 的整数：" + s}
	}
	return n, nil
}

// StringList 接受字符串数组或逗号分隔字符串；Raw 保留原始形态。
type StringList struct {
	Raw    jsonx.Value
	Values []string
}

func ParseStringList(v jsonx.Value) (StringList, error) {
	l := StringList{Raw: v}
	switch x := v.(type) {
	case *jsonx.String:
		l.Values = strings.Split(x.Decoded, ",")
	case *jsonx.Array:
		for _, item := range x.Items {
			s, ok := item.(*jsonx.String)
			if !ok {
				return l, &ValueError{Field: "stringList", Reason: "数组元素必须是字符串"}
			}
			l.Values = append(l.Values, s.Decoded)
		}
	default:
		return l, &ValueError{Field: "stringList", Reason: "应为字符串或字符串数组"}
	}
	return l, nil
}

// NetworkList 与 StringList 形态相同，元素仅允许 tcp/udp/unix（大小写不敏感）。
type NetworkList struct {
	Raw      jsonx.Value
	Networks []string
}

func ParseNetworkList(v jsonx.Value) (NetworkList, error) {
	l := NetworkList{Raw: v}
	parsed, err := ParseStringList(v)
	if err != nil {
		return l, err
	}
	for _, value := range parsed.Values {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "tcp", "udp", "unix":
			l.Networks = append(l.Networks, strings.ToLower(strings.TrimSpace(value)))
		default:
			return l, &ValueError{Field: "network", Reason: "未知网络 " + value}
		}
	}
	return l, nil
}

// Duration 只接受 Go duration 字符串（duration.go:17-34）。
type Duration struct {
	Raw jsonx.Value
	D   time.Duration
}

func ParseDuration(v jsonx.Value) (Duration, error) {
	d := Duration{Raw: v}
	s, ok := v.(*jsonx.String)
	if !ok {
		return d, &ValueError{Field: "duration", Reason: "应为带单位的时长字符串，如 30s"}
	}
	parsed, err := time.ParseDuration(s.Decoded)
	if err != nil {
		return d, &ValueError{Field: "duration", Reason: err.Error()}
	}
	d.D = parsed
	return d, nil
}

// Address 只接受字符串；不提前对 IP/域名/Unix socket 做形态假设。
type Address struct {
	Raw     jsonx.Value
	Address string
}

func ParseAddress(v jsonx.Value) (Address, error) {
	a := Address{Raw: v}
	s, ok := v.(*jsonx.String)
	if !ok {
		return a, &ValueError{Field: "address", Reason: "地址必须是字符串"}
	}
	a.Address = s.Decoded
	return a, nil
}

// ValidXrayUUID 复刻 common/uuid.ParseString 的宽松行为：
// 1..31 字符会按任意字符串派生 UUID；32..36 字符按 8-4-4-4-12 的十六进制组解析；
// 空串与超过 36 字符（且 >30）会被拒绝。不要把它误写成严格 RFC 4122 校验。
func ValidXrayUUID(s string) bool {
	l := len(s)
	if l < 32 || l > 36 {
		return l != 0 && l <= 30
	}
	text := []byte(s)
	for _, size := range []int{8, 4, 4, 4, 12} {
		if len(text) > 0 && text[0] == '-' {
			text = text[1:]
		}
		if len(text) < size {
			return false
		}
		dst := make([]byte, size/2)
		if _, err := hex.Decode(dst, text[:size]); err != nil {
			return false
		}
		text = text[size:]
	}
	return true
}

// AsRawValue 把反射得到的接口值转为 jsonx.Value；集中此断言，避免 TUI 依赖 jsonx。
func AsRawValue(v any) (jsonx.Value, bool) {
	value, ok := v.(jsonx.Value)
	return value, ok
}

// RawText 返回 Raw 字符串值的显示文本。
func RawText(v jsonx.Value) (string, bool) {
	if s, ok := v.(*jsonx.String); ok {
		return s.Decoded, true
	}
	return "", false
}

// RawJSON 返回任意 Raw 值的只读 JSON 文本。
func RawJSON(v jsonx.Value) string {
	if v == nil {
		return ""
	}
	return string(jsonx.Stringify(v))
}

// NewRawString 构造可写回的字符串 Raw。
func NewRawString(value string) jsonx.Value { return &jsonx.String{Decoded: value} }

// NewRawNumber 构造可写回的数字 Raw；raw 保留原始字面量。
func NewRawNumber(raw string) jsonx.Value { return &jsonx.Number{Raw: raw} }

// newRawString 构造内部校验用的字符串 Raw。
func newRawString(value string) jsonx.Value { return NewRawString(value) }

// newRawNumber 构造内部校验用的数字 Raw。
func newRawNumber(raw string) jsonx.Value { return NewRawNumber(raw) }

// jsonParseOK 判定文本能否解析为 JSON 值树。
func jsonParseOK(text string) bool {
	_, err := jsonx.Parse([]byte(text))
	return err == nil
}

type ValueError struct {
	Field  string
	Reason string
	// Next 是面向用户的下一步建议；为空表示不额外提示。
	Next string
}

func (e *ValueError) Error() string {
	if e.Next == "" {
		return e.Field + ": " + e.Reason
	}
	return e.Field + ": " + e.Reason + "；" + e.Next
}
