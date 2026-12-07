package storage

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotFound       = errors.New("配置不存在")
	ErrInvalidID      = errors.New("无效配置 ID")
	ErrTrashNotFound  = errors.New("回收站条目不存在")
	ErrIDAlreadyInUse = errors.New("配置 ID 已被占用")
)

const MetaSchema = 1

// ValidationCounts 是最近一次校验的计数快照；storage 不依赖 validation。
type ValidationCounts struct {
	At      *time.Time `json:"at,omitempty"`
	Error   int        `json:"error"`
	Warning int        `json:"warning"`
	Info    int        `json:"info"`
}

// Meta 是 <id>.meta.json 的内容。
type Meta struct {
	Schema         int              `json:"schema"`
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	CreatedAt      time.Time        `json:"created_at"`
	ModifiedAt     time.Time        `json:"modified_at"`
	SourcePath     string           `json:"source_path,omitempty"`
	LastValidation ValidationCounts `json:"last_validation,omitempty"`
}

// Summary 是列表所需的配置摘要。
type Summary struct {
	ID       string
	Name     string
	Meta     Meta
	Modified time.Time
}

// TrashItem 是回收站中的一份配置：<id>-<时间戳> 为唯一键，恢复后 id 不变。
type TrashItem struct {
	Key       string
	ID        string
	Name      string
	DeletedAt time.Time
}

// ConfigStore 管理 <id>.json、<id>.meta.json 与 trash/。
type ConfigStore struct {
	layout *Layout
	now    func() time.Time
}

func NewConfigStore(layout *Layout) *ConfigStore {
	return &ConfigStore{layout: layout, now: time.Now}
}

// SetClock 仅供测试注入时间。
func (s *ConfigStore) SetClock(now func() time.Time) { s.now = now }

