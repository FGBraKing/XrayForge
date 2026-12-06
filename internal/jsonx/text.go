package jsonx

import (
	"strconv"
	"strings"
)

// Stringify 以 2 空格缩进输出，保留键顺序、原始拼写、数字与未编辑字符串的字面量。
func Stringify(v Value) []byte {
	var b strings.Builder
	writeValue(&b, v, 0)
	b.WriteByte('\n')
	return []byte(b.String())
}

func writeValue(b *strings.Builder, v Value, depth int) {
	switch x := v.(type) {
	case *Object:
		writeObject(b, x, depth)
	case *Array:
		writeArray(b, x, depth)
	case *String:
		if x.Raw != "" {
			b.WriteString(x.Raw)
		} else {
			b.WriteString(Quote(x.Decoded))
		}
	case *Number:
		b.WriteString(x.Raw)
	case *Bool:
		b.WriteString(strconv.FormatBool(x.V))
	case *Null:
		b.WriteString("null")
	default:
		b.WriteString("null")
	}
}

func writeObject(b *strings.Builder, o *Object, depth int) {
	if len(o.Keys) == 0 {
		if len(o.BeforeClose) > 0 {
			b.WriteString("{\n")
			writeComments(b, o.BeforeClose, depth+1)
			indent(b, depth)
			b.WriteByte('}')
		} else {
			b.WriteString("{}")
		}
		writeTrailing(b, o.Trailing, depth)
		return
	}
	b.WriteString("{\n")
	for i, k := range o.Keys {
		writeComments(b, k.Before, depth+1)
		indent(b, depth+1)
		b.WriteString(Quote(k.Name))
		b.WriteString(":")
		if len(k.ValueBefore) > 0 {
			b.WriteByte(' ')
			writeInlineComments(b, k.ValueBefore)
		} else {
			b.WriteByte(' ')
		}
		writeValue(b, k.Value, depth+1)
		if i < len(o.Keys)-1 {
			b.WriteByte(',')
		}
		if len(k.After) > 0 {
			b.WriteByte(' ')
			writeInlineComments(b, k.After)
		}
		b.WriteByte('\n')
	}
	writeComments(b, o.BeforeClose, depth+1)
	indent(b, depth)
	b.WriteByte('}')
	writeTrailing(b, o.Trailing, depth)
}

func writeArray(b *strings.Builder, a *Array, depth int) {
	if len(a.Items) == 0 {
		if len(a.BeforeClose) > 0 {
			b.WriteString("[\n")
			writeComments(b, a.BeforeClose, depth+1)
			indent(b, depth)
			b.WriteByte(']')
		} else {
			b.WriteString("[]")
		}
		writeTrailing(b, a.Trailing, depth)
		return
	}
	b.WriteString("[\n")
	for i, item := range a.Items {
		if i < len(a.Before) {
			writeComments(b, a.Before[i], depth+1)
		}
		indent(b, depth+1)
		writeValue(b, item, depth+1)
		if i < len(a.Items)-1 {
			b.WriteByte(',')
		}
		if i < len(a.After) && len(a.After[i]) > 0 {
			b.WriteByte(' ')
			writeInlineComments(b, a.After[i])
		}
		b.WriteByte('\n')
	}
	writeComments(b, a.BeforeClose, depth+1)
	indent(b, depth)
	b.WriteByte(']')
	writeTrailing(b, a.Trailing, depth)
}

func writeComments(b *strings.Builder, c Comments, depth int) {
	for _, text := range c {
		if strings.Contains(text, "\n") {
			indent(b, depth)
			lines := strings.Split(text, "\n")
			for i, line := range lines {
				b.WriteString(line)
				if i < len(lines)-1 {
					b.WriteByte('\n')
				}
			}
			b.WriteByte('\n')
			continue
		}
		indent(b, depth)
		b.WriteString(text)
		b.WriteByte('\n')
	}
}

func writeInlineComments(b *strings.Builder, c Comments) {
	for i, text := range c {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(strings.ReplaceAll(text, "\n", " "))
	}
}

func writeTrailing(b *strings.Builder, c Comments, depth int) {
	for _, text := range c {
		b.WriteByte('\n')
		if !strings.HasPrefix(text, "//") && !strings.HasPrefix(text, "#") {
			indent(b, depth)
		}
		b.WriteString(text)
	}
}

func indent(b *strings.Builder, depth int) {
	b.WriteString(strings.Repeat("  ", depth))
}

// Quote 按 JSON 转义字符串，非 ASCII 字符原样输出。
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte(constHex[(r>>4)&0xF])
				b.WriteByte(constHex[r&0xF])
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

const constHex = "0123456789abcdef"

// Equal 深度比较两棵值树，包含注释、键拼写与原始字面量。
func Equal(a, b Value) bool {
	switch x := a.(type) {
	case *Object:
		y, ok := b.(*Object)
		if !ok || len(x.Keys) != len(y.Keys) ||
			!commentsEqual(x.BeforeClose, y.BeforeClose) || !commentsEqual(x.Trailing, y.Trailing) {
			return false
		}
		for i := range x.Keys {
			kx, ky := x.Keys[i], y.Keys[i]
			if kx.Name != ky.Name ||
				!commentsEqual(kx.Before, ky.Before) ||
				!commentsEqual(kx.ValueBefore, ky.ValueBefore) ||
				!commentsEqual(kx.After, ky.After) ||
				!Equal(kx.Value, ky.Value) {
				return false
			}
		}
		return true
	case *Array:
		y, ok := b.(*Array)
		if !ok || len(x.Items) != len(y.Items) ||
			!commentsEqual(x.BeforeClose, y.BeforeClose) || !commentsEqual(x.Trailing, y.Trailing) {
			return false
		}
		for i := range x.Items {
			if !Equal(x.Items[i], y.Items[i]) {
				return false
			}
		}
		for i := range x.Before {
			if !commentsEqual(x.Before[i], y.Before[i]) {
				return false
			}
		}
		for i := range x.After {
			if !commentsEqual(x.After[i], y.After[i]) {
				return false
			}
		}
		return true
	case *String:
		y, ok := b.(*String)
		return ok && x.Raw == y.Raw && x.Decoded == y.Decoded
	case *Number:
		y, ok := b.(*Number)
		return ok && x.Raw == y.Raw
	case *Bool:
		y, ok := b.(*Bool)
		return ok && x.V == y.V
	case *Null:
		_, ok := b.(*Null)
		return ok
	default:
		return false
	}
}

func commentsEqual(a, b Comments) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
