package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"XrayForge/internal/app"
	"XrayForge/internal/jsonx"
	"XrayForge/internal/storage"
	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

const (
	exitValidateOK     = 0
	exitValidateIssues = 1
	exitValidateUsage  = 2
	exitValidateNative = 3
)

type validateOptions struct {
	native        bool
	xrayBinary    string
	assetDir      string
	certDir       string
	jsonOutput    bool
	failOnWarning bool
}

type validateIssueJSON struct {
	Severity   string `json:"severity"`
	Code       string `json:"code"`
	Path       string `json:"path"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
	Source     string `json:"source"`
	Downgraded bool   `json:"downgraded"`
}

type validateReport struct {
	File    string              `json:"file"`
	Valid   bool                `json:"valid"`
	Summary validateSummary     `json:"summary"`
	Issues  []validateIssueJSON `json:"issues"`
}

type validateSummary struct {
	Error   int `json:"error"`
	Warning int `json:"warning"`
	Info    int `json:"info"`
}

func runValidate(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	return runValidateWithTimeout(args, getenv, stdout, stderr, 0)
}

func runValidateWithTimeout(args []string, getenv func(string) string, stdout, stderr io.Writer, nativeTimeout time.Duration) int {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "用法：xrayforge validate [flags] <config.json|config.jsonc>")
		fs.PrintDefaults()
	}
	var opts validateOptions
	fs.BoolVar(&opts.native, "native", false, "追加 Xray 原生校验")
	fs.StringVar(&opts.xrayBinary, "xray", "", "Xray 可执行文件路径或命令名")
	fs.StringVar(&opts.assetDir, "asset-dir", "", "geoip/geosite 资产目录")
	fs.StringVar(&opts.certDir, "cert-dir", "", "证书目录")
	fs.BoolVar(&opts.jsonOutput, "json", false, "输出 JSON 结果")
	fs.BoolVar(&opts.failOnWarning, "fail-on-warning", false, "存在 warning 时返回 1（info 不触发）")
	if err := fs.Parse(args); err != nil {
		return exitValidateUsage
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return exitValidateUsage
	}
	path := fs.Arg(0)

	settings := storage.DefaultSettings()
	if opts.native {
		if home, err := os.UserHomeDir(); err == nil {
			store := storage.NewSettingsStore(storage.NewLayout(home + "/.xrayforge"))
			loaded, err := store.ReadReadOnly()
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "xrayforge: 读取设置失败，已忽略：%v\n", err)
			} else {
				settings = loaded
			}
		}
	}
	binary := firstNonEmpty(opts.xrayBinary, getenv("XRAYFORGE_XRAY_BINARY"), stringPtr(settings.XrayBinary))
	if binary == "" && opts.native {
		if resolved, err := xray.ResolveBinary("xray"); err == nil {
			binary = resolved
		}
	}
	assetDir := firstNonEmpty(opts.assetDir, getenv("XRAYFORGE_XRAY_ASSET_DIR"), stringPtr(settings.XrayAssetDir))
	certDir := firstNonEmpty(opts.certDir, getenv("XRAYFORGE_XRAY_CERT_DIR"), stringPtr(settings.XrayCertDir))

	text, err := os.ReadFile(path)
	if err != nil {
		issue := validateIssueJSON{
			Severity: "error", Code: "cli.read_error", Path: path,
			Message: "无法读取配置文件：" + err.Error(), Suggestion: "检查路径与读权限", Source: "cli",
		}
		return writeValidateReport(stdout, stderr, opts, validateReport{
			File: path, Valid: false, Summary: validateSummary{Error: 1}, Issues: []validateIssueJSON{issue},
		}, exitValidateUsage, err)
	}

	service := app.NewConfigService(nil)
	session, parseErr := service.ParseSession(text)
	var issues []validation.Issue
	if parseErr != nil {
		message := parseErr.Error()
		var syntax *jsonx.SyntaxError
		if errors.As(parseErr, &syntax) {
			path = fmt.Sprintf("%s:%d:%d", path, syntax.Line, syntax.Col)
		}
		issues = []validation.Issue{{
			Severity: validation.SeverityError, Code: "structure.syntax", Path: path,
			Message: message, Suggestion: "修正 JSON/JSONC 语法；支持 //、/* */、# 注释，不支持尾逗号与单引号",
			Source: validation.SourceStructural,
		}}
	} else if opts.native {
		runner := xray.NewRunner(binary)
		runner.Timeout = nativeTimeout
		runner.AssetDir = assetDir
		runner.CertDir = certDir
		detected := ""
		if probe := xray.Probe(context.Background(), binary); probe.State == xray.StateReady {
			detected = probe.Version.String()
		}
		session.SetNativeChecker(app.NewNativeAdapter(runner), detected)
		issues, err = session.ValidateAll(context.Background())
		if err != nil {
			issue := validateIssueJSON{Severity: "error", Code: "cli.validation_error", Path: "$",
				Message: err.Error(), Source: "cli"}
			return writeValidateReport(stdout, stderr, opts, validateReport{
				File: path, Valid: false, Summary: validateSummary{Error: 1}, Issues: []validateIssueJSON{issue},
			}, exitValidateUsage, err)
		}
	} else {
		issues = session.ValidateLocal()
	}

	report := makeValidateReport(path, issues)
	exitCode := exitValidateOK
	if report.Summary.Error > 0 {
		exitCode = exitValidateIssues
	} else if opts.failOnWarning && report.Summary.Warning > 0 {
		exitCode = exitValidateIssues
	}
	if opts.native && nativeIncomplete(issues) {
		exitCode = exitValidateNative
	}
	return writeValidateReport(stdout, stderr, opts, report, exitCode, nil)
}

func nativeIncomplete(issues []validation.Issue) bool {
	for _, issue := range issues {
		switch issue.Code {
		case "xray.unavailable", "xray.timeout", "xray.unknown_result":
			return true
		}
	}
	return false
}

func makeValidateReport(path string, issues []validation.Issue) validateReport {
	report := validateReport{File: path, Valid: true, Issues: make([]validateIssueJSON, 0, len(issues))}
	for _, issue := range issues {
		switch issue.Severity {
		case validation.SeverityError:
			report.Summary.Error++
			report.Valid = false
		case validation.SeverityWarning:
			report.Summary.Warning++
		default:
			report.Summary.Info++
		}
		report.Issues = append(report.Issues, validateIssueJSON{
			Severity: issue.Severity.String(), Code: issue.Code, Path: issue.Path,
			Message: issue.Message, Suggestion: issue.Suggestion, Source: issue.Source.String(),
			Downgraded: issue.Downgraded,
		})
	}
	return report
}

func writeValidateReport(stdout, stderr io.Writer, opts validateOptions, report validateReport, exitCode int, reportErr error) int {
	if opts.jsonOutput {
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintf(stderr, "xrayforge: 输出 JSON 失败: %v\n", err)
			return exitValidateUsage
		}
	} else {
		for _, issue := range report.Issues {
			target := stdout
			if issue.Code == "cli.read_error" || issue.Code == "cli.validation_error" {
				target = stderr
			}
			_, _ = fmt.Fprintf(target, "%s %s %s\n  %s\n", strings.ToUpper(issue.Severity), issue.Code, issue.Path, issue.Message)
			if issue.Suggestion != "" {
				_, _ = fmt.Fprintf(target, "  建议：%s\n", issue.Suggestion)
			}
		}
		_, _ = fmt.Fprintf(stdout, "结果：error=%d warning=%d info=%d\n",
			report.Summary.Error, report.Summary.Warning, report.Summary.Info)
		if report.Valid && report.Summary.Warning == 0 && report.Summary.Info == 0 {
			_, _ = fmt.Fprintln(stdout, "校验通过")
		}
	}
	return exitCode
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func stringPtr(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
