package app

// NewConfigServiceAdapter 返回供表现层使用的窄接口。
func NewConfigServiceAdapter(inner *ConfigService) ConfigServiceView { return inner }

// NewSettingsServiceAdapter 返回供表现层使用的窄接口。
func NewSettingsServiceAdapter(inner *SettingsService) SettingsServiceView { return inner }
