package app

import (
	_ "embed"
	"strings"
	"time"

	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

//go:embed version.txt
var embeddedVersion string

// Version 是当前源码版本，单一来源为 version.txt；发布 tag 时保持一致。
var Version = strings.TrimSpace(embeddedVersion)

// ConfigSummary 是 TUI 使用的配置列表视图，避免表现层依赖 storage。
type ConfigSummary struct {
	ID        string
	Name      string
	Modified  time.Time
	Inbounds  int
	Outbounds int
	Errors    int
	Warnings  int
	Validated bool
}

// SettingsView 是设置页可编辑的三个路径；空串表示未设置。
type SettingsView struct {
	Binary   string
	AssetDir string
	CertDir  string
}

// XrayProbeView 是设置保存后的探测结果。
type XrayProbeView struct {
	Ready   bool
	Version string
	State   string
	Detail  string
}

// ExportResult 与 storage.ExportResult 对应，但不暴露其类型。
type ExportResult struct {
	Unchanged bool
	BackedUp  bool
}

// TrashItem 是回收站列表视图，避免表现层依赖 storage。
type TrashItem struct {
	Key       string
	ID        string
	Name      string
	DeletedAt time.Time
}

// ConfigServiceView 是 TUI 所需的配置管理能力。
type ConfigServiceView interface {
	ListSummaries() ([]ConfigSummary, error)
	Load(id string) (*Session, error)
	Create(name string) (*Session, error)
	ListTemplates() []ConfigTemplate
	CreateFromTemplate(name, templateID string) (*Session, error)
	ImportPath(path string) (*Session, error)
	ImportAndStore(path, name string) (*Session, error)
	Save(*Session) error
	Rename(id, name string) error
	Copy(id, name string) (string, error)
	MoveToTrash(id string) error
	ListTrash() ([]TrashItem, error)
	RestoreFromTrash(key string) (string, error)
	EmptyTrash() error
	ExportView(*Session, string, bool) (ExportResult, error)
	RecordValidation(id string, issues []validation.Issue) error
}

// GenerateKind 是应用向表现层暴露的生成类型；具体实现仍由 xray 包承载。
type GenerateKind string

const (
	GenerateUUID          = GenerateKind(xray.GenerateUUID)
	GenerateX25519Private = GenerateKind(xray.GenerateX25519Private)
	GenerateX25519Public  = GenerateKind(xray.GenerateX25519Public)
	// GenerateVLESSDecryption 生成 VLESS 入站 decryption 参数（xray vlessenc）。
	GenerateVLESSDecryption = GenerateKind(xray.GenerateVLESSDecryption)
	// GenerateVLESSEncryption 生成 VLESS 出站 encryption 参数（xray vlessenc）。
	GenerateVLESSEncryption = GenerateKind(xray.GenerateVLESSEncryption)
)

// SettingsServiceView 是 TUI 所需的设置能力。
type SettingsServiceView interface {
	LoadView() (SettingsView, error)
	SaveView(SettingsView) (XrayProbeView, error)
	SuggestBinary() string
	PrepareSession(*Session)
	Generate(GenerateKind) (string, error)
}
