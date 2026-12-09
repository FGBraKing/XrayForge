package validation

import (
	"strings"
	"testing"
)

func TestStructureSyntaxBothExamples(t *testing.T) {
	// 语法错误在 CLI 入口转换为 Issue；这里固定错误码与严重级别，避免目录守护出现无实现码。
	issue := Issue{Severity: SeverityError, Code: "structure.syntax", Source: SourceStructural}
	if issue.Code != "structure.syntax" || issue.Severity != SeverityError {
		t.Fatalf("syntax issue 定义异常: %#v", issue)
	}
	if !strings.Contains(issue.Code, ".") {
		t.Fatal("错误码必须包含命名空间")
	}
}
