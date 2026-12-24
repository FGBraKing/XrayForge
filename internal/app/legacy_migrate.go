package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
)

// MigrationPreview 是一次旧形态迁移的可审阅结果；预览阶段不修改会话。
type MigrationPreview struct {
	JSON      string
	LegacyKey string
	Added     []string
	Unmapped  []string
}

// legacyFields 按 Xray-core 26.12.22 的出站扁平结构登记可迁移键。
// 出处见 reference.md 与 ADR-0008；未列入的键不猜测语义。
func legacyFields(protocol string) (legacyKey string, fields map[string]bool, ok bool) {
	switch strings.ToLower(protocol) {
	case "vmess": // infra/conf/vmess.go:105-114
		return "vnext", fieldSet("address", "port", "level", "email", "id", "security", "experiments", "multiplex"), true
	case "vless": // infra/conf/vless.go:223-238（LegacyVnext 已移除，见 :242-244）
		return "vnext", fieldSet("address", "port", "level", "email", "id", "flow", "seed", "encryption", "reverse", "testpre", "testseed", "multiplex"), true
	case "shadowsocks": // infra/conf/shadowsocks.go:180-187
		return "servers", fieldSet("address", "port", "level", "email", "method", "password"), true
	case "trojan": // infra/conf/trojan.go:21-27
		return "servers", fieldSet("address", "port", "level", "email", "password"), true
	case "socks": // infra/conf/socks.go:68-75
		return "servers", fieldSet("address", "port", "level", "email", "user", "pass"), true
	}
	return "", nil, false
}

// nestedUserKey 返回旧形态中认证用户容器的键名与是否必需。
// vmess/vless 的 vnext[0].users 为必需（infra/conf/vmess.go:105-114、vless.go:223-238）；
// socks 的 servers[0].users 见官方样本 Socks5-TLS/config_client.jsonc:37-47，
// 缺失时保留 servers[0] 顶层 user/pass 的兼容输入。
func nestedUserKey(protocol string) (key string, required bool) {
	switch strings.ToLower(protocol) {
	case "vmess", "vless":
		return "users", true
	case "socks":
		return "users", false
	}
	return "", false
}

func fieldSet(names ...string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, name := range names {
		out[name] = true
	}
	return out
}

// PreviewOutboundMigration 生成迁移后的完整 settings JSON，供用户确认后再应用。
func (s *Session) PreviewOutboundMigration(index int) (*MigrationPreview, error) {
	if index < 0 || index >= len(s.Working.Outbounds) {
		return nil, errors.New("outbound 不存在")
	}
	out := s.Working.Outbounds[index]
	encoded, err := serialization.EncodeOutbound(out)
	if err != nil {
		return nil, err
	}
	obj, ok := encoded.(*jsonx.Object)
	if !ok {
		return nil, errors.New("outbound 编码结果不是对象")
	}
	i, found := keyCI(obj, "settings")
	if !found {
		return nil, errors.New("outbound 没有 settings")
	}
	return migrateLegacySettings(out.Protocol, obj.Keys[i].Value)
}

