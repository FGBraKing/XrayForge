package jsonx

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// SyntaxError 的行列从 1 开始；Offset 为从 0 开始的字节偏移。
type SyntaxError struct {
	Line   int
	Col    int
	Offset int
	Msg    string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("第 %d 行第 %d 列：%s", e.Line, e.Col, e.Msg)
}

type parser struct {
	src         string
	pos         int
	line        int
	col         int
	pending     Comments
	blankBefore int
	blankAfter  int
}

// Parse 解析 JSONC。支持 //、/* */、# 注释，不支持尾逗号与单引号。
func Parse(src []byte) (Value, error) {
	p := &parser{src: string(src), line: 1, col: 1}
	v, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipLayout()
	if p.pos != len(p.src) {
		return nil, p.errorAt("根值之后存在多余内容")
	}
	attachRootTrailing(v, p.takePending())
	if obj, ok := v.(*Object); ok {
		obj.IndentWidth = detectIndentWidth(p.src)
	}
	return v, nil
}

func (p *parser) parseValue() (Value, error) {
	p.skipLayout()
	switch p.peek() {
	case '{':
		return p.parseObject()
	case '[':
		return p.parseArray()
	case '"':
		return p.parseString()
	case 't':
		return p.parseKeyword("true", &Bool{V: true})
	case 'f':
		return p.parseKeyword("false", &Bool{V: false})
	case 'n':
		return p.parseKeyword("null", &Null{})
	default:
		if p.peek() == '-' || isDigit(p.peek()) {
			return p.parseNumber()
		}
		return nil, p.errorAt(fmt.Sprintf("此处应为 JSON 值，实际为 %q", p.peek()))
	}
}

func (p *parser) parseObject() (Value, error) {
	p.expect('{')
	obj := &Object{}
	p.skipLayout()
	if p.consume('}') {
		obj.BeforeClose = p.takePending()
		return obj, nil
	}
	for {
		p.skipLayout()
		if p.peek() != '"' {
			return nil, p.errorAt("对象键必须是双引号字符串（且不支持尾逗号）")
		}
		blankBefore, blankAfter := p.takeBlanks()
		key := Key{Before: p.takePending(), BlankBefore: blankBefore, BlankAfter: blankAfter}
		keyVal, err := p.parseString()
		if err != nil {
			return nil, err
		}
		key.Name = keyVal.(*String).Decoded

		p.skipLayout()
		key.ValueBefore = p.takePending()
		if !p.consume(':') {
			return nil, p.errorAt("对象键之后应为 ':'")
		}
		p.skipLayout()
		key.ValueBefore = append(key.ValueBefore, p.takePending()...)

		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		key.Value = val

		p.skipHorizontal()
		if p.startsComment() {
			comments, err := p.scanComment()
			if err != nil {
				return nil, err
			}
			key.After = append(key.After, comments...)
			p.skipHorizontal()
		}
		obj.Keys = append(obj.Keys, key)

		if p.consume(',') {
			p.skipHorizontal()
			if p.startsComment() {
				comments, err := p.scanComment()
				if err != nil {
					return nil, err
				}
				obj.Keys[len(obj.Keys)-1].After = append(obj.Keys[len(obj.Keys)-1].After, comments...)
			}
			continue
		}

		p.skipLayout()
		if p.consume('}') {
			obj.BeforeClose = append(obj.BeforeClose, p.takePending()...)
			return obj, nil
		}
		return nil, p.errorAt("对象成员之间应为 ','，或对象应以 '}' 结束")
	}
}

func (p *parser) parseArray() (Value, error) {
	p.expect('[')
	arr := &Array{}
	p.skipLayout()
	if p.consume(']') {
		arr.BeforeClose = p.takePending()
		return arr, nil
	}
	for {
		p.skipLayout()
		blankBefore, blankAfter := p.takeBlanks()
		arr.Before = append(arr.Before, p.takePending())
		arr.BlankBefore = append(arr.BlankBefore, blankBefore)
		arr.BlankAfter = append(arr.BlankAfter, blankAfter)
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		arr.Items = append(arr.Items, val)

		p.skipHorizontal()
		var after Comments
		if p.startsComment() {
			after, err = p.scanComment()
			if err != nil {
				return nil, err
			}
			p.skipHorizontal()
		}
		arr.After = append(arr.After, after)

		if p.consume(',') {
			p.skipHorizontal()
			if p.startsComment() {
				comments, err := p.scanComment()
				if err != nil {
					return nil, err
				}
				arr.After[len(arr.After)-1] = append(arr.After[len(arr.After)-1], comments...)
			}
			continue
		}

		p.skipLayout()
		if p.consume(']') {
			arr.BeforeClose = p.takePending()
			return arr, nil
		}
		return nil, p.errorAt("数组元素之间应为 ','，或数组应以 ']' 结束")
	}
}

