package serialization

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"XrayForge/internal/jsonx"
)

func TestOfficialExamplesCodecRoundTrip(t *testing.T) {
	root := filepath.Join("..", "..", "..", "reference", "Xray-examples")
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
	failures := 0
	for _, path := range files {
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
			t.Errorf("%s 往返不等价", path)
			failures++
			if failures <= 2 {
				_ = os.WriteFile("/tmp/xrayforge-fail.jsonc", jsonx.Stringify(out), 0o600)
			}
		}
	}
	if failures > 0 {
		t.Fatalf("%d/%d 个样本失败", failures, len(files))
	}
	t.Logf("编解码往返样本 %d 个", len(files))
}
