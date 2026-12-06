package app

import (
	"context"
	"path/filepath"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
	"XrayForge/internal/validation"
)

// ItemID 用条目自身指针标识，列表排序或删除不会让快照错位。
type ItemID struct {
	Kind    string
	Inbound *domain.Inbound
}

// Session 持有当前配置的唯一工作副本与条目快照。
type Session struct {
	ID      string
	Working *domain.Config
	Dirty   bool

	source       jsonx.Value
	sourcePath   string
	snapshots    map[ItemID]jsonx.Value
	outSnapshots map[*domain.Outbound]jsonx.Value
	engine       *validation.Engine
	native       validation.NativeChecker
	version      string
}

func NewSession(id string, cfg *domain.Config, source jsonx.Value) *Session {
	return &Session{
		ID: id, Working: cfg, source: source,
		snapshots:    make(map[ItemID]jsonx.Value),
		outSnapshots: make(map[*domain.Outbound]jsonx.Value),
		engine:       validation.NewEngine(),
	}
}

func (s *Session) SetNativeChecker(checker validation.NativeChecker, detectedVersion string) {
	s.native = checker
	s.version = detectedVersion
}

// SnapshotInbound 在进入入站表单时保存当前值树。
func (s *Session) SnapshotInbound(index int) {
	if index < 0 || index >= len(s.Working.Inbounds) {
		return
	}
	in := s.Working.Inbounds[index]
	id := ItemID{Kind: "inbound", Inbound: in}
	if _, exists := s.snapshots[id]; exists {
		return
	}
	v, err := serialization.EncodeInbound(in)
	if err != nil {
		return
	}
	s.snapshots[id] = v
}

// SnapshotOutbound 保存出站条目快照。
func (s *Session) SnapshotOutbound(index int) {
	if index < 0 || index >= len(s.Working.Outbounds) {
		return
	}
	out := s.Working.Outbounds[index]
	if _, exists := s.outSnapshots[out]; exists {
		return
	}
	v, err := serialization.EncodeOutbound(out)
	if err == nil {
		s.outSnapshots[out] = v
	}
}

// RestoreOutbound 还原出站条目，排序/移动不影响指针键。
func (s *Session) RestoreOutbound(index int) bool {
	if index < 0 || index >= len(s.Working.Outbounds) {
		return false
	}
	out := s.Working.Outbounds[index]
	snapshot, ok := s.outSnapshots[out]
	if !ok {
		return false
	}
	original, err := serialization.DecodeOutbound(snapshot)
	if err != nil {
		return false
	}
	s.Working.Outbounds[index] = original
	delete(s.outSnapshots, out)
	s.outSnapshots[original] = snapshot
	s.Dirty = true
	return true
}

// RestoreInbound 还原进入表单时的深拷贝快照。
func (s *Session) RestoreInbound(index int) bool {
	if index < 0 || index >= len(s.Working.Inbounds) {
		return false
	}
	id := ItemID{Kind: "inbound", Inbound: s.Working.Inbounds[index]}
	snapshot, ok := s.snapshots[id]
	if !ok {
		return false
	}
	original, err := serialization.DecodeInbound(snapshot)
	if err != nil {
		return false
	}
	s.Working.Inbounds[index] = original
	s.snapshots[ItemID{Kind: "inbound", Inbound: original}] = snapshot
	s.Dirty = true
	return true
}

// MarkDirty 由表单在用户修改后调用。
func (s *Session) MarkDirty() { s.Dirty = true }

func (s *Session) SetSourcePath(path string) { s.sourcePath = path }

func (s *Session) SourcePath() string { return s.sourcePath }

func (s *Session) defaultName() string {
	if s.sourcePath != "" {
		return filepath.Base(s.sourcePath)
	}
	if s.ID != "" {
		return s.ID
	}
	return "未命名配置"
}

func (s *Session) JSON() ([]byte, error) {
	v, err := serialization.Encode(s.Working)
	if err != nil {
		return nil, err
	}
	return jsonx.Stringify(v), nil
}

func (s *Session) ValidateLocal() []validation.Issue {
	return s.engine.ValidateLocal(s.Working)
}

func (s *Session) ValidateAll(ctx context.Context) ([]validation.Issue, error) {
	text, err := s.JSON()
	if err != nil {
		return nil, err
	}
	opts := validation.Options{
		Native: s.native, NativeText: text, DetectedVersion: s.version,
	}
	return s.engine.Validate(ctx, s.Working, opts), nil
}

func (s *Session) markSaved() {
	s.Dirty = false
	s.snapshots = make(map[ItemID]jsonx.Value)
	s.outSnapshots = make(map[*domain.Outbound]jsonx.Value)
}
