package validation

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

type Engine struct{}

func NewEngine() *Engine { return &Engine{} }

// Validate 依次执行结构、字段、语义、引用、版本与可选的原生校验。
func (e *Engine) Validate(ctx context.Context, cfg *domain.Config, opts Options) []Issue {
	var issues []Issue
	issues = append(issues, structural(cfg)...)
	issues = append(issues, fieldRules(cfg)...)
	issues = append(issues, semanticRules(cfg)...)
	issues = append(issues, referenceRules(cfg)...)
	if opts.DetectedVersion != "" && opts.DetectedVersion != AlignedVersion {
		issues = append(issues, Issue{
			Severity: SeverityInfo, Code: "version.binary_mismatch", Path: "$", Source: SourceVersion,
			Message: "本工具的字段规则按 " + AlignedVersion + " 整理，当前二进制为 " + opts.DetectedVersion,
		})
	}
	if opts.Native != nil && !opts.SkipNative && len(opts.NativeText) > 0 && !hasStructuralError(issues) {
		result := opts.Native.Check(ctx, opts.NativeText)
		issues = append(issues, nativeIssue(cfg, result)...)
	}
	applyDowngrade(issues, opts.DetectedVersion)
	sortIssues(issues)
	return issues
}

// ValidateLocal 只跑前四级，供表单实时校验。
func (e *Engine) ValidateLocal(cfg *domain.Config) []Issue {
	return e.Validate(context.Background(), cfg, Options{SkipNative: true})
}

func structural(cfg *domain.Config) []Issue {
	var issues []Issue
	root := &domain.Cursor{}
	for _, raw := range cfg.Extra {
		if is, ok := duplicateIssue(raw, "$."+raw.Key); ok {
			issues = append(issues, is)
		}
		switch raw.Key {
		case "transport":
			if nonEmptyObject(raw.Value) {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "structure.removed_section", Path: "$.transport",
					Source: SourceStructural, Message: "Xray 已移除 transport 段，当前配置会导致启动失败",
					Suggestion: "将传输设置迁入各入站/出站的 streamSettings",
				})
			}
		case "reverse":
			if _, isNull := raw.Value.(*jsonx.Null); !isNull {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "structure.removed_section", Path: "$.reverse",
					Source: SourceStructural, Message: "Xray 已移除 reverse 段，当前配置会导致启动失败",
					Suggestion: "改用 VLESS Reverse Proxy 配置",
				})
			}
		}
		if raw.Invalid {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "structure.type_mismatch", Path: "$." + raw.Key,
				Source: SourceStructural, Message: "字段类型与声明不符，原值已保留",
				Suggestion: "检查该字段的 JSON 结构",
			})
		}
	}
	for i, in := range cfg.Inbounds {
		cur := root.Field("inbounds").Index(i)
		if in.Protocol == "" {
			issues = append(issues, Issue{Severity: SeverityError, Code: "field.required", Path: cur.Field("protocol").String(), Source: SourceStructural, Message: "缺少 protocol"})
		} else if !domain.ProtocolExists(domain.ProtocolInbound, in.Protocol) {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "structure.unknown_protocol", Path: cur.Field("protocol").String(),
				Source: SourceStructural, Message: "未知入站协议 " + in.Protocol,
				Suggestion: "改为受支持的协议名，或删除该条目",
			})
		}
		for _, raw := range in.Extra {
			if is, ok := duplicateIssue(raw, cur.Field(raw.Key).String()); ok {
				issues = append(issues, is)
			}
			if raw.Invalid {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "structure.type_mismatch", Path: cur.Field(raw.Key).String(),
					Source: SourceStructural, Message: "字段类型与声明不符，原值已保留",
				})
			}
		}
		if in.Protocol != "tun" {
			listen, hasListen := in.Listen.Value()
			isUnixSocket := hasListen && (strings.HasPrefix(listen, "/") || strings.HasPrefix(listen, "@"))
			if !isUnixSocket && !in.Port.IsSet() {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "structure.inbound_port_required",
					Path: cur.Field("port").String(), Source: SourceStructural,
					Message:    "监听 IP 或 AnyIP 的入站必须设置 port",
					Suggestion: "填写端口；若监听 Unix domain socket 则使用绝对路径或 @ 开头的抽象地址",
				})
			}
		}
		if in.Settings != nil && in.Settings.VLESS != nil {
			for _, raw := range in.Settings.VLESS.Extra {
				path := cur.Field("settings").Field(raw.Key).String()
				if is, ok := duplicateIssue(raw, path); ok {
					issues = append(issues, is)
				}
				if raw.Invalid {
					issues = append(issues, Issue{
						Severity: SeverityError, Code: "structure.type_mismatch",
						Path: cur.Field("settings").Field(raw.Key).String(), Source: SourceStructural,
						Message: "字段类型与声明不符，原值已保留",
					})
				}
			}
		}
	}
	for i, out := range cfg.Outbounds {
		cur := root.Field("outbounds").Index(i)
		if out.Protocol == "" {
			issues = append(issues, Issue{Severity: SeverityError, Code: "field.required", Path: cur.Field("protocol").String(), Source: SourceStructural, Message: "缺少 protocol"})
		} else if !domain.ProtocolExists(domain.ProtocolOutbound, out.Protocol) {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "structure.unknown_protocol", Path: cur.Field("protocol").String(),
				Source: SourceStructural, Message: "未知出站协议 " + out.Protocol,
				Suggestion: "改为受支持的协议名，或删除该条目",
			})
		}
	}
	return issues
}

