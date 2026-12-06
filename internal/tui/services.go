package tui

import "XrayForge/internal/app"

// 视图类型别名，减少 TUI 文件中的包名前缀。
type ConfigSummary = app.ConfigSummary
type ExportResult = app.ExportResult
type SettingsView = app.SettingsView
type XrayProbeView = app.XrayProbeView

var IsExportConfirmation = app.IsExportConfirmation
