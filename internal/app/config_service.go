package app

import (
	"errors"
	"os"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/serialization"
	"XrayForge/internal/storage"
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
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, &UserError{Path: path, Cause: err, Hint: "检查文件是否存在及是否有读权限"}
	}
	cfg, source, err := s.Parse(text)
	if err != nil {
		return nil, err
	}
	return NewSession("", cfg, source), nil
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
	if err := s.store.Save(session.ID, text); err != nil {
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
	return session, nil
}
