package validation

import (
	"errors"
	"strconv"
	"testing"

	"XrayForge/internal/jsonx"
)

func TestStructureSyntaxBothExamples(t *testing.T) {
	_, err := jsonx.Parse([]byte("{\n  \"inbounds\": [\n"))
	if err == nil {
		t.Fatal("无效 JSON 应返回语法错误")
	}
	issue := SyntaxIssue("/tmp/bad.jsonc", err)
	if issue.Code != "structure.syntax" || issue.Severity != SeverityError || issue.Source != SourceStructural {
		t.Fatalf("语法 Issue 字段异常: %#v", issue)
	}
	var syntax *jsonx.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("测试错误不是 SyntaxError: %T", err)
	}
	wantPath := "/tmp/bad.jsonc:" + strconv.Itoa(syntax.Line) + ":" + strconv.Itoa(syntax.Col)
	if issue.Path != wantPath {
		t.Fatalf("path = %q，期望 %q", issue.Path, wantPath)
	}

	valid, err := jsonx.Parse([]byte(`{"inbounds":[]}`))
	if err != nil || valid == nil {
		t.Fatalf("合法 JSONC 应可解析: %v", err)
	}
}