func (p *parser) parseString() (Value, error) {
	start := p.pos
	line, col := p.line, p.col
	p.expect('"')
	var b strings.Builder
	for {
		ch := p.peek()
		if ch == 0 {
			return nil, &SyntaxError{Line: line, Col: col, Offset: start, Msg: "字符串未结束"}
		}
		if ch == '"' {
			p.advance()
			return &String{Raw: p.src[start:p.pos], Decoded: b.String()}, nil
		}
		if ch < 0x20 {
			return nil, p.errorAt("字符串中不能出现未转义的控制字符")
		}
		if ch == '\\' {
			escapePos := p.pos
			p.advance()
			esc := p.peek()
			switch esc {
			case '"', '\\', '/':
				b.WriteRune(rune(esc))
				p.advance()
			case 'b':
				b.WriteByte('\b')
				p.advance()
			case 'f':
				b.WriteByte('\f')
				p.advance()
			case 'n':
				b.WriteByte('\n')
				p.advance()
			case 'r':
				b.WriteByte('\r')
				p.advance()
			case 't':
				b.WriteByte('\t')
				p.advance()
			case 'u':
				r, err := p.parseUnicodeEscape()
				if err != nil {
					return nil, err
				}
				b.WriteRune(r)
			default:
				return nil, &SyntaxError{Line: p.line, Col: p.col, Offset: escapePos, Msg: "无效的字符串转义"}
			}
			continue
		}
		r, size := utf8.DecodeRuneInString(p.src[p.pos:])
		if r == utf8.RuneError && size == 1 {
			return nil, p.errorAt("字符串包含无效的 UTF-8")
		}
		b.WriteString(p.src[p.pos : p.pos+size])
		p.advanceN(size)
	}
}

func (p *parser) parseUnicodeEscape() (rune, error) {
	p.expect('u')
	if p.pos+4 > len(p.src) {
		return 0, p.errorAt("\\u 转义不足 4 位十六进制数字")
	}
	n, err := strconv.ParseUint(p.src[p.pos:p.pos+4], 16, 16)
	if err != nil {
		return 0, p.errorAt("\\u 后必须是 4 位十六进制数字")
	}
	p.advanceN(4)
	r := rune(n)
	if r >= 0xD800 && r <= 0xDBFF && strings.HasPrefix(p.src[p.pos:], "\\u") {
		savedPos, savedLine, savedCol := p.pos, p.line, p.col
		p.advanceN(2)
		if p.pos+4 <= len(p.src) {
			low, lowErr := strconv.ParseUint(p.src[p.pos:p.pos+4], 16, 16)
			if lowErr == nil && low >= 0xDC00 && low <= 0xDFFF {
				p.advanceN(4)
				return 0x10000 + (r-0xD800)<<10 + (rune(low) - 0xDC00), nil
			}
		}
		p.pos, p.line, p.col = savedPos, savedLine, savedCol
	}
	return r, nil
}

func (p *parser) parseNumber() (Value, error) {
	start := p.pos
	if p.consume('-') && p.peek() == 0 {
		return nil, p.errorAt("数字不完整")
	}
	if p.consume('0') {
		if isDigit(p.peek()) {
			return nil, p.errorAt("数字不允许前导零")
		}
	} else {
		if !isDigit(p.peek()) {
			return nil, p.errorAt("'-' 之后应为数字")
		}
		for isDigit(p.peek()) {
			p.advance()
		}
	}
	if p.consume('.') {
		if !isDigit(p.peek()) {
			return nil, p.errorAt("小数点之后应有数字")
		}
		for isDigit(p.peek()) {
			p.advance()
		}
	}
	if p.peek() == 'e' || p.peek() == 'E' {
		p.advance()
		if p.peek() == '+' || p.peek() == '-' {
			p.advance()
		}
		if !isDigit(p.peek()) {
			return nil, p.errorAt("指数部分应有数字")
		}
		for isDigit(p.peek()) {
			p.advance()
		}
	}
	return &Number{Raw: p.src[start:p.pos]}, nil
}

