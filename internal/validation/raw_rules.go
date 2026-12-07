package validation

import (
	"net/netip"
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

// rawShapeRules 校验声明为 Raw、但已有明确通用值类型规则的字段。
func rawShapeRules(cfg *domain.Config) []Issue {
	var issues []Issue
	for i, in := range cfg.Inbounds {
		cur := (&domain.Cursor{}).Field("inbounds").Index(i)
		if port, ok := in.Port.Value(); ok && port != nil {
			if _, err := domain.ParsePortList(port); err != nil {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "field.pattern", Path: cur.Field("port").String(),
					Source: SourceField, Message: err.Error(), Suggestion: "填写数字、逗号分隔的端口或端口区间；字符串形式必须在 0..65535 内",
				})
			}
		}
		if in.Settings != nil && in.Settings.Dokodemo != nil {
			settings := in.Settings.Dokodemo
			addressPath := cur.Field("settings").Field("address").String()
			if address, ok := rawField(settings.Base, "address"); ok {
				issues = appendAddressValueIssue(issues, address, addressPath)
			}
			issues = appendAddressIssue(issues, settings.RewriteAddress, cur.Field("settings").Field("rewriteAddress").String())
		}
		if in.Settings != nil && in.Settings.Socks != nil {
			issues = appendAddressIssue(issues, in.Settings.Socks.Host, cur.Field("settings").Field("ip").String())
		}
		if in.Settings != nil && in.Settings.Shadowsocks != nil {
			settings := in.Settings.Shadowsocks
			if network, ok := rawField(settings.Base, "network"); ok {
				if _, err := domain.ParseNetworkList(network); err != nil {
					issues = append(issues, Issue{
						Severity: SeverityError, Code: "field.enum", Path: cur.Field("settings").Field("network").String(),
						Source: SourceField, Message: err.Error(), Suggestion: "network 接受 tcp、udp、unix 或其逗号分隔组合",
					})
				}
			}
		}
		if stream, ok := optionalPointer(in.Stream); ok {
			issues = appendAddressIssue(issues, stream.Address, cur.Field("streamSettings").Field("address").String())
		}
		if sniffing, ok := optionalPointer(in.Sniffing); ok {
			if values, ok := rawField(sniffing.Base, "destOverride"); ok {
				issues = appendStringEnumIssues(issues, values, cur.Field("sniffing").Field("destOverride"),
					[]string{"http", "tls", "https", "ssl", "quic", "fakedns", "fakedns+others"})
			}
		}
	}
	for i, out := range cfg.Outbounds {
		cur := (&domain.Cursor{}).Field("outbounds").Index(i)
		if stream, ok := optionalPointer(out.Stream); ok {
			issues = appendAddressIssue(issues, stream.Address, cur.Field("streamSettings").Field("address").String())
		}
		if out.Settings == nil {
			continue
		}
		var address domain.Optional[jsonx.Value]
		switch {
		case out.Settings.Socks != nil:
			address = out.Settings.Socks.Address
		case out.Settings.HTTP != nil:
			address = out.Settings.HTTP.Address
		case out.Settings.Trojan != nil:
			address = out.Settings.Trojan.Address
		case out.Settings.VLESS != nil:
			address = out.Settings.VLESS.Address
		case out.Settings.VMess != nil:
			address = out.Settings.VMess.Address
		case out.Settings.Shadowsocks != nil:
			address = out.Settings.Shadowsocks.Address
		default:
			continue
		}
		issues = appendAddressIssue(issues, address, cur.Field("settings").Field("address").String())
	}
	if cfg.DNS != nil {
		if ip, ok := cfg.DNS.ClientIP.Value(); ok && ip != nil {
			issues = appendIPIssue(issues, ip, "$.dns.clientIp")
		}
		issues = appendDNSServerIssues(issues, cfg.DNS.Servers)
	}
	return issues
}

func appendDNSServerIssues(issues []Issue, servers jsonx.Value) []Issue {
	arr, ok := servers.(*jsonx.Array)
	if !ok {
		return issues
	}
	root := (&domain.Cursor{}).Field("dns").Field("servers")
	for i, item := range arr.Items {
		path := root.Index(i)
		switch x := item.(type) {
		case *jsonx.String:
			if x.Decoded == "" {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "field.required", Path: path.String(), Source: SourceField,
					Message: "DNS server 地址不能为空", Suggestion: "填写 IP、域名、DoH/DoT 地址，或改为 server 对象",
				})
			}
		case *jsonx.Object:
			address, exists := objectValueOK(x, "address")
			if !exists || rawIsNull(address) || jsonString(address) == "" {
				issues = append(issues, Issue{
					Severity: SeverityError, Code: "field.required", Path: path.Field("address").String(), Source: SourceField,
					Message: "DNS server 缺少 address（dns.go:87-90）", Suggestion: "填写 DNS 地址；简单字符串形式可直接写在 servers 数组中",
				})
			}
			if clientIP, ok := objectValueOK(x, "clientIp"); ok && !rawIsNull(clientIP) {
				issues = appendIPIssue(issues, clientIP, path.Field("clientIp").String())
			}
			if strategy, ok := objectValueOK(x, "queryStrategy"); ok {
				value := jsonString(strategy)
				if value != "" && !enumContains(domain.DNSQueryStrategies(), value, true) {
					issues = append(issues, Issue{
						Severity: SeverityWarning, Code: "field.enum_fallback", Path: path.Field("queryStrategy").String(), Source: SourceField,
						Message: "未知 queryStrategy " + value + "，Xray 会回退 UseIP",
					})
				}
			}
		}
	}
	return issues
}

