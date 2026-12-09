package validation

import (
	"errors"
	"fmt"

	"XrayForge/internal/jsonx"
)

// SyntaxIssue 把 JSONC 语法错误转换为统一校验结果；path 带行列，便于 CLI 与编辑器定位。
func SyntaxIssue(path string, err error) Issue {
	var syntax *jsonx.SyntaxError
	if errors.As(err, &syntax) {
		path = fmt.Sprintf("%s:%d:%d", path, syntax.Line, syntax.Col)
	}
	message := "配置解析失败"
	if err != nil {
		message = err.Error()
	}
	return Issue{
		Severity: SeverityError,
		Code:     "structure.syntax",
		Path:     path,
		Message:  message,
		Suggestion: "修正 JSON/JSONC 语法；支持 //、/* */、# 注释，" +
			"不支持尾逗号与单引号",
		Source: SourceStructural,
	}
}
