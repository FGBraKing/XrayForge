package app

import (
	"context"

	"XrayForge/internal/storage"
	"XrayForge/internal/xray"
)

// SettingsService 组合设置持久化与 Xray 探测；TUI 只依赖该用例层。
type SettingsService struct {
	store  *storage.SettingsStore
	runner *xray.Runner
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
	return XrayProbeView{Ready: version != "", Version: version, Detail: probe.Detail}, err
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
