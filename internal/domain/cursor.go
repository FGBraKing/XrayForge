package domain

import (
	"strconv"
	"strings"
)

// Cursor 由遍历过程维护，生成 "$.inbounds[0].settings" 形式的路径；节点本身不存路径。
// 零值表示根节点 "$"。每次派生都会复制路径片段，可安全地从同一父节点分叉。
type Cursor struct {
	parts []string
}

func (c *Cursor) Field(name string) *Cursor {
	next := &Cursor{parts: append([]string(nil), c.parts...)}
	next.parts = append(next.parts, name)
	return next
}

func (c *Cursor) Index(i int) *Cursor {
	next := &Cursor{parts: append([]string(nil), c.parts...)}
	next.parts = append(next.parts, "["+strconv.Itoa(i)+"]")
	return next
}

func (c *Cursor) String() string {
	if len(c.parts) == 0 {
		return "$"
	}
	var b strings.Builder
	b.WriteByte('$')
	for _, p := range c.parts {
		if strings.HasPrefix(p, "[") {
			b.WriteString(p)
			continue
		}
		b.WriteByte('.')
		b.WriteString(p)
	}
	return b.String()
}
