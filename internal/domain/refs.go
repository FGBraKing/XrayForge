package domain

import (
	"strings"

	"XrayForge/internal/jsonx"
)

// TagSource 标识标签的声明来源。前七类对应可路由的标签命名空间，
// TagAPILegacyCompat 是为官方样本保留的兼容条目，不是源码可核实的内置 handler。
type TagSource int

const (
	TagInbound TagSource = iota
	TagOutbound
	TagAPI
	TagDNS
	TagDNSServer
	TagReverseBridge
	TagReversePortal
	TagAPILegacyCompat
)

func (s TagSource) String() string {
	switch s {
	case TagInbound:
		return "inbound"
	case TagOutbound:
		return "outbound"
	case TagAPI:
		return "api"
	case TagDNS:
		return "dns"
	case TagDNSServer:
		return "dnsServer"
	case TagReverseBridge:
		return "reverseBridge"
	case TagReversePortal:
		return "reversePortal"
	case TagAPILegacyCompat:
		return "apiLegacyCompat"
	default:
		return "unknown"
	}
}

// TagRef 是一条标签声明及其精确路径。
type TagRef struct {
	Tag    string
	Source TagSource
	Path   string
}

// TagIndex 是配置内的本地标签声明索引；只依赖 jsonx，不引用 validation。
type TagIndex struct {
	all   []TagRef
	byTag map[string][]TagRef
}

func (t *TagIndex) add(ref TagRef) {
	if ref.Tag == "" {
		return
	}
	t.all = append(t.all, ref)
	t.byTag[ref.Tag] = append(t.byTag[ref.Tag], ref)
}

// BuildTagIndex 收集全部标签声明。重复标签保留多条，按声明顺序返回。
func BuildTagIndex(cfg *Config) TagIndex {
	idx := TagIndex{byTag: make(map[string][]TagRef)}
	if cfg == nil {
		return idx
	}
	root := &Cursor{}
	for i, in := range cfg.Inbounds {
		if tag, ok := in.Tag.Value(); ok && tag != "" {
			idx.add(TagRef{Tag: tag, Source: TagInbound,
				Path: root.Field("inbounds").Index(i).Field("tag").String()})
		}
	}
	for i, out := range cfg.Outbounds {
		if tag, ok := out.Tag.Value(); ok && tag != "" {
			idx.add(TagRef{Tag: tag, Source: TagOutbound,
				Path: root.Field("outbounds").Index(i).Field("tag").String()})
		}
	}
	if cfg.API != nil && cfg.API.Tag != "" {
		idx.add(TagRef{Tag: cfg.API.Tag, Source: TagAPI,
			Path: root.Field("api").Field("tag").String()})
	}
	if cfg.DNS != nil {
		if cfg.DNS.Tag != "" {
			idx.add(TagRef{Tag: cfg.DNS.Tag, Source: TagDNS,
				Path: root.Field("dns").Field("tag").String()})
		}
		if servers, ok := cfg.DNS.Servers.(*jsonx.Array); ok {
			for i, item := range servers.Items {
				server, ok := item.(*jsonx.Object)
				if !ok {
					continue
				}
				if tag := jsonxStringField(server, "tag"); tag != "" {
					idx.add(TagRef{Tag: tag, Source: TagDNSServer,
						Path: root.Field("dns").Field("servers").Index(i).Field("tag").String()})
				}
			}
		}
	}
	if raw, ok := cfg.Raw("reverse"); ok {
		if obj, ok := raw.Value.(*jsonx.Object); ok {
			for _, key := range []string{"bridges", "portals"} {
				source := TagReverseBridge
				if key == "portals" {
					source = TagReversePortal
				}
				entries, ok := jsonxObjectField(obj, key).(*jsonx.Array)
				if !ok {
					continue
				}
				for i, item := range entries.Items {
					entry, ok := item.(*jsonx.Object)
					if !ok {
						continue
					}
					if tag := jsonxStringField(entry, "tag"); tag != "" {
						idx.add(TagRef{Tag: tag, Source: source,
							Path: root.Field("reverse").Field(key).Index(i).Field("tag").String()})
					}
				}
			}
		}
	}
	// 官方样本存在引用 "api" 却未声明 api 段的配置。当前 reference/Xray-core
	// 快照没有名为 "api" 的内置 handler（见 docs/reference.md），此条目只是
	// 保留既有兼容行为的显式声明，不宣称是源码核实过的事实。
	idx.add(TagRef{Tag: "api", Source: TagAPILegacyCompat, Path: root.String()})
	return idx
}

// Declared 返回该标签的第一条声明，不区分命名空间。
func (t TagIndex) Declared(tag string) (TagRef, bool) {
	refs := t.byTag[tag]
	if len(refs) == 0 {
		return TagRef{}, false
	}
	return refs[0], true
}

// DeclaredIn 判断该标签是否可被 routing.inboundTag 匹配。
// 保持 M3 既有语义：除入站外，辅助 handler（api/dns/reverse 及兼容别名）也允许出现在 inboundTag 中。
func (t TagIndex) DeclaredIn(tag string) (TagRef, bool) {
	return t.declaredWhere(tag, func(s TagSource) bool {
		return s != TagOutbound
	})
}

// DeclaredOut 判断该标签是否可作为路由目标出站。api 兼容条目同时可见于此命名空间。
func (t TagIndex) DeclaredOut(tag string) (TagRef, bool) {
	return t.declaredWhere(tag, func(s TagSource) bool {
		return s == TagOutbound || s == TagAPI || s == TagReversePortal || s == TagAPILegacyCompat
	})
}

func (t TagIndex) declaredWhere(tag string, want func(TagSource) bool) (TagRef, bool) {
	for _, ref := range t.byTag[tag] {
		if want(ref.Source) {
			return ref, true
		}
	}
	return TagRef{}, false
}

// InboundLike 返回可被 inboundTag 匹配的声明，按声明顺序（与 DeclaredIn 同口径）。
func (t TagIndex) InboundLike() []TagRef {
	return t.filter(func(s TagSource) bool { return s != TagOutbound })
}

// OutboundLike 返回可作为路由目标的声明，按声明顺序。
func (t TagIndex) OutboundLike() []TagRef {
	return t.filter(func(s TagSource) bool {
		return s == TagOutbound || s == TagAPI || s == TagReversePortal || s == TagAPILegacyCompat
	})
}

// DNSServerTags 供 dangling 提示使用；与 InboundLike 的子集相同。
func (t TagIndex) DNSServerTags() []TagRef {
	return t.filter(func(s TagSource) bool { return s == TagDNSServer })
}

func (t TagIndex) filter(want func(TagSource) bool) []TagRef {
	var out []TagRef
	for _, ref := range t.all {
		if want(ref.Source) {
			out = append(out, ref)
		}
	}
	return out
}

func jsonxObjectField(obj *jsonx.Object, key string) jsonx.Value {
	for _, k := range obj.Keys {
		if strings.EqualFold(k.Name, key) {
			return k.Value
		}
	}
	return nil
}

func jsonxStringField(obj *jsonx.Object, key string) string {
	if s, ok := jsonxObjectField(obj, key).(*jsonx.String); ok {
		return s.Decoded
	}
	return ""
}
