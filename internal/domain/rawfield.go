package domain

import "XrayForge/internal/jsonx"

// RawField 保存未知键，或形状与声明不符的已知键（Invalid=true）。
type RawField struct {
	Key         string
	Value       jsonx.Value
	Before      jsonx.Comments
	After       jsonx.Comments
	Pos         int
	Invalid     bool
	WantShape   Shape
	GotShape    Shape
	BlankBefore int
	BlankAfter  int
	Duplicate   bool
	DuplicateCI bool
}

// KeyMeta 保存已知键的原始拼写、注释与原值，供无损写回。
type KeyMeta struct {
	Original      string
	Before        jsonx.Comments
	ValueBefore   jsonx.Comments
	After         jsonx.Comments
	OriginalValue jsonx.Value
	ArrayTrailing jsonx.Comments
	Pos           int
	BlankBefore   int
	BlankAfter    int
}

// Base 嵌入所有已知结构，保存原始键顺序、未知内容与容器注释。
// RawOrder 记录每个原始位置对应的键：已知键指向规范名，未知/重复键指向 Extra 下标。
type Base struct {
	Extra       []RawField
	Order       []string
	RawOrder    []RawRef
	Meta        map[string]KeyMeta
	BeforeClose jsonx.Comments
	Trailing    jsonx.Comments

	// 数组元素的前后注释与空行挂在元素自身，避免下标变化后错位。
	ItemBefore      jsonx.Comments
	ItemAfter       jsonx.Comments
	ItemBlankBefore int
	ItemBlankAfter  int
	// IndentWidth 仅根 Base 有效，承载源文件缩进宽度；0 表示未检测。
	IndentWidth int
}

// RawRefKind 标识原始位置上的键由哪条路径写回。
type RawRefKind uint8

const (
	RawKnown RawRefKind = iota
	RawExtra
)

// RawRef 按原始顺序引用已知字段或 Extra 项。
type RawRef struct {
	Kind RawRefKind
	Name string
	Pos  int
}

func (b *Base) EnsureMeta() map[string]KeyMeta {
	if b.Meta == nil {
		b.Meta = make(map[string]KeyMeta)
	}
	return b.Meta
}

func (b *Base) Raw(key string) (RawField, bool) {
	for _, f := range b.Extra {
		if f.Key == key {
			return f, true
		}
	}
	return RawField{}, false
}
