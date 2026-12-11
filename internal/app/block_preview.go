package app

import (
	"errors"
	"strconv"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
)

// errBlockIndex 表示请求预览的条目下标不存在。
var errBlockIndex = errors.New("条目不存在")

// BlockPreviewEntry 是「块预览」的一行：键名、值的形态与折叠后的展示文本。
type BlockPreviewEntry struct {
	// Key 是 JSON 键名；数组元素用 "[i]" 形式。
	Key string
	// Kind 是值的形态：string / number / bool / object / array / null。
	Kind string
	// Value 是展示文本；结构体与数组只给摘要，不展开内部键值。
	Value string
	// Folded 为 true 表示该值是结构体或数组，界面用省略符号展示。
	Folded bool
}

// BlockPreview 返回某个块（入站 / 出站条目）的键值摘要。
// 结构体与数组只给折叠摘要，不嵌套展开：这是「看一眼这一块的键有哪些」的工具，
// 不是全文预览（全文预览用 Ctrl+P）。
func (s *Session) BlockPreview(kind domain.ProtocolKind, index int) ([]BlockPreviewEntry, error) {
	var value jsonx.Value
	var err error
	switch kind {
	case domain.ProtocolInbound:
		if index < 0 || index >= len(s.Working.Inbounds) {
			return nil, errBlockIndex
		}
		value, err = serialization.EncodeInbound(s.Working.Inbounds[index])
	case domain.ProtocolOutbound:
		if index < 0 || index >= len(s.Working.Outbounds) {
			return nil, errBlockIndex
		}
		value, err = serialization.EncodeOutbound(s.Working.Outbounds[index])
	}
	if err != nil {
		return nil, err
	}
	return previewEntries(value), nil
}

// previewEntries 把一个 JSON 对象拆成键值摘要；结构体与数组折叠为一行摘要。
func previewEntries(value jsonx.Value) []BlockPreviewEntry {
	object, ok := value.(*jsonx.Object)
	if !ok {
		return nil
	}
	entries := make([]BlockPreviewEntry, 0, len(object.Keys))
	for _, key := range object.Keys {
		entries = append(entries, previewEntry(key.Name, key.Value))
	}
	return entries
}

// previewEntry 生成单个键的摘要行。
func previewEntry(key string, value jsonx.Value) BlockPreviewEntry {
	switch x := value.(type) {
	case *jsonx.Object:
		return BlockPreviewEntry{Key: key, Kind: "object", Value: foldedSummary(len(x.Keys), "个键"), Folded: true}
	case *jsonx.Array:
		return BlockPreviewEntry{Key: key, Kind: "array", Value: foldedSummary(len(x.Items), "项"), Folded: true}
	case *jsonx.String:
		return BlockPreviewEntry{Key: key, Kind: "string", Value: x.Decoded}
	case *jsonx.Number:
		return BlockPreviewEntry{Key: key, Kind: "number", Value: x.Raw}
	case *jsonx.Bool:
		kind := "bool"
		value := "false"
		if x.V {
			value = "true"
		}
		return BlockPreviewEntry{Key: key, Kind: kind, Value: value}
	case *jsonx.Null:
		return BlockPreviewEntry{Key: key, Kind: "null", Value: "null"}
	default:
		return BlockPreviewEntry{Key: key, Kind: "null", Value: ""}
	}
}

// foldedSummary 生成结构体与数组的折叠摘要，如「3 个键」「2 项」。
func foldedSummary(count int, unit string) string {
	return strconv.Itoa(count) + " " + unit
}
