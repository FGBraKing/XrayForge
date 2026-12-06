package serialization

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"XrayForge/internal/jsonx"
)

func TestOfficialExamplesCodecRoundTrip(t *testing.T) {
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
	// 这两个上游样本在注释掉最后一个字段后留下尾逗号，真实 Xray 26.11.9 同样拒绝。
	// 解析器坚持「不支持尾逗号」，故从无损往返语料中排除；M3 另设非法样本断言语法错误。
	invalidUpstream := map[string]bool{
		filepath.Join("VLESS-GRPC", "client.jsonc"):               true,
		filepath.Join("Trojan-gRPC-Caddy2／Nginx", "client.jsonc"): true,
	}
	failures := 0
	checked := 0
	for _, path := range files {
		rel, _ := filepath.Rel(root, path)
		if invalidUpstream[rel] {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		v, err := jsonx.Parse(src)
		if err != nil {
			t.Errorf("%s parse: %v", path, err)
			failures++
			continue
		}
		cfg, err := Decode(v)
		if err != nil {
			t.Errorf("%s decode: %v", path, err)
			failures++
			continue
		}
		out, err := Encode(cfg)
		if err != nil {
			t.Errorf("%s encode: %v", path, err)
			failures++
			continue
		}
		if !jsonx.Equal(v, out) {
			t.Errorf("%s 往返不等价\n%s", path, cmp.Diff(v, out))
			failures++
		}
		checked++
	}
	if failures > 0 {
		t.Fatalf("%d/%d 个样本失败", failures, checked)
	}
	t.Logf("编解码往返样本 %d 个（排除 %d 个上游无效配置）", checked, len(files)-checked)
}
