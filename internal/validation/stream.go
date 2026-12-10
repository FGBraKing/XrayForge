package validation

import (
	"reflect"
	"strings"

	"XrayForge/internal/domain"
)

// streamRules 检查 streamSettings 中与当前 network / security 不匹配的设置。
// 规则与 TUI 共用 domain.StreamSettingActive；Xray 行为出处见
// reference 快照 infra/conf/transport_internet.go:82-152（26.11.9）。
func streamRules(cfg *domain.Config) []Issue {
	var issues []Issue
	root := &domain.Cursor{}
	for i, in := range cfg.Inbounds {
		stream, ok := in.Stream.Value()
		if !ok || stream == nil {
			continue
		}
		cur := root.Field("inbounds").Index(i).Field("streamSettings")
		issues = append(issues, checkStreamSettings(stream, cur)...)
	}
	for i, out := range cfg.Outbounds {
		stream, ok := out.Stream.Value()
		if !ok || stream == nil {
			continue
		}
		cur := root.Field("outbounds").Index(i).Field("streamSettings")
		issues = append(issues, checkStreamSettings(stream, cur)...)
	}
	return issues
}

func checkStreamSettings(stream *domain.StreamSettings, cur *domain.Cursor) []Issue {
	method, _ := stream.Method.Value()
	network, _ := stream.Network.Value()
	security, _ := stream.Security.Value()
	effective := domain.StreamEffectiveNetwork(method, network)
	networkLabel := displayStreamValue(network)
	securityLabel := displayStreamValue(security)

	var issues []Issue
	if normalizedSecurity(security) == "reality" && !domain.StreamRealityNetwork(effective) {
		issues = append(issues, Issue{
			Severity: SeverityError, Code: "semantic.reality_network",
			Path:   cur.Field("network").String(),
			Source: SourceSemantic,
			Message: "security=reality 不支持 network=" + networkLabel +
				"；Xray 只接受 raw/tcp/xhttp/splithttp/grpc",
			Suggestion: "把 network 改为 raw、xhttp 或 grpc，或把 security 改为 tls/none",
		})
	}

	value := reflect.ValueOf(stream).Elem()
	for _, field := range domain.StreamSettingsSpec.Fields() {
		if field.Shape != domain.ShapeRaw {
			continue
		}
		fv := value.FieldByName(field.GoName)
		if !fv.IsValid() || fv.Kind() != reflect.Interface || fv.IsNil() {
			continue
		}
		active, reason := domain.StreamSettingActive(field.Name, effective, security)
		if active {
			continue
		}
		issues = append(issues, Issue{
			Severity: SeverityWarning, Code: "semantic.inactive_stream_setting",
			Path:   cur.Field(field.Name).String(),
			Source: SourceSemantic,
			Message: "streamSettings." + field.Name + " 在当前 network=" + networkLabel +
				"、security=" + securityLabel + " 下不生效（" + reason + "）",
			Suggestion: "删除该设置，或把 network/security 改为与它匹配的值；原值不会自动删除",
		})
	}
	return issues
}

func normalizedSecurity(security string) string {
	security = strings.ToLower(strings.TrimSpace(security))
	if security == "" {
		return "none"
	}
	return security
}

func displayStreamValue(value string) string {
	if value == "" {
		return "未设置"
	}
	return value
}