func appendStringEnumIssues(issues []Issue, v jsonx.Value, cur *domain.Cursor, allowed []string) []Issue {
	values, err := domain.ParseStringList(v)
	if err != nil {
		return append(issues, Issue{
			Severity: SeverityError, Code: "field.type_mismatch", Path: cur.String(), Source: SourceField,
			Message: err.Error(),
		})
	}
	for i, value := range values.Values {
		if !enumContains(allowed, value, true) {
			path := cur.String()
			if arr, ok := v.(*jsonx.Array); ok {
				_ = arr
				path = cur.Index(i).String()
			}
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.enum", Path: path, Source: SourceField,
				Message: "未知取值 " + value, Suggestion: "允许：" + strings.Join(allowed, ", "),
			})
		}
	}
	return issues
}

func rawField(base domain.Base, name string) (jsonx.Value, bool) {
	meta, ok := base.Meta[name]
	return meta.OriginalValue, ok && meta.OriginalValue != nil
}

func appendAddressIssue(issues []Issue, opt domain.Optional[jsonx.Value], path string) []Issue {
	v, ok := opt.Value()
	if !ok || v == nil {
		return issues
	}
	return appendAddressValueIssue(issues, v, path)
}

func appendAddressValueIssue(issues []Issue, v jsonx.Value, path string) []Issue {
	if _, err := domain.ParseAddress(v); err != nil {
		issues = append(issues, Issue{
			Severity: SeverityError, Code: "field.type_mismatch", Path: path, Source: SourceField,
			Message: err.Error(), Suggestion: "地址必须是字符串",
		})
	}
	return issues
}

func appendIPIssue(issues []Issue, v jsonx.Value, path string) []Issue {
	s, ok := v.(*jsonx.String)
	if !ok {
		return append(issues, Issue{
			Severity: SeverityError, Code: "field.type_mismatch", Path: path, Source: SourceField,
			Message: "clientIp 必须是 IP 字符串",
		})
	}
	value := s.Decoded
	if strings.HasPrefix(value, "env:") {
		return issues // 由原生校验在解析环境变量后判定
	}
	if _, err := netip.ParseAddr(value); err != nil {
		return append(issues, Issue{
			Severity: SeverityError, Code: "field.pattern", Path: path, Source: SourceField,
			Message: "clientIp 不是合法 IP：" + value, Suggestion: "填写 IPv4 或 IPv6 字面量",
		})
	}
	return issues
}

// nestedIdentityRules 检查已展开的 users/clients 中已核实的身份字段。
// clients 非 nil 时覆盖 users（vless.go:47-49、vmess.go:73-75）。
func nestedIdentityRules(cfg *domain.Config) []Issue {
	var issues []Issue
	root := &domain.Cursor{}
	for i, in := range cfg.Inbounds {
		cur := root.Field("inbounds").Index(i).Field("settings")
		if in.Settings == nil {
			continue
		}
		switch {
		case in.Settings.VLESS != nil:
			field, ids := "users", vlessUserIDs(in.Settings.VLESS.Users)
			if in.Settings.VLESS.Clients != nil {
				field, ids = "clients", vlessUserIDs(in.Settings.VLESS.Clients)
			}
			issues = appendTypedUserIDIssues(issues, ids, cur, field, "VLESS")
		case in.Settings.VMess != nil:
			field, ids := "users", vmessUserIDs(in.Settings.VMess.Users)
			if in.Settings.VMess.Clients != nil {
				field, ids = "clients", vmessUserIDs(in.Settings.VMess.Clients)
			}
			issues = appendTypedUserIDIssues(issues, ids, cur, field, "VMess")
		}
	}
	return issues
}

func vlessUserIDs(users []*domain.VLESSUser) []string {
	ids := make([]string, 0, len(users))
	for _, user := range users {
		if user == nil {
			ids = append(ids, "")
			continue
		}
		ids = append(ids, user.ID)
	}
	return ids
}

func vmessUserIDs(users []*domain.VMessUser) []string {
	ids := make([]string, 0, len(users))
	for _, user := range users {
		if user == nil {
			ids = append(ids, "")
			continue
		}
		ids = append(ids, user.ID)
	}
	return ids
}

func appendTypedUserIDIssues(issues []Issue, ids []string, cur *domain.Cursor, field, protocol string) []Issue {
	for i, id := range ids {
		path := cur.Field(field).Index(i).Field("id").String()
		if id == "" {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.required", Path: path, Source: SourceField,
				Message: protocol + " 用户缺少 id", Suggestion: "填写客户端 UUID 或 Xray 支持的派生标识",
			})
			continue
		}
		if !domain.ValidXrayUUID(id) {
			issues = append(issues, Issue{
				Severity: SeverityError, Code: "field.pattern", Path: path, Source: SourceField,
				Message:    "不是有效的 Xray UUID：" + id,
				Suggestion: "填写 32/36 位十六进制 UUID，或 1~30 字符的派生标识",
			})
		}
	}
	return issues
}