func duplicateIssue(raw domain.RawField, path string) (Issue, bool) {
	if !raw.Duplicate && !raw.DuplicateCI {
		return Issue{}, false
	}
	code := "structure.duplicate_key"
	message := "对象内出现重复键，绑定使用首次出现的值，全部原值均已保留"
	if raw.DuplicateCI {
		code = "structure.duplicate_key_ci"
		message = "对象内出现仅大小写不同的键，Xray 可能只读取其中一个"
	}
	return Issue{
		Severity: SeverityWarning, Code: code, Path: path,
		Source: SourceStructural, Message: message,
	}, true
}

func fieldRules(cfg *domain.Config) []Issue {
	var issues []Issue
	root := &domain.Cursor{}
	for i, in := range cfg.Inbounds {
		if in.Protocol == "" {
			continue
		}
		cur := root.Field("inbounds").Index(i)
		if in.Settings == nil && domain.KnownInboundProtocol(in.Protocol) {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.required",
				Path: cur.Field("settings").String(), Source: SourceField,
				Message: "缺少 settings", Suggestion: "填写协议设置；不需要时写入空对象 {}",
			})
		}
		if in.Settings != nil && in.Settings.VLESS != nil {
			dec, set := in.Settings.VLESS.Decryption.Value()
			if !set || dec == "" {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "field.required",
					Path: cur.Field("settings").Field("decryption").String(), Source: SourceField,
					Message: "VLESS 入站需要显式填写 decryption", Suggestion: "通常填写 none",
				})
			}
		}
	}
	return issues
}

func semanticRules(cfg *domain.Config) []Issue {
	var issues []Issue
	root := &domain.Cursor{}
	seen := map[string]int{}
	for i, in := range cfg.Inbounds {
		tag, _ := in.Tag.Value()
		if tag == "" {
			continue
		}
		if first, ok := seen["in:"+tag]; ok {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "semantic.duplicate_tag",
				Path: root.Field("inbounds").Index(i).Field("tag").String(), Source: SourceSemantic,
				Message: "入站标签 " + tag + " 与 inbounds[" + strconv.Itoa(first) + "] 重复",
			})
		} else {
			seen["in:"+tag] = i
		}
	}
	seen = map[string]int{}
	for i, out := range cfg.Outbounds {
		tag, _ := out.Tag.Value()
		if tag == "" {
			continue
		}
		if first, ok := seen["out:"+tag]; ok {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "semantic.duplicate_tag",
				Path: root.Field("outbounds").Index(i).Field("tag").String(), Source: SourceSemantic,
				Message: "出站标签 " + tag + " 与 outbounds[" + strconv.Itoa(first) + "] 重复",
			})
		} else {
			seen["out:"+tag] = i
		}
	}
	return issues
}

func referenceRules(cfg *domain.Config) []Issue {
	var issues []Issue
	inboundTags := tagSet(cfg.InboundTags())
	outboundTags := tagSet(cfg.OutboundTags())
	if cfg.Routing != nil {
		collectRoutingRefs(cfg.Routing.Rules, inboundTags, outboundTags, &issues)
	}
	return issues
}

