package app

import (
	"context"
	"errors"

	"XrayForge/internal/storage"
	"XrayForge/internal/xray"
)

// SettingsService 组合设置持久化与 Xray 探测；TUI 只依赖该用例层。
type SettingsService struct {
	store   *storage.SettingsStore
	runner  *xray.Runner
	version string
}

func NewSettingsService(store *storage.SettingsStore, runner *xray.Runner) *SettingsService {
	if runner == nil {
		runner = xray.NewRunner("")
	}
	return &SettingsService{store: store, runner: runner}
}

func (s *SettingsService) Load() (storage.Settings, error) {
	if s.store == nil {
		return storage.DefaultSettings(), nil
	}
	return s.store.Read()
}

func (s *SettingsService) Save(settings storage.Settings) (xray.ProbeResult, error) {
	if s.store != nil {
		if err := s.store.Write(settings); err != nil {
			return xray.ProbeResult{}, err
		}
	}
	s.apply(settings)
	return xray.Probe(context.Background(), s.runner.Binary), nil
}

// ApplyToRunner 按当前设置更新 Runner，并返回探测结果。
func (s *SettingsService) ApplyToRunner(settings storage.Settings) xray.ProbeResult {
	s.apply(settings)
	return xray.Probe(context.Background(), s.runner.Binary)
}

func (s *SettingsService) Runner() *xray.Runner { return s.runner }

// RememberVersion 缓存启动/设置保存时探测到的版本，避免每次打开配置都阻塞 UI。
func (s *SettingsService) RememberVersion(version string) { s.version = version }

// PrepareSession 为从配置库打开的会话接入原生校验器。
func (s *SettingsService) PrepareSession(session *Session) {
	if session == nil || s.runner == nil {
		return
	}
	session.SetNativeChecker(NewNativeAdapter(s.runner), s.version)
}

// Generate 调用 Xray 原生值生成子命令；TUI 不直接接触 xray 包。
func (s *SettingsService) Generate(kind GenerateKind) (string, error) {
	if s.runner == nil {
		return "", &UserError{
			Path:  "值生成",
			Cause: errors.New("尚未配置 Xray 运行器"),
			Hint:  "按 , 设置 Xray 二进制路径后重试",
		}
	}
	value, err := s.runner.Generate(context.Background(), xray.GenerateKind(kind))
	if err != nil {
		return "", &UserError{
			Path:  "值生成",
			Cause: err,
			Hint:  "检查 , 中的 Xray 路径与执行权限；也可手工填写该字段",
		}
	}
	return value, nil
}

// SuggestBinary 只给出 PATH 中的候选路径，是否采用由用户在设置页确认。
func (s *SettingsService) SuggestBinary() string {
	if s.runner == nil || s.runner.Binary != "" {
		return ""
	}
	resolved, err := xray.ResolveBinary("xray")
	if err != nil {
		return ""
	}
	return resolved
}

func (s *SettingsService) LoadView() (SettingsView, error) {
	settings, err := s.Load()
	if err != nil {
		return SettingsView{}, err
	}
	return SettingsView{
		Binary:   stringValue(settings.XrayBinary),
		AssetDir: stringValue(settings.XrayAssetDir),
		CertDir:  stringValue(settings.XrayCertDir),
	}, nil
}

func (s *SettingsService) SaveView(view SettingsView) (XrayProbeView, error) {
	settings := storage.Settings{
		XrayBinary:   stringPtrOrNil(view.Binary),
		XrayAssetDir: stringPtrOrNil(view.AssetDir),
		XrayCertDir:  stringPtrOrNil(view.CertDir),
	}
	probe, err := s.Save(settings)
	version := DetectedVersion(probe)
	if err == nil {
		s.version = version
	}
	return XrayProbeView{
		Ready: version != "", Version: version, State: probe.State.String(), Detail: probe.Detail,
	}, err
}

func stringPtrOrNil(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func (s *SettingsService) apply(settings storage.Settings) {
	s.runner.Binary = stringValue(settings.XrayBinary)
	s.runner.AssetDir = stringValue(settings.XrayAssetDir)
	s.runner.CertDir = stringValue(settings.XrayCertDir)
}

func stringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// DetectedVersion 返回 ready 状态的版本字符串，否则为空。
func DetectedVersion(probe xray.ProbeResult) string {
	if probe.State != xray.StateReady {
		return ""
	}
	return probe.Version.String()
}
