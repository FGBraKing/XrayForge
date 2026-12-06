package xray

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Runner 调用外部 Xray 执行原生配置校验；不启动服务、不管理长期进程。
type Runner struct {
	Binary     string
	AssetDir   string
	CertDir    string
	Timeout    time.Duration
	TempParent string
}

func NewRunner(binary string) *Runner {
	return &Runner{Binary: binary, Timeout: 30 * time.Second}
}

// Result 是进程层校验结果，错误码由 app 适配为 validation.Issue。
type Result struct {
	OK       bool
	Code     string
	Message  string
	ExitCode int
}

// Check 调用 run -test；不依赖任何内部包。
func (r *Runner) Check(ctx context.Context, text []byte) Result {
	if strings.TrimSpace(r.Binary) == "" {
		return Result{Code: "xray.unavailable", Message: "未配置 Xray 二进制路径"}
	}
	bin, err := ResolveBinary(r.Binary)
	if err != nil {
		return Result{Code: "xray.unavailable", Message: "找不到 Xray：" + r.Binary}
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	dir, err := os.MkdirTemp(r.TempParent, "xrayforge-check-")
	if err != nil {
		return Result{Code: "xray.unavailable", Message: "创建临时目录失败：" + err.Error()}
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.Chmod(dir, 0o700); err != nil {
		return Result{Code: "xray.unavailable", Message: "设置临时目录权限失败：" + err.Error()}
	}
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, text, 0o600); err != nil {
		return Result{Code: "xray.unavailable", Message: "写入临时配置失败：" + err.Error()}
	}

	cmd := exec.Command(bin, "run", "-test", "-c", configPath, "-format", "json")
	cmd.Dir = dir
	cmd.Env = r.safeEnv()
	configureProcessGroup(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	if err := cmd.Start(); err != nil {
		return Result{Code: "xray.unavailable", Message: err.Error()}
	}
	runErr := make(chan error, 1)
	go func() { runErr <- cmd.Wait() }()
	timedOut := false
	select {
	case err = <-runErr:
	case <-ctx.Done():
		timedOut = true
		killProcessGroup(cmd.Process.Pid)
		err = <-runErr
	}
	if timedOut || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Result{Code: "xray.timeout", Message: "原生校验超时", ExitCode: -1}
	}

	exitCode := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		exitCode = exitErr.ExitCode()
	} else if err != nil {
		return Result{Code: "xray.unavailable", Message: err.Error()}
	}
	output := stripVersionLine(out.String())

	if exitCode == 0 && strings.Contains(output, "Configuration OK.") {
		return Result{OK: true, ExitCode: 0}
	}
	if exitCode == 23 && strings.Contains(output, "Failed to start:") {
		code := "xray.config_rejected"
		if looksLikeEnvMissing(output) {
			code = "xray.env_missing"
		}
		return Result{Code: code, Message: cleanFailure(output), ExitCode: exitCode}
	}
	return Result{
		Code: "xray.unknown_result", Message: strings.TrimSpace(output), ExitCode: exitCode,
	}
}

func (r *Runner) safeEnv() []string {
	// FAKE_MODE 只用于测试替身，真实 Xray 不读取它。
	allowed := []string{"PATH", "HOME", "LANG", "TERM", "TMPDIR", "USER", "SHELL", "FAKE_MODE"}
	var env []string
	for _, key := range allowed {
		if v, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+v)
		}
	}
	for _, v := range os.Environ() {
		if strings.HasPrefix(v, "LC_") {
			env = append(env, v)
		}
	}
	if r.AssetDir != "" {
		env = append(env, "XRAY_LOCATION_ASSET="+r.AssetDir)
	}
	if r.CertDir != "" {
		env = append(env, "XRAY_LOCATION_CERT="+r.CertDir)
	}
	// 显式排除 XRAY_LOCATION_CONF：该目录会被 Xray 合并进临时配置。
	return env
}

var versionLine = regexp.MustCompile(`(?m)^Xray \d+\.\d+\.\d+[^\n]*\n?`)

func stripVersionLine(out string) string {
	return versionLine.ReplaceAllString(out, "")
}

func cleanFailure(out string) string {
	idx := strings.Index(out, "Failed to start:")
	if idx >= 0 {
		return strings.TrimSpace(out[idx:])
	}
	return strings.TrimSpace(out)
}

func looksLikeEnvMissing(out string) bool {
	lower := strings.ToLower(out)
	for _, keyword := range []string{"geoip.dat", "geosite.dat", "no such file", "certificate", "permission denied"} {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}
