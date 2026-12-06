package jsonx

// Value 是有序 JSON 值树的节点。实现类型只有 Object、Array、String、Number、Bool、Null。
type Value interface {
	isValue()
}

// Comments 保存一段原样注释文本。
type Comments []string

// Object 的 Keys 保持源码顺序；Trailing 保存对象结束花括号之后的注释。
type Object struct {
	Keys        []Key
	BeforeClose Comments
	Trailing    Comments
}

// Key 保存键的原始拼写及其前后注释。
type Key struct {
	Name        string
	Value       Value
	Before      Comments
	ValueBefore Comments
	After       Comments
}

type Array struct {
	Items       []Value
	Before      []Comments
	After       []Comments
	BeforeClose Comments
	Trailing    Comments
}

// String 同时保留原始字面量与解码值；未编辑时写回 Raw。
type String struct {
	Raw     string
	Decoded string
}

// Number 只保存原始字面量，避免浮点归一。
type Number struct {
	Raw string
}

type Bool struct {
	V bool
}

type Null struct{}

func (*Object) isValue() {}
func (*Array) isValue()  {}
func (*String) isValue() {}
func (*Number) isValue() {}
func (*Bool) isValue()   {}
func (*Null) isValue()   {}

// Clone 深拷贝值树，供会话快照使用。
func Clone(v Value) Value {
	switch x := v.(type) {
	case *Object:
		if x == nil {
			return (*Object)(nil)
		}
		out := &Object{
			BeforeClose: append(Comments(nil), x.BeforeClose...),
			Trailing:    append(Comments(nil), x.Trailing...),
		}
		for _, k := range x.Keys {
			out.Keys = append(out.Keys, Key{
				Name:        k.Name,
				Value:       Clone(k.Value),
				Before:      append(Comments(nil), k.Before...),
				ValueBefore: append(Comments(nil), k.ValueBefore...),
				After:       append(Comments(nil), k.After...),
			})
		}
		return out
	case *Array:
		out := &Array{
			BeforeClose: append(Comments(nil), x.BeforeClose...),
			Trailing:    append(Comments(nil), x.Trailing...),
		}
		for _, c := range x.Before {
			out.Before = append(out.Before, append(Comments(nil), c...))
		}
		for _, c := range x.After {
			out.After = append(out.After, append(Comments(nil), c...))
		}
		for _, item := range x.Items {
			out.Items = append(out.Items, Clone(item))
		}
		return out
	case *String:
		c := *x
		return &c
	case *Number:
		c := *x
		return &c
	case *Bool:
		c := *x
		return &c
	case *Null:
		return &Null{}
	default:
		return nil
	}
}

// CountComments 统计注释段数，用于导入摘要。
func CountComments(v Value) int {
	n := 0
	switch x := v.(type) {
	case *Object:
		n += len(x.BeforeClose) + len(x.Trailing)
		for _, k := range x.Keys {
			n += len(k.Before) + len(k.ValueBefore) + len(k.After) + CountComments(k.Value)
		}
	case *Array:
		n += len(x.BeforeClose) + len(x.Trailing)
		for _, c := range x.Before {
			n += len(c)
		}
		for _, c := range x.After {
			n += len(c)
		}
		for _, item := range x.Items {
			n += CountComments(item)
		}
	}
	return n
}
