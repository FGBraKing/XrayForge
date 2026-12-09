package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/logging"
	"XrayForge/internal/storage"
	"XrayForge/internal/tui"
	"XrayForge/internal/xray"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("xrayforge " + app.Version)
		return 0
	}
	dataDir, err := storage.DataDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: %v\n", err)
		return 1
	}
	layout := storage.NewLayout(dataDir)
	if err := layout.Ensure(); err != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: %v\n", err)
		return 1
	}

	logger, closeLog, logErr := logging.New(layout.LogsDir(), logging.ParseLevel(os.Getenv("XRAYFORGE_LOG_LEVEL")))
	if logErr != nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
		fmt.Fprintf(os.Stderr, "xrayforge: 初始化日志失败: %v\n", logErr)
	} else {
		defer func() {
			if err := closeLog.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "xrayforge: 关闭日志失败: %v\n", err)
			}
		}()
	}
	logger.Info("启动", "version", app.Version, "data_dir", dataDir)

	store := storage.NewConfigStore(layout)
	if _, err := store.PurgeTrash(50, 90*24*time.Hour); err != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: 清理回收站失败: %v\n", err)
		logger.Warn("清理回收站失败", "err", err)
	}
	configs := app.NewConfigService(store)
	settingsStore := storage.NewSettingsStore(layout)
	settings, settingsErr := settingsStore.Read()
	if settingsErr != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: %v\n", settingsErr)
		logger.Warn("读取设置失败", "err", settingsErr)
	}
	binary := os.Getenv("XRAYFORGE_XRAY_BINARY")
	if binary == "" && settings.XrayBinary != nil {
		binary = *settings.XrayBinary
	}
	assetDir := os.Getenv("XRAYFORGE_XRAY_ASSET_DIR")
	if assetDir == "" && settings.XrayAssetDir != nil {
		assetDir = *settings.XrayAssetDir
	}
	certDir := os.Getenv("XRAYFORGE_XRAY_CERT_DIR")
	if certDir == "" && settings.XrayCertDir != nil {
		certDir = *settings.XrayCertDir
	}
	runner := xray.NewRunner(binary)
	runner.AssetDir = assetDir
	runner.CertDir = certDir

	var session *app.Session
	if len(os.Args) > 1 {
		session, err = configs.ImportPath(os.Args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "导入失败：%v\n", err)
			logger.Error("导入配置失败", "path", os.Args[1], "err", err)
			return 1
		}
	}

	var root *tui.App
	if session == nil {
		root = tui.NewEmptyApp()
	} else {
		root = tui.NewApp(session)
		detected := ""
		if probe := xray.Probe(context.Background(), binary); probe.State == xray.StateReady {
			detected = probe.Version.String()
		}
		session.SetNativeChecker(app.NewNativeAdapter(runner), detected)
	}
	root.SetSaveFunc(func(s *app.Session) error {
		return configs.Save(s)
	})
	root.SetConfigService(app.NewConfigServiceAdapter(configs))
	settingsService := app.NewSettingsService(settingsStore, runner)
	root.SetSettingsService(app.NewSettingsServiceAdapter(settingsService))
	if probe := xray.Probe(context.Background(), runner.Binary); probe.State == xray.StateReady {
		settingsService.RememberVersion(probe.Version.String())
		root.SetXrayStatus("Xray: 可用 (" + probe.Version.String() + ")")
		logger.Info("Xray 探测", "state", probe.State.String(), "version", probe.Version.String())
	} else {
		root.SetXrayStatus("Xray: 未就绪（按 , 设置）")
		logger.Info("Xray 探测", "state", probe.State.String(), "detail", probe.Detail)
	}

	p := tea.NewProgram(root)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "xrayforge: %v\n", err)
		logger.Error("运行 TUI 失败", "err", err)
		return 1
	}
	logger.Info("退出")
	return 0
}
