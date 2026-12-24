package xray

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func fakeGenerateBinary(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "xray-fake-generate")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGenerateFromFakeBinary(t *testing.T) {
	runner := NewRunner(fakeGenerateBinary(t, `#!/bin/sh
if [ "$1" = "uuid" ]; then
  echo "Xray 26.12.22"
  echo "11112222-3333-4444-5555-666677778888"
  exit 0
fi
echo "Xray 26.12.22"
echo "PrivateKey: AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
echo "Password (PublicKey): BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
echo "Hash32: CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC"
`))
	cases := []struct {
		kind GenerateKind
		want string
	}{
		{GenerateUUID, "11112222-3333-4444-5555-666677778888"},
		{GenerateX25519Private, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
		{GenerateX25519Public, "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"},
	}
	for _, tc := range cases {
		got, err := runner.Generate(context.Background(), tc.kind)
		if err != nil || got != tc.want {
			t.Fatalf("%s = %q, %v；期望 %q", tc.kind, got, err, tc.want)
		}
	}
}

func TestGenerateRejectsBadOutput(t *testing.T) {
	runner := NewRunner(fakeGenerateBinary(t, `#!/bin/sh
echo "not a generated value"
`))
	if _, err := runner.Generate(context.Background(), GenerateUUID); err == nil {
		t.Fatal("无效输出应返回错误")
	}
	if _, err := runner.Generate(context.Background(), GenerateKind("unknown")); err == nil {
		t.Fatal("未知生成类型应返回错误")
	}
}

func TestGenerateWithRealBinary(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制生成")
	}
	runner := NewRunner(bin)
	uuid, err := runner.Generate(context.Background(), GenerateUUID)
	if err != nil || !uuidLinePattern.MatchString(uuid) {
		t.Fatalf("uuid = %q, %v", uuid, err)
	}
	private, err := runner.Generate(context.Background(), GenerateX25519Private)
	if err != nil || !x25519Pattern.MatchString(private) {
		t.Fatalf("private = %q, %v", private, err)
	}
	public, err := runner.Generate(context.Background(), GenerateX25519Public)
	if err != nil || !x25519Pattern.MatchString(public) {
		t.Fatalf("public = %q, %v", public, err)
	}
}