func NewID() (string, error) {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func validID(id string) bool {
	if len(id) != 12 {
		return false
	}
	for _, r := range id {
		if (r < '0' || r > '9') && (r < 'a' || r > 'z') {
			return false
		}
	}
	return true
}

func (s *ConfigStore) Save(id string, data []byte) error {
	if !validID(id) {
		return ErrInvalidID
	}
	if err := s.layout.Ensure(); err != nil {
		return err
	}
	if err := WriteAtomic(s.layout.ConfigPath(id), data, 0o600); err != nil {
		return err
	}
	meta, err := s.readMeta(id)
	if err != nil {
		meta = s.newMeta(id, id, "")
	}
	meta.ModifiedAt = s.now()
	return s.writeMeta(meta)
}

// SaveWithMeta 保存内容并保留/更新显示名、来源与校验计数。
func (s *ConfigStore) SaveWithMeta(id string, data []byte, mutate func(*Meta)) (Meta, error) {
	if !validID(id) {
		return Meta{}, ErrInvalidID
	}
	if err := s.layout.Ensure(); err != nil {
		return Meta{}, err
	}
	meta, err := s.readMeta(id)
	if err != nil {
		meta = s.newMeta(id, id, "")
	}
	if mutate != nil {
		mutate(&meta)
	}
	meta.Schema = MetaSchema
	meta.ID = id
	meta.ModifiedAt = s.now()
	if err := WriteAtomic(s.layout.ConfigPath(id), data, 0o600); err != nil {
		return Meta{}, err
	}
	if err := s.writeMeta(meta); err != nil {
		return Meta{}, err
	}
	return meta, nil
}

func (s *ConfigStore) Load(id string) ([]byte, error) {
	if !validID(id) {
		return nil, ErrInvalidID
	}
	data, err := os.ReadFile(s.layout.ConfigPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return data, err
}

// Create 写入新配置与元数据，返回新 ID。
func (s *ConfigStore) Create(name string, data []byte) (string, Meta, error) {
	id, err := NewID()
	if err != nil {
		return "", Meta{}, err
	}
	meta := s.newMeta(id, name, "")
	if _, err := s.SaveWithMeta(id, data, func(m *Meta) { *m = meta }); err != nil {
		return "", Meta{}, err
	}
	return id, meta, nil
}

// ImportText 复制外部内容；调用方负责先解析校验语法。
func (s *ConfigStore) ImportText(name, sourcePath string, data []byte) (string, Meta, error) {
	id, err := NewID()
	if err != nil {
		return "", Meta{}, err
	}
	meta := s.newMeta(id, name, sourcePath)
	if _, err := s.SaveWithMeta(id, data, func(m *Meta) { *m = meta }); err != nil {
		_ = os.Remove(s.layout.ConfigPath(id))
		_ = os.Remove(s.layout.MetaPath(id))
		return "", Meta{}, err
	}
	return id, meta, nil
}

func (s *ConfigStore) Copy(id string) (string, Meta, error) {
	data, err := s.Load(id)
	if err != nil {
		return "", Meta{}, err
	}
	original, err := s.readMeta(id)
	if err != nil {
		original = s.newMeta(id, id, "")
	}
	return s.Create(original.Name+" 副本", data)
}

func (s *ConfigStore) Rename(id, name string) (Meta, error) {
	if !validID(id) {
		return Meta{}, ErrInvalidID
	}
	if _, err := s.Load(id); err != nil {
		return Meta{}, err
	}
	meta, err := s.readMeta(id)
	if err != nil {
		meta = s.newMeta(id, id, "")
	}
	meta.Name = name
	meta.ModifiedAt = s.now()
	return meta, s.writeMeta(meta)
}

// MoveToTrash 把配置与元数据一起移入 trash；时间戳避免同名覆盖。
func (s *ConfigStore) MoveToTrash(id string) error {
	if !validID(id) {
		return ErrInvalidID
	}
	if err := s.layout.Ensure(); err != nil {
		return err
	}
	if _, err := s.Load(id); err != nil {
		return err
	}
	stamp := s.now().Format("20060107-150405.000000000")
	base := id + "-" + stamp
	for attempt := 1; ; attempt++ {
		if _, err := os.Stat(filepath.Join(s.layout.TrashDir(), base+".json")); errors.Is(err, os.ErrNotExist) {
			break
		}
		base = id + "-" + stamp + "-" + strconv.Itoa(attempt)
	}
	for _, item := range []struct {
		source string
		suffix string
	}{
		{s.layout.ConfigPath(id), ".json"},
		{s.layout.MetaPath(id), ".meta.json"},
	} {
		if _, err := os.Stat(item.source); errors.Is(err, os.ErrNotExist) {
			continue
		}
		target := filepath.Join(s.layout.TrashDir(), base+item.suffix)
		if err := os.Rename(item.source, target); err != nil {
			return fmt.Errorf("移入回收站: %w", err)
		}
	}
	return nil
}

// List 扫描配置内容文件，显式排除 *.meta.json。
func (s *ConfigStore) List() ([]Summary, error) {
	entries, err := os.ReadDir(s.layout.ConfigsDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Summary
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".meta.json") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if !validID(id) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		meta, err := s.readMeta(id)
		if err != nil {
			meta = s.newMeta(id, id, "")
			_ = s.writeMeta(meta)
		}
		out = append(out, Summary{ID: id, Name: meta.Name, Meta: meta, Modified: info.ModTime()})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Modified.Equal(out[j].Modified) {
			return out[i].Name < out[j].Name
		}
		return out[i].Modified.After(out[j].Modified)
	})
	return out, nil
}

func (s *ConfigStore) ReadMeta(id string) (Meta, error) {
	if !validID(id) {
		return Meta{}, ErrInvalidID
	}
	meta, err := s.readMeta(id)
	if err != nil {
		return s.newMeta(id, id, ""), err
	}
	return meta, nil
}

func (s *ConfigStore) writeMeta(meta Meta) error {
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return WriteAtomic(s.layout.MetaPath(meta.ID), data, 0o600)
}

func (s *ConfigStore) readMeta(id string) (Meta, error) {
	data, err := os.ReadFile(s.layout.MetaPath(id))
	if err != nil {
		return Meta{}, err
	}
	var meta Meta
	if err := json.Unmarshal(data, &meta); err != nil || meta.ID == "" {
		return Meta{}, fmt.Errorf("元数据损坏: %w", err)
	}
	if meta.Schema == 0 {
		meta.Schema = MetaSchema
	}
	return meta, nil
}

func (s *ConfigStore) newMeta(id, name, sourcePath string) Meta {
	now := s.now()
	if strings.TrimSpace(name) == "" {
		name = id
	}
	return Meta{
		Schema: MetaSchema, ID: id, Name: name,
		CreatedAt: now, ModifiedAt: now, SourcePath: sourcePath,
	}
}

