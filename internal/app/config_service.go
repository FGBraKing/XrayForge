package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
	"XrayForge/internal/storage"
	"XrayForge/internal/validation"
)

type ConfigService struct {
	store *storage.ConfigStore
}

func NewConfigService(store *storage.ConfigStore) *ConfigService {
	return &ConfigService{store: store}
}

// Parse 解析并解码外部配置文本；语法错误转为带行列的 UserError。
func (s *ConfigService) Parse(text []byte) (*domain.Config, jsonx.Value, error) {
	v, err := jsonx.Parse(text)
	if err != nil {
		var se *jsonx.SyntaxError
		if errors.As(err, &se) {
			return nil, nil, &UserError{
				Path:  "导入文件",
				Cause: se,
				Hint:  "JSONC 支持 //、/* */、# 注释，但不支持尾逗号与单引号",
			}
		}
		return nil, nil, &UserError{Path: "导入文件", Cause: err}
	}
	cfg, err := serialization.Decode(v)
	if err != nil {
		return nil, nil, &UserError{Path: "$", Cause: err}
	}
	return cfg, v, nil
}

// ParseSession 是 Parse 的便捷入口，直接建立会话。
func (s *ConfigService) ParseSession(text []byte) (*Session, error) {
	cfg, source, err := s.Parse(text)
	if err != nil {
		return nil, err
	}
	return NewSession("", cfg, source), nil
}

func (s *ConfigService) ImportPath(path string) (*Session, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".json" && ext != ".jsonc" {
		return nil, &UserError{Path: path, Cause: errors.New("首版只支持 JSON / JSONC 文件"), Hint: "请先将 YAML/TOML 转为 Xray JSON 配置"}
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, &UserError{Path: path, Cause: err, Hint: "检查文件是否存在及是否有读权限"}
	}
	cfg, source, err := s.Parse(text)
	if err != nil {
		return nil, err
	}
	session := NewSession("", cfg, source)
	session.sourcePath = path
	return session, nil
}

// ImportAndStore 解析外部文件并复制进配置库；原文件保持不动。
func (s *ConfigService) ImportAndStore(path, name string) (*Session, error) {
	session, err := s.ImportPath(path)
	if err != nil {
		return nil, err
	}
	text, err := session.JSON()
	if err != nil {
		return nil, &UserError{Path: path, Cause: err}
	}
	if name == "" {
		name = filepath.Base(path)
	}
	id, _, err := s.store.ImportText(name, path, text)
	if err != nil {
		return nil, &UserError{Path: "配置文件", Cause: err}
	}
	session.ID = id
	return session, nil
}

func (s *ConfigService) Create(name string) (*Session, error) {
	text := []byte("{\n  \"inbounds\": [],\n  \"outbounds\": []\n}\n")
	cfg, source, err := s.Parse(text)
	if err != nil {
		return nil, err
	}
	id, _, err := s.store.Create(name, text)
	if err != nil {
		return nil, &UserError{Path: "配置文件", Cause: err}
	}
	session := NewSession(id, cfg, source)
	session.Dirty = false
	return session, nil
}

func (s *ConfigService) Save(session *Session) error {
	if s.store == nil {
		return &UserError{Path: "$", Cause: errors.New("存储未配置")}
	}
	text, err := session.JSON()
	if err != nil {
		return &UserError{Path: "$", Cause: err, Hint: "检查配置结构是否完整"}
	}
	if session.ID == "" {
		id, err := storage.NewID()
		if err != nil {
			return &UserError{Path: "$", Cause: err}
		}
		session.ID = id
	}
	counts := countIssues(session.ValidateLocal())
	_, err = s.store.SaveWithMeta(session.ID, text, func(meta *storage.Meta) {
		if meta.Name == "" {
			meta.Name = session.defaultName()
		}
		meta.SourcePath = session.sourcePath
		meta.LastValidation = counts
	})
	if err != nil {
		return &UserError{Path: "配置文件", Cause: err, Hint: "检查磁盘空间与目录权限"}
	}
	session.markSaved()
	return nil
}

func (s *ConfigService) Load(id string) (*Session, error) {
	text, err := s.store.Load(id)
	if err != nil {
		return nil, &UserError{Path: id, Cause: err}
	}
	cfg, source, err := s.Parse(text)
	if err != nil {
		return nil, err
	}
	session := NewSession(id, cfg, source)
	if meta, err := s.store.ReadMeta(id); err == nil {
		session.sourcePath = meta.SourcePath
	}
	return session, nil
}

