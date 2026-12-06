package app

import "fmt"

// UserError 提供「位置 + 原因 + 下一步」，TUI 直接渲染。
type UserError struct {
	Path  string
	Cause error
	Hint  string
}

func (e *UserError) Error() string {
	where := e.Path
	if where == "" {
		where = "$"
	}
	msg := fmt.Sprintf("%s：%v", where, e.Cause)
	if e.Hint != "" {
		msg += "；" + e.Hint
	}
	return msg
}

func (e *UserError) Unwrap() error { return e.Cause }