// PurgeTrash 保留最近 maxEntries 份且不超过 maxAge；返回删除的文件数。
func (s *ConfigStore) PurgeTrash(maxEntries int, maxAge time.Duration) (int, error) {
	entries, err := os.ReadDir(s.layout.TrashDir())
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	type item struct {
		base    string
		paths   []string
		modTime time.Time
	}
	groups := map[string]*item{}
	now := s.now()
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		base := strings.TrimSuffix(strings.TrimSuffix(name, ".meta.json"), ".json")
		info, err := entry.Info()
		if err != nil {
			continue
		}
		group := groups[base]
		if group == nil {
			group = &item{base: base, modTime: info.ModTime()}
			groups[base] = group
		}
		group.paths = append(group.paths, filepath.Join(s.layout.TrashDir(), name))
		if info.ModTime().After(group.modTime) {
			group.modTime = info.ModTime()
		}
	}
	var files []*item
	for _, group := range groups {
		files = append(files, group)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].modTime.After(files[j].modTime) })
	removed := 0
	for i, file := range files {
		expired := maxAge > 0 && now.Sub(file.modTime) > maxAge
		overCount := maxEntries >= 0 && i >= maxEntries
		if !expired && !overCount {
			continue
		}
		for _, path := range file.paths {
			if err := os.Remove(path); err == nil {
				removed++
			}
		}
	}
	return removed, nil
}

func validTrashKey(key string) bool {
	if len(key) < 14 || !validID(key[:12]) || key[12] != '-' {
		return false
	}
	for _, r := range key[13:] {
		if (r < '0' || r > '9') && r != '-' && r != '.' {
			return false
		}
	}
	return true
}

// ListTrash 列出回收站中的配置，按删除时间倒序。
func (s *ConfigStore) ListTrash() ([]TrashItem, error) {
	entries, err := os.ReadDir(s.layout.TrashDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	type group struct {
		key      string
		modTime  time.Time
		hasJSON  bool
		metaPath string
	}
	groups := map[string]*group{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		var g *group
		switch {
		case strings.HasSuffix(name, ".meta.json"):
			base := strings.TrimSuffix(name, ".meta.json")
			g = groups[base]
			if g == nil {
				g = &group{key: base}
				groups[base] = g
			}
			g.metaPath = filepath.Join(s.layout.TrashDir(), name)
		case strings.HasSuffix(name, ".json"):
			base := strings.TrimSuffix(name, ".json")
			g = groups[base]
			if g == nil {
				g = &group{key: base}
				groups[base] = g
			}
			g.hasJSON = true
		default:
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(g.modTime) {
			g.modTime = info.ModTime()
		}
	}
	var out []TrashItem
	for _, g := range groups {
		if !g.hasJSON || len(g.key) < 12 || !validID(g.key[:12]) {
			continue
		}
		id := g.key[:12]
		name := id
		if g.metaPath != "" {
			if data, err := os.ReadFile(g.metaPath); err == nil {
				var meta Meta
				if json.Unmarshal(data, &meta) == nil && meta.Name != "" {
					name = meta.Name
				}
			}
		}
		out = append(out, TrashItem{Key: g.key, ID: id, Name: name, DeletedAt: g.modTime})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DeletedAt.After(out[j].DeletedAt) })
	return out, nil
}

// RestoreFromTrash 恢复单份配置：原 id 保持不变；若该 id 已被占用则拒绝，避免覆盖。
func (s *ConfigStore) RestoreFromTrash(key string) (string, error) {
	// key 来自界面传入的文件名，必须严格约束为 <12位id>-<时间戳[-序号]>，防止路径穿越。
	if !validTrashKey(key) {
		return "", ErrTrashNotFound
	}
	id := key[:12]
	if _, err := os.Stat(s.layout.ConfigPath(id)); err == nil {
		return "", ErrIDAlreadyInUse
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := s.layout.Ensure(); err != nil {
		return "", err
	}
	pairs := []struct{ suffix, dest string }{
		{".json", s.layout.ConfigPath(id)},
		{".meta.json", s.layout.MetaPath(id)},
	}
	type movedFile struct{ source, dest string }
	var moved []movedFile
	for _, pair := range pairs {
		source := filepath.Join(s.layout.TrashDir(), key+pair.suffix)
		if _, err := os.Stat(source); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err := os.Rename(source, pair.dest); err != nil {
			for i := len(moved) - 1; i >= 0; i-- {
				_ = os.Rename(moved[i].dest, moved[i].source)
			}
			return "", fmt.Errorf("恢复回收站配置: %w", err)
		}
		moved = append(moved, movedFile{source: source, dest: pair.dest})
	}
	if _, err := s.Load(id); err != nil {
		return "", fmt.Errorf("配置已恢复到 %s，但读取失败: %w", id, err)
	}
	return id, nil
}

func (s *ConfigStore) EmptyTrash() error {
	entries, err := os.ReadDir(s.layout.TrashDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if err := os.RemoveAll(filepath.Join(s.layout.TrashDir(), entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
