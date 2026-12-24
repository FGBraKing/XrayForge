package validation

import "context"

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

// AlignedVersion 是当前字段规则对齐的 Xray-core 版本。
const AlignedVersion = "26.12.22"
