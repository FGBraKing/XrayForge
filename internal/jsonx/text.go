package jsonx

import (
	"strconv"
	"strings"
)

// Stringify 输出值树：复用源文件缩进宽度（缺省 2），保留键顺序、原始拼写、
// 空白行、注释、数字与未编辑字符串的字面量（ADR-0009）。
func Stringify(v Value) []byte {
	width := 2
	if obj, ok := v.(*Object); ok && obj.IndentWidth > 0 {
		width = obj.IndentWidth
	}
	var b strings.Builder
	writeValue(&b, v, 0, width)
	b.WriteByte('\n')
	return []byte(b.String())
}

func writeValue(b *strings.Builder, v Value, depth, width int) {
	switch x := v.(type) {
	case *Object:
		writeObject(b, x, depth, width)
	case *Array:
		writeArray(b, x, depth, width)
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

// writeBlanks 在已换行的位置输出 n 个空行。
func writeBlanks(b *strings.Builder, n int) {
	for i := 0; i < n; i++ {
		b.WriteByte('\n')
	}
}

func writeObject(b *strings.Builder, o *Object, depth, width int) {
	if len(o.Keys) == 0 {
		if len(o.BeforeClose) > 0 {
			b.WriteString("{\n")
			writeComments(b, o.BeforeClose, depth+1, width)
			indent(b, depth, width)
			b.WriteByte('}')
		} else {
			b.WriteString("{}")
		}
		writeTrailing(b, o.Trailing, depth, width)
		return
	}
	b.WriteString("{\n")
	for i, k := range o.Keys {
		writeBlanks(b, k.BlankBefore)
		writeComments(b, k.Before, depth+1, width)
		writeBlanks(b, k.BlankAfter)
		indent(b, depth+1, width)
		b.WriteString(Quote(k.Name))
		b.WriteString(":")
		if len(k.ValueBefore) > 0 {
			b.WriteByte(' ')
			writeInlineComments(b, k.ValueBefore)
		} else {
			b.WriteByte(' ')
		}
		writeValue(b, k.Value, depth+1, width)
		if i < len(o.Keys)-1 {
			b.WriteByte(',')
		}
		if len(k.After) > 0 {
			b.WriteByte(' ')
			writeInlineComments(b, k.After)
		}
		b.WriteByte('\n')
	}
	writeComments(b, o.BeforeClose, depth+1, width)
	indent(b, depth, width)
	b.WriteByte('}')
	writeTrailing(b, o.Trailing, depth, width)
}

func writeArray(b *strings.Builder, a *Array, depth, width int) {
	if len(a.Items) == 0 {
		if len(a.BeforeClose) > 0 {
			b.WriteString("[\n")
			writeComments(b, a.BeforeClose, depth+1, width)
			indent(b, depth, width)
			b.WriteByte(']')
		} else {
			b.WriteString("[]")
		}
		writeTrailing(b, a.Trailing, depth, width)
		return
	}
	b.WriteString("[\n")
	for i, item := range a.Items {
		writeBlanks(b, blankAt(a.BlankBefore, i))
		writeComments(b, commentAt(a.Before, i), depth+1, width)
		writeBlanks(b, blankAt(a.BlankAfter, i))
		indent(b, depth+1, width)
		writeValue(b, item, depth+1, width)
		if i < len(a.Items)-1 {
			b.WriteByte(',')
		}
		if i < len(a.After) && len(a.After[i]) > 0 {
			b.WriteByte(' ')
			writeInlineComments(b, a.After[i])
		}
		b.WriteByte('\n')
	}
	writeComments(b, a.BeforeClose, depth+1, width)
	indent(b, depth, width)
	b.WriteByte(']')
	writeTrailing(b, a.Trailing, depth, width)
}

func blankAt(values []int, i int) int {
	if i < len(values) {
		return values[i]
	}
	return 0
}

func commentAt(values []Comments, i int) Comments {
	if i < len(values) {
		return values[i]
	}
	return nil
}

func writeComments(b *strings.Builder, c Comments, depth, width int) {
	for _, text := range c {
		if strings.Contains(text, "\n") {
			indent(b, depth, width)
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
		indent(b, depth, width)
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

func writeTrailing(b *strings.Builder, c Comments, depth, width int) {
	for _, text := range c {
		b.WriteByte('\n')
		if !strings.HasPrefix(text, "//") && !strings.HasPrefix(text, "#") {
			indent(b, depth, width)
		}
		b.WriteString(text)
	}
}

func indent(b *strings.Builder, depth, width int) {
	b.WriteString(strings.Repeat(" ", depth*width))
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

// Equal 深度比较两棵值树，包含注释、键拼写、原始字面量与空白行。
// IndentWidth 属输出格式属性，不参与比较。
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
				kx.BlankBefore != ky.BlankBefore || kx.BlankAfter != ky.BlankAfter ||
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
		// nil 切片与全 0 切片语义等价（都表示没有空行），按元素比较。
		for i := 0; i < max(len(x.BlankBefore), len(y.BlankBefore)); i++ {
			if blankAt(x.BlankBefore, i) != blankAt(y.BlankBefore, i) {
				return false
			}
		}
		for i := 0; i < max(len(x.BlankAfter), len(y.BlankAfter)); i++ {
			if blankAt(x.BlankAfter, i) != blankAt(y.BlankAfter, i) {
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
