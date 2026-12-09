package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime/debug"
	"time"

	tea "charm.land/bubbletea/v2"

	"XrayForge/internal/app"
	"XrayForge/internal/logging"
	"XrayForge/internal/storage"
	"XrayForge/internal/tui"
	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

type runOptions struct {
	args      []string
	getenv    func(string) string
	stdout    io.Writer
	stderr    io.Writer
	beforeTUI func()
	skipTUI   bool
}

func printRootHelp(w io.Writer) {
	_, _ = fmt.Fprintln(w, "用法：xrayforge [options] [config.json|config.jsonc]")
	_, _ = fmt.Fprintln(w, "      xrayforge validate [flags] <config.json|config.jsonc>")
	_, _ = fmt.Fprintln(w)
	_, _ = fmt.Fprintln(w, "不带配置路径时打开配置库；带配置路径时直接打开，Ctrl+S 后存入配置库。")
	_, _ = fmt.Fprintln(w, "validate 子命令只校验文件，不写入配置库；运行 xrayforge validate --help 查看其参数与退出码。")
	_, _ = fmt.Fprintln(w)
	_, _ = fmt.Fprintln(w, "选项：")
	_, _ = fmt.Fprintln(w, "  --version    显示版本")
	_, _ = fmt.Fprintln(w, "  -h, --help   显示帮助")
}

func main() {
	os.Exit(run(runOptions{args: os.Args[1:], getenv: os.Getenv, stdout: os.Stdout, stderr: os.Stderr}))
}

func run(opts runOptions) (exitCode int) {
	getenv := opts.getenv
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	stderr := opts.stderr
	if stderr == nil {
		stderr = io.Discard
	}
	stdout := opts.stdout
	if stdout == nil {
		stdout = io.Discard
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	logPath := ""
	logReady := false
	var closeLog io.Closer
	defer func() {
		if closeLog != nil {
			if err := closeLog.Close(); err != nil {
				_, _ = fmt.Fprintf(stderr, "xrayforge: 关闭日志失败: %v\n", err)
			}
		}
	}()
	defer func() {
		if recovered := recover(); recovered != nil {
			detail := validation.Redact(nil, fmt.Sprintf("panic: %v\n%s", recovered, debug.Stack()))
			logger.Error("panic", "detail", detail)
			if logReady {
				_, _ = fmt.Fprintf(stderr, "xrayforge: 内部错误，脱敏堆栈已记录到 %s\n", logPath)
			} else {
				_, _ = fmt.Fprintln(stderr, "xrayforge: 内部错误，且诊断日志不可用")
			}
			exitCode = 1
		}
	}()

	if len(opts.args) > 0 && opts.args[0] == "validate" {
		return runValidate(opts.args[1:], getenv, stdout, stderr)
	}
	if len(opts.args) == 1 && (opts.args[0] == "--help" || opts.args[0] == "-h") {
		printRootHelp(stdout)
		return 0
	}
	if len(opts.args) == 1 && opts.args[0] == "--version" {
		_, _ = fmt.Fprintln(stdout, "xrayforge "+app.Version)
		return 0
	}
	dataDir, err := storage.DataDir()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "xrayforge: %v\n", err)
		return 1
	}
	layout := storage.NewLayout(dataDir)
	if err := layout.Ensure(); err != nil {
		_, _ = fmt.Fprintf(stderr, "xrayforge: %v\n", err)
		return 1
	}

	logPath = layout.LogsDir() + string(os.PathSeparator) + logging.FileName
	logger, closeLog, err = logging.New(layout.LogsDir(), logging.ParseLevel(getenv("XRAYFORGE_LOG_LEVEL")))
	if err != nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
		_, _ = fmt.Fprintf(stderr, "xrayforge: 初始化日志失败: %v\n", err)
	} else {
		logReady = true
	}
	logger.Info("启动", "version", app.Version, "data_dir", dataDir)

	store := storage.NewConfigStore(layout)
	if _, err := store.PurgeTrash(50, 90*24*time.Hour); err != nil {
		_, _ = fmt.Fprintf(stderr, "xrayforge: 清理回收站失败: %v\n", err)
		logger.Warn("清理回收站失败", "err", err)
	}
	configs := app.NewConfigService(store)
	settingsStore := storage.NewSettingsStore(layout)
	settings, settingsErr := settingsStore.Read()
	if settingsErr != nil {
		_, _ = fmt.Fprintf(stderr, "xrayforge: %v\n", settingsErr)
		logger.Warn("读取设置失败", "err", settingsErr)
	}
	binary := getenv("XRAYFORGE_XRAY_BINARY")
	if binary == "" && settings.XrayBinary != nil {
		binary = *settings.XrayBinary
	}
	assetDir := getenv("XRAYFORGE_XRAY_ASSET_DIR")
	if assetDir == "" && settings.XrayAssetDir != nil {
		assetDir = *settings.XrayAssetDir
	}
	certDir := getenv("XRAYFORGE_XRAY_CERT_DIR")
	if certDir == "" && settings.XrayCertDir != nil {
		certDir = *settings.XrayCertDir
	}
	runner := xray.NewRunner(binary)
	runner.AssetDir = assetDir
	runner.CertDir = certDir

	var session *app.Session
	if len(opts.args) > 0 {
		session, err = configs.ImportPath(opts.args[0])
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "导入失败：%v\n", err)
			logger.Error("导入配置失败", "path", opts.args[0], "err", err)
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

	if opts.beforeTUI != nil {
		opts.beforeTUI()
	}
	if opts.skipTUI {
		return 0
	}
	p := tea.NewProgram(root)
	if _, err := p.Run(); err != nil {
		_, _ = fmt.Fprintf(stderr, "xrayforge: %v\n", err)
		logger.Error("运行 TUI 失败", "err", err)
		return 1
	}
	logger.Info("退出")
	return 0
}
