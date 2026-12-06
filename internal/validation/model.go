package validation

import (
	"context"
	"strings"
)

type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityInfo
)

func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	default:
		return "info"
	}
}

type Source int

const (
	SourceStructural Source = iota
	SourceField
	SourceSemantic
	SourceReference
	SourceVersion
	SourceXray
)

func (s Source) String() string {
	return []string{"structural", "field", "semantic", "reference", "version", "xray"}[s]
}

type Issue struct {
	Severity   Severity
	Code       string
	Path       string
	Message    string
	Suggestion string
	Source     Source
	Downgraded bool
}

type NativeResult struct {
	OK       bool
	Code     string
	Message  string
	ExitCode int
}

// NativeChecker 由 xray.Runner 实现，validation 不依赖 xray 包。
type NativeChecker interface {
	Check(ctx context.Context, text []byte) NativeResult
}

type Options struct {
	Native          NativeChecker
	NativeText      []byte
	DetectedVersion string
	// SkipNative 为 true 时不执行第六级；表单实时校验使用。
	SkipNative bool
}

// AlignedVersion 是首版字段规则对应的 Xray-core 版本。
const AlignedVersion = "26.11.9"

// Cursor 由遍历过程维护，生成 "inbounds[0].settings" 形式的路径。
type Cursor struct {
	parts []string
}

func (c *Cursor) Field(name string) *Cursor {
	next := &Cursor{parts: append([]string(nil), c.parts...)}
	next.parts = append(next.parts, name)
	return next
}

func (c *Cursor) Index(i int) *Cursor {
	next := &Cursor{parts: append([]string(nil), c.parts...)}
	next.parts = append(next.parts, "["+itoa(i)+"]")
	return next
}

func (c *Cursor) String() string {
	if len(c.parts) == 0 {
		return "$"
	}
	var b strings.Builder
	b.WriteByte('$')
	for _, p := range c.parts {
		if strings.HasPrefix(p, "[") {
			b.WriteString(p)
			continue
		}
		b.WriteByte('.')
		b.WriteString(p)
	}
	return b.String()
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}