func migrateLegacySettings(protocol string, raw jsonx.Value) (*MigrationPreview, error) {
	legacyKey, fields, ok := legacyFields(protocol)
	if !ok {
		return nil, fmt.Errorf("协议 %s 不支持旧形态迁移", protocol)
	}
	obj, ok := raw.(*jsonx.Object)
	if !ok {
		return nil, errors.New("settings 必须是 JSON 对象")
	}
	legacyIndex, found := keyCI(obj, legacyKey)
	if !found {
		return nil, errors.New("该出站没有 " + legacyKey + " 旧形态，无需迁移")
	}
	legacy := obj.Keys[legacyIndex]
	array, ok := legacy.Value.(*jsonx.Array)
	if !ok || len(array.Items) != 1 {
		return nil, fmt.Errorf("%s 必须是恰好一个元素的数组；多服务器请拆成多个出站并配置 balancer", legacyKey)
	}
	entry, ok := array.Items[0].(*jsonx.Object)
	if !ok {
		return nil, fmt.Errorf("%s[0] 必须是对象", legacyKey)
	}
	sources := []*jsonx.Object{entry}
	userKey, requireUsers := nestedUserKey(protocol)
	if userKey != "" {
		usersIndex, found := keyCI(entry, userKey)
		if !found {
			if requireUsers {
				return nil, fmt.Errorf("%s[0] 缺少 %s", legacyKey, userKey)
			}
		} else {
			users, ok := entry.Keys[usersIndex].Value.(*jsonx.Array)
			if !ok || len(users.Items) != 1 {
				return nil, fmt.Errorf("%s[0].%s 必须是恰好一个元素的数组", legacyKey, userKey)
			}
			user, ok := users.Items[0].(*jsonx.Object)
			if !ok {
				return nil, fmt.Errorf("%s[0].%s[0] 必须是对象", legacyKey, userKey)
			}
			// 展开会移除嵌套容器；顶层同名键若已存在则中止，避免覆盖或删除既有数据。
			if _, exists := keyCI(obj, userKey); exists {
				return nil, fmt.Errorf("settings 顶层已存在 %s，迁移中止", userKey)
			}
			sources = append(sources, user)
		}
	}

	type candidate struct {
		name string
		key  jsonx.Key
	}
	candidates := map[string]candidate{}
	ordered := make([]string, 0, len(fields))
	var unmappedKeys []jsonx.Key
	for _, source := range sources {
		for _, k := range source.Keys {
			// 仅跳过已确认并展开的嵌套用户容器；其他 users 键走未知键保留路径。
			if source == entry && userKey != "" && strings.EqualFold(k.Name, userKey) {
				continue
			}
			canonical := canonicalField(k.Name, fields)
			if canonical == "" {
				unmappedKeys = append(unmappedKeys, k)
				continue
			}
			if existing, duplicate := candidates[canonical]; duplicate {
				return nil, fmt.Errorf("旧形态中 %s 与 %s 都映射到 %s，迁移中止", existing.key.Name, k.Name, canonical)
			}
			candidates[canonical] = candidate{name: canonical, key: k}
			ordered = append(ordered, canonical)
		}
	}
	for _, name := range ordered {
		if _, exists := keyCI(obj, name); exists {
			return nil, fmt.Errorf("settings 顶层已存在 %s，迁移中止", name)
		}
	}
	for _, k := range unmappedKeys {
		if _, exists := keyCI(obj, k.Name); exists {
			return nil, fmt.Errorf("settings 顶层已存在未映射字段 %s，迁移中止", k.Name)
		}
	}

	// VLESS 26.12.22 要求每个用户显式设置 encryption；源码提示填 "none"（vless.go:317-320）。
	if strings.EqualFold(protocol, "vless") {
		_, legacyHas := candidates["encryption"]
		_, topHas := keyCI(obj, "encryption")
		if !legacyHas && !topHas {
			candidates["encryption"] = candidate{name: "encryption", key: jsonx.Key{Value: &jsonx.String{Decoded: "none"}}}
			ordered = append(ordered, "encryption")
		}
	}

	clone, ok := jsonx.Clone(obj).(*jsonx.Object)
	if !ok {
		return nil, errors.New("settings 复制失败")
	}
	carry := mergeComments(legacy.Before, legacy.ValueBefore, flattenComments(array.Before), array.BeforeClose, legacy.After)
	newKeys := make([]jsonx.Key, 0, len(ordered)+len(unmappedKeys))
	for i, name := range ordered {
		item := candidates[name]
		before := append(jsonx.Comments(nil), item.key.Before...)
		if i == 0 {
			before = append(append(jsonx.Comments(nil), carry...), before...)
		}
		newKeys = append(newKeys, jsonx.Key{
			Name:        name,
			Value:       jsonx.Clone(item.key.Value),
			Before:      before,
			ValueBefore: append(jsonx.Comments(nil), item.key.ValueBefore...),
			After:       append(jsonx.Comments(nil), item.key.After...),
		})
	}
	for _, k := range unmappedKeys {
		newKeys = append(newKeys, jsonx.Key{
			Name:        k.Name,
			Value:       jsonx.Clone(k.Value),
			Before:      append(jsonx.Comments(nil), k.Before...),
			ValueBefore: append(jsonx.Comments(nil), k.ValueBefore...),
			After:       append(jsonx.Comments(nil), k.After...),
		})
	}
	if len(newKeys) == 0 {
		clone.BeforeClose = append(carry, clone.BeforeClose...)
	}
	keys := make([]jsonx.Key, 0, len(clone.Keys)+len(newKeys))
	keys = append(keys, clone.Keys[:legacyIndex]...)
	keys = append(keys, newKeys...)
	keys = append(keys, clone.Keys[legacyIndex+1:]...)
	clone.Keys = keys

	added := append([]string(nil), ordered...)
	unmapped := make([]string, 0, len(unmappedKeys))
	for _, k := range unmappedKeys {
		unmapped = append(unmapped, k.Name)
	}
	sort.Strings(unmapped)
	return &MigrationPreview{
		JSON:      string(jsonx.Stringify(clone)),
		LegacyKey: legacy.Name,
		Added:     added,
		Unmapped:  unmapped,
	}, nil
}

func canonicalField(name string, fields map[string]bool) string {
	for field := range fields {
		if strings.EqualFold(name, field) {
			return field
		}
	}
	return ""
}

func keyCI(obj *jsonx.Object, name string) (int, bool) {
	for i, k := range obj.Keys {
		if strings.EqualFold(k.Name, name) {
			return i, true
		}
	}
	return -1, false
}

func mergeComments(groups ...jsonx.Comments) jsonx.Comments {
	var out jsonx.Comments
	for _, group := range groups {
		out = append(out, group...)
	}
	return out
}

func flattenComments(groups []jsonx.Comments) jsonx.Comments {
	var out jsonx.Comments
	for _, group := range groups {
		out = append(out, group...)
	}
	return out
}
