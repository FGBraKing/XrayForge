package jsonx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// benchCommonConfig 按 spec N-10 的「常见规模」构造配置：40 入站、40 出站、150 条规则。
func benchCommonConfig() []byte {
	var b strings.Builder
	b.WriteString(`{"log":{"loglevel":"warning"},"inbounds":[`)
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"tag":"in-%d","listen":"127.0.0.1","port":%d,"protocol":"socks","settings":{"auth":"noauth","udp":true}}`, i, 10000+i)
	}
	b.WriteString(`],"outbounds":[`)
	for i := 0; i < 40; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"tag":"out-%d","protocol":"freedom","settings":{}}`, i)
	}
	b.WriteString(`],"routing":{"rules":[`)
	for i := 0; i < 150; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"type":"field","domain":["example-%d.com"],"outboundTag":"out-0"}`, i)
	}
	b.WriteString(`]}}`)
	return []byte(b.String())
}

func BenchmarkCommonConfigParseEncode(b *testing.B) {
	src := benchCommonConfig()
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, err := Parse(src)
		if err != nil {
			b.Fatal(err)
		}
		_ = Stringify(v)
	}
}

func TestLiteralPreservation(t *testing.T) {
	src := []byte(`{
  "int": 1080,
  "exp": 1e2,
  "float": 1.0,
  "negzero": -0,
  "big": 922337203685477580712345,
  "escaped": "\u4e2d",
  "url": "https://example.com/a//b#frag",
  "hash": "# not a comment inside string"
}`)
	v, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	obj := v.(*Object)
	want := map[string]string{
		"int": "1080", "exp": "1e2", "float": "1.0", "negzero": "-0",
		"big": "922337203685477580712345",
	}
	for _, k := range obj.Keys {
		if w, ok := want[k.Name]; ok {
			n, ok := k.Value.(*Number)
			if !ok || n.Raw != w {
				t.Errorf("%s = %#v, want number %s", k.Name, k.Value, w)
			}
		}
	}
	for _, k := range obj.Keys {
		if k.Name == "escaped" {
			s := k.Value.(*String)
			if s.Decoded != "中" || s.Raw != `"\u4e2d"` {
				t.Errorf("escaped string raw=%s decoded=%q", s.Raw, s.Decoded)
			}
		}
		if k.Name == "url" && k.Value.(*String).Decoded != "https://example.com/a//b#frag" {
			t.Errorf("字符串内的 // 被误判为注释: %q", k.Value.(*String).Decoded)
		}
	}
	out, err := Parse(Stringify(v))
	if err != nil {
		t.Fatalf("写出后无法解析: %v\n%s", err, Stringify(v))
	}
	if !Equal(v, out) {
		t.Fatalf("往返不等价\n--- 原文 ---\n%s\n--- 写出 ---\n%s", src, Stringify(v))
	}
}

func TestCommentsRoundTrip(t *testing.T) {
	src := []byte(`{
  // before log
  "log": {
    "loglevel": "warning", // inline level
    /* block
       comment */
    "access": ""
  },
  # hash comment
  "inbounds": [], // inline array
  "outbounds": []
  // final comment
}`)
	v, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	obj := v.(*Object)
	if len(obj.Keys[0].Before) != 1 {
		t.Errorf("log.Before = %v", obj.Keys[0].Before)
	}
	logObj := obj.Keys[0].Value.(*Object)
	if len(logObj.Keys[0].After) != 1 {
		t.Errorf("loglevel.After = %v", logObj.Keys[0].After)
	}
	if len(logObj.Keys[1].Before) != 1 || !strings.Contains(logObj.Keys[1].Before[0], "block") {
		t.Errorf("access.Before = %v", logObj.Keys[1].Before)
	}
	out := Stringify(v)
	v2, err := Parse(out)
	if err != nil {
		t.Fatalf("写出后无法解析: %v\n%s", err, out)
	}
	if !Equal(v, v2) {
		t.Fatalf("注释往返不等价\n%s", out)
	}
}

func TestSyntaxErrorPosition(t *testing.T) {
	cases := []struct {
		src  string
		line int
		col  int
	}{
		{"{\n  \"a\": 1,\n  \"b\": }", 3, 9},
		{"{\n\"a\" 1\n}", 2, 5},
		{"[1,\n2,\n]", 3, 1},
	}
	for _, tc := range cases {
		_, err := Parse([]byte(tc.src))
		if err == nil {
			t.Fatalf("应解析失败: %q", tc.src)
		}
		se, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("错误类型 %T", err)
		}
		if se.Line != tc.line {
			t.Errorf("%q 行号 = %d, want %d (%v)", tc.src, se.Line, tc.line, se)
		}
	}
}

func TestOfficialExamplesRoundTrip(t *testing.T) {
	root := filepath.Join("..", "..", "reference", "Xray-examples")
	if _, err := os.Stat(root); err != nil {
		t.Skipf("reference 样本不存在: %v", err)
	}
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".jsonc") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("未找到 .jsonc 样本")
	}
	checked := 0
	for _, path := range files {
		rel, _ := filepath.Rel(root, path)
		if rel == filepath.Join("VLESS-GRPC", "client.jsonc") ||
			rel == filepath.Join("Trojan-gRPC-Caddy2／Nginx", "client.jsonc") {
			continue // 上游无效尾逗号，真实 Xray 也拒绝；见 serialization 样本说明。
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		v, err := Parse(src)
		if err != nil {
			t.Errorf("%s 解析失败: %v", path, err)
			continue
		}
		out := Stringify(v)
		v2, err := Parse(out)
		if err != nil {
			t.Errorf("%s 写出后无法解析: %v", path, err)
			continue
		}
		if !Equal(v, v2) {
			t.Errorf("%s 往返后值树不等价", path)
		}
		checked++
	}
	t.Logf("往返样本 %d 个", checked)
}