func (s *ConfigService) List() ([]storage.Summary, error) {
	if s.store == nil {
		return nil, nil
	}
	return s.store.List()
}

func (s *ConfigService) ListSummaries() ([]ConfigSummary, error) {
	items, err := s.List()
	if err != nil {
		return nil, err
	}
	out := make([]ConfigSummary, 0, len(items))
	for _, item := range items {
		summary := ConfigSummary{
			ID: item.ID, Name: item.Name, Modified: item.Modified,
			Errors: item.Meta.LastValidation.Error, Warnings: item.Meta.LastValidation.Warning,
			Validated: item.Meta.LastValidation.At != nil,
		}
		if data, err := s.store.Load(item.ID); err == nil {
			if cfg, _, err := s.Parse(data); err == nil {
				summary.Inbounds = len(cfg.Inbounds)
				summary.Outbounds = len(cfg.Outbounds)
			}
		}
		out = append(out, summary)
	}
	return out, nil
}

// SummariesWithLocalValidation 用于未保存会话之外的列表问题计数；
// 已保存计数直接来自 meta，本方法不额外解析全部文件。
func (s *ConfigService) DefaultName(session *Session) string { return session.defaultName() }

func (s *ConfigService) Rename(id, name string) error {
	_, err := s.store.Rename(id, name)
	return err
}

// Copy 创建副本并按用户输入重命名；名称为空时沿用存储层默认名。
func (s *ConfigService) Copy(id, name string) (string, error) {
	newID, _, err := s.store.Copy(id)
	if err != nil {
		return "", err
	}
	if name != "" {
		if _, err := s.store.Rename(newID, name); err != nil {
			return newID, err
		}
	}
	return newID, nil
}

func (s *ConfigService) MoveToTrash(id string) error {
	return s.store.MoveToTrash(id)
}

// ListTrash 返回回收站列表视图；存储未配置时返回空列表。
func (s *ConfigService) ListTrash() ([]TrashItem, error) {
	if s.store == nil {
		return nil, nil
	}
	items, err := s.store.ListTrash()
	if err != nil {
		return nil, err
	}
	out := make([]TrashItem, 0, len(items))
	for _, item := range items {
		out = append(out, TrashItem{Key: item.Key, ID: item.ID, Name: item.Name, DeletedAt: item.DeletedAt})
	}
	return out, nil
}

// RestoreFromTrash 恢复单份配置，返回恢复后的原 id。
func (s *ConfigService) RestoreFromTrash(key string) (string, error) {
	if s.store == nil {
		return "", storage.ErrTrashNotFound
	}
	id, err := s.store.RestoreFromTrash(key)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *ConfigService) EmptyTrash() error {
	if s.store == nil {
		return nil
	}
	return s.store.EmptyTrash()
}

func (s *ConfigService) Export(session *Session, path string, overwrite bool) (storage.ExportResult, error) {
	text, err := session.JSON()
	if err != nil {
		return storage.ExportResult{}, err
	}
	result, err := storage.ExportFile(path, text, overwrite)
	return result, err
}

func (s *ConfigService) ExportView(session *Session, path string, overwrite bool) (ExportResult, error) {
	result, err := s.Export(session, path, overwrite)
	return ExportResult{Unchanged: result.Unchanged, BackedUp: result.BackedUp}, err
}

var ErrExportConfirmation = storage.ErrExportConfirmation

func IsExportConfirmation(err error) bool {
	return errors.Is(err, ErrExportConfirmation)
}

func (s *ConfigService) RecordValidation(id string, issues []validation.Issue) error {
	if id == "" {
		return nil
	}
	data, err := s.store.Load(id)
	if err != nil {
		return err
	}
	counts := countIssues(issues)
	_, err = s.store.SaveWithMeta(id, data, func(m *storage.Meta) {
		m.LastValidation = counts
	})
	return err
}

func countIssues(issues []validation.Issue) storage.ValidationCounts {
	now := time.Now()
	counts := storage.ValidationCounts{At: &now}
	for _, issue := range issues {
		switch issue.Severity {
		case validation.SeverityError:
			counts.Error++
		case validation.SeverityWarning:
			counts.Warning++
		default:
			counts.Info++
		}
	}
	return counts
}
