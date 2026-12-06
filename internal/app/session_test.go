package app

import (
	"context"
	"path/filepath"
	"testing"

	"XrayForge/internal/jsonx"
	"XrayForge/internal/storage"
	"XrayForge/internal/validation"
)

const sample = `{
  // 保留我
  "inbounds": [{
    "protocol": "vless",
    "port": 443,
    "settings": {"decryption": "none", "clients": []},
    "tag": "in"
  }],
  "outbounds": [{"protocol": "freedom", "settings": {}}]
}`

func newTestSession(t *testing.T) *Session {
	t.Helper()
	svc := &ConfigService{}
	session, err := svc.ParseSession([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func TestSaveAndLoadPreservesComments(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	store := storage.NewConfigStore(storage.NewLayout(dir))
	svc := NewConfigService(store)
	session := newTestSession(t)
	if err := svc.Save(session); err != nil {
		t.Fatal(err)
	}
	if session.Dirty {
		t.Error("保存后 Dirty 应为 false")
	}
	loaded, err := svc.Load(session.ID)
	if err != nil {
		t.Fatal(err)
	}
	text, err := loaded.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !contains(string(text), "保留我") {
		t.Fatalf("注释丢失:\n%s", text)
	}
}

func TestSnapshotRestoreAndDirty(t *testing.T) {
	s := newTestSession(t)
	s.SnapshotInbound(0)
	in := s.Working.Inbounds[0]
	in.Tag.Set("changed")
	s.MarkDirty()
	if !s.Dirty {
		t.Fatal("修改后应 Dirty")
	}
	if !s.RestoreInbound(0) {
		t.Fatal("还原失败")
	}
	tag, _ := s.Working.Inbounds[0].Tag.Value()
	if tag != "in" {
		t.Fatalf("还原后 tag = %q", tag)
	}
}

type fakeNative struct{ result validation.NativeResult }

func (f fakeNative) Check(context.Context, []byte) validation.NativeResult { return f.result }

func TestValidateAllInjectsNativeChecker(t *testing.T) {
	s := newTestSession(t)
	s.SetNativeChecker(fakeNative{result: validation.NativeResult{OK: true}}, validation.AlignedVersion)
	issues, err := s.ValidateAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range issues {
		if is.Source == validation.SourceXray {
			t.Fatalf("成功的原生校验不应有 issue: %#v", is)
		}
	}
}

func TestValidateAllMapsNativeFailureToIssue(t *testing.T) {
	s := newTestSession(t)
	s.SetNativeChecker(fakeNative{result: validation.NativeResult{
		Code: "xray.config_rejected", Message: "Failed to start: bad", ExitCode: 23,
	}}, validation.AlignedVersion)
	issues, err := s.ValidateAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, is := range issues {
		if is.Code == "xray.config_rejected" && is.Source == validation.SourceXray {
			found = true
		}
	}
	if !found {
		t.Fatalf("缺少原生校验 issue: %#v", issues)
	}
}

func TestSyntaxErrorHasPosition(t *testing.T) {
	svc := &ConfigService{}
	_, _, err := svc.Parse([]byte("{\n\"a\":\n}"))
	if err == nil {
		t.Fatal("应失败")
	}
	if _, ok := err.(*UserError); !ok {
		t.Fatalf("应为 UserError，实际 %T", err)
	}
}

func TestJSONRoundTripDeepEqual(t *testing.T) {
	svc := &ConfigService{}
	cfg, source, err := svc.Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	s := NewSession("", cfg, source)
	text, err := s.JSON()
	if err != nil {
		t.Fatal(err)
	}
	v2, err := jsonx.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonx.Equal(source, v2) {
		t.Fatalf("往返不等价:\n%s", text)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