func collectRoutingRefs(value jsonx.Value, inboundTags, outboundTags map[string]bool, issues *[]Issue) {
	arr, ok := value.(*jsonx.Array)
	if !ok {
		return
	}
	for i, item := range arr.Items {
		rule, ok := item.(*jsonx.Object)
		if !ok {
			continue
		}
		for _, tag := range stringArrayField(rule, "inboundTag") {
			if _, exists := inboundTags[tag]; !exists {
				*issues = append(*issues, referenceIssue("reference.unknown_inbound_tag", i, "inboundTag", tag))
			}
		}
		for _, tag := range stringArrayField(rule, "outboundTag") {
			if _, exists := outboundTags[tag]; !exists {
				*issues = append(*issues, referenceIssue("reference.unknown_outbound_tag", i, "outboundTag", tag))
			}
		}
	}
}

func referenceIssue(code string, ruleIndex int, field, tag string) Issue {
	path := (&domain.Cursor{}).Field("routing").Field("rules").Index(ruleIndex).Field(field).String()
	return Issue{
		Severity: SeverityError, Code: code,
		Path:   path,
		Source: SourceReference, Message: "引用的标签不存在：" + tag,
		Suggestion: "检查标签拼写，或先创建对应标签的入站/出站",
	}
}

func tagSet(tags []string) map[string]bool {
	m := make(map[string]bool, len(tags))
	for _, tag := range tags {
		m[tag] = true
	}
	return m
}

func objectValue(obj *jsonx.Object, key string) jsonx.Value {
	for _, k := range obj.Keys {
		if strings.EqualFold(k.Name, key) {
			return k.Value
		}
	}
	return nil
}

func stringArrayField(obj *jsonx.Object, key string) []string {
	v := objectValue(obj, key)
	switch x := v.(type) {
	case *jsonx.String:
		return []string{x.Decoded}
	case *jsonx.Array:
		var out []string
		for _, item := range x.Items {
			if s, ok := item.(*jsonx.String); ok {
				out = append(out, s.Decoded)
			}
		}
		return out
	default:
		return nil
	}
}

func nativeIssue(cfg *domain.Config, result NativeResult) []Issue {
	if result.OK {
		return nil
	}
	code := result.Code
	severity := SeverityError
	suggestion := "根据 Xray 输出修正配置"
	switch code {
	case "xray.env_missing":
		severity = SeverityWarning
		suggestion = "这是本机缺少资产或证书文件，不是配置错误；可在设置中指定资产目录"
	case "xray.unavailable":
		suggestion = "在设置中配置有效的 Xray 可执行文件路径"
	case "xray.timeout":
		suggestion = "检查 Xray 是否卡住，或增大校验超时"
	case "xray.unknown_result":
		severity = SeverityWarning
	}
	message := redact(cfg, result.Message)
	if strings.TrimSpace(message) == "" {
		message = "原生校验未通过（退出码 " + strconv.Itoa(result.ExitCode) + "）"
	}
	return []Issue{{
		Severity: severity, Code: code, Path: "$", Source: SourceXray,
		Message: message, Suggestion: suggestion,
	}}
}

func applyDowngrade(issues []Issue, version string) {
	if version == "" || version == AlignedVersion {
		return
	}
	for i := range issues {
		if (issues[i].Source == SourceField || issues[i].Source == SourceSemantic) && issues[i].Severity == SeverityError {
			issues[i].Severity = SeverityWarning
			issues[i].Downgraded = true
		}
	}
}

func hasStructuralError(issues []Issue) bool {
	for _, is := range issues {
		if is.Source == SourceStructural && is.Severity == SeverityError {
			return true
		}
	}
	return false
}

func sortIssues(issues []Issue) {
	rank := func(s Severity) int { return int(s) }
	sort.SliceStable(issues, func(i, j int) bool {
		if rank(issues[i].Severity) != rank(issues[j].Severity) {
			return rank(issues[i].Severity) < rank(issues[j].Severity)
		}
		return issues[i].Path < issues[j].Path
	})
}

func nonEmptyObject(v jsonx.Value) bool {
	o, ok := v.(*jsonx.Object)
	return ok && len(o.Keys) > 0
}