func (p *parser) parseKeyword(word string, v Value) (Value, error) {
	if !strings.HasPrefix(p.src[p.pos:], word) {
		return nil, p.errorAt("无法识别的标记")
	}
	p.advanceN(len(word))
	return v, nil
}

func (p *parser) skipHorizontal() {
	for p.peek() == ' ' || p.peek() == '\t' || p.peek() == '\r' {
		p.advance()
	}
}

// skipLayout 逐行消费布局：首个换行只是跳过前一段内容的行终止，
// 之后在行首只遇到水平空白又换行才算一个空行。注释打断序列，
// 空行按注释前/后分别累计（见 ADR-0009 的归属规则）。
func (p *parser) skipLayout() {
	p.blankBefore, p.blankAfter = 0, 0
	atLineStart := false
	for {
		p.skipHorizontal()
		if p.peek() == '\n' {
			p.advance()
			if atLineStart {
				if len(p.pending) == 0 {
					p.blankBefore++
				} else {
					p.blankAfter++
				}
			} else {
				atLineStart = true
			}
			continue
		}
		if !p.startsComment() {
			return
		}
		comments, err := p.scanComment()
		if err != nil {
			return
		}
		p.pending = append(p.pending, comments...)
		atLineStart = false
	}
}

func (p *parser) takeBlanks() (int, int) {
	before, after := p.blankBefore, p.blankAfter
	p.blankBefore, p.blankAfter = 0, 0
	return before, after
}

// detectIndentWidth 从源文件首个有缩进的内容行推断宽度；0 表示未检测。
func detectIndentWidth(src string) int {
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" || trimmed == "{" || trimmed == "[" ||
			strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") ||
			strings.HasPrefix(trimmed, "/*") {
			continue
		}
		if width := len(line) - len(trimmed); width > 0 {
			return width
		}
	}
	return 0
}

func (p *parser) startsComment() bool {
	if p.peek() == '#' {
		return true
	}
	return p.peek() == '/' && (p.peekN(1) == '/' || p.peekN(1) == '*')
}

func (p *parser) scanComment() (Comments, error) {
	startLine := p.line
	startOffset := p.pos
	if p.consume('#') {
		start := p.pos
		for p.peek() != '\n' && p.peek() != 0 {
			p.advance()
		}
		return Comments{"//" + p.src[start:p.pos]}, nil
	}
	if p.peek() == '/' && p.peekN(1) == '/' {
		p.advanceN(2)
		start := p.pos
		for p.peek() != '\n' && p.peek() != 0 {
			p.advance()
		}
		return Comments{"//" + p.src[start:p.pos]}, nil
	}
	p.advanceN(2)
	for p.pos < len(p.src) && (p.peek() != '*' || p.peekN(1) != '/') {
		p.advance()
	}
	if p.pos >= len(p.src) {
		return nil, &SyntaxError{Line: startLine, Offset: startOffset, Msg: "块注释未结束"}
	}
	p.advanceN(2)
	return Comments{p.src[startOffset:p.pos]}, nil
}

func (p *parser) consume(ch byte) bool {
	if p.peek() != ch {
		return false
	}
	p.advance()
	return true
}

func (p *parser) expect(ch byte) {
	if !p.consume(ch) {
		panic("jsonx: expect mismatch")
	}
}

func (p *parser) peek() byte {
	if p.pos >= len(p.src) {
		return 0
	}
	return p.src[p.pos]
}

func (p *parser) peekN(n int) byte {
	if p.pos+n >= len(p.src) {
		return 0
	}
	return p.src[p.pos+n]
}

func (p *parser) advance() {
	if p.pos >= len(p.src) {
		return
	}
	if p.src[p.pos] == '\n' {
		p.line++
		p.col = 1
	} else {
		p.col++
	}
	p.pos++
}

func (p *parser) advanceN(n int) {
	for range n {
		p.advance()
	}
}

func (p *parser) errorAt(msg string) error {
	return &SyntaxError{Line: p.line, Col: p.col, Offset: p.pos, Msg: msg}
}

func (p *parser) takePending() Comments {
	out := p.pending
	p.pending = nil
	return out
}

func isDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func attachRootTrailing(v Value, c Comments) {
	switch x := v.(type) {
	case *Object:
		x.Trailing = append(x.Trailing, c...)
	case *Array:
		x.Trailing = append(x.Trailing, c...)
	}
}
