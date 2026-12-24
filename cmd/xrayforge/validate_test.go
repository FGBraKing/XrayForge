package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const validValidateConfig = `{"inbounds":[{"protocol":"socks","listen":"127.0.0.1","port":1080,"tag":"socks-in","settings":{"auth":"noauth"}}],
"outbounds":[{"protocol":"freedom","tag":"direct"}],"routing":{"rules":[{"inboundTag":["socks-in"],"outboundTag":"direct"}]}}`

func writeValidateFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.jsonc")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runValidateForTest(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runValidate(args, func(string) string { return "" }, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestValidateValidConfigExitZeroAndNoDataDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := writeValidateFixture(t, validValidateConfig)
	code, stdout, stderr := runValidateForTest(t, path)
	if code != 0 {
		t.Fatalf("退出码 = %d，stderr=%s stdout=%s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "校验通过") || !strings.Contains(stdout, "error=0 warning=0 info=0") {
		t.Fatalf("文本输出异常: %q", stdout)
	}
	if _, err := os.Stat(filepath.Join(home, ".xrayforge")); !os.IsNotExist(err) {
		t.Fatalf("validate 不应创建数据目录，stat err=%v", err)
	}
}

func TestValidateSyntaxErrorExitOneWithLineCol(t *testing.T) {
	path := writeValidateFixture(t, "{\n  \"inbounds\": [\n")
	code, stdout, _ := runValidateForTest(t, "--json", path)
	if code != 1 {
		t.Fatalf("退出码 = %d，输出=%s", code, stdout)
	}
	report := decodeValidateReport(t, stdout)
	if report.Valid || report.Summary.Error != 1 || len(report.Issues) != 1 {
		t.Fatalf("报告异常: %#v", report)
	}
	issue := report.Issues[0]
	if issue.Code != "structure.syntax" || issue.Source != "structural" {
		t.Fatalf("语法错误字段异常: %#v", issue)
	}
	if report.File != path {
		t.Fatalf("file = %q，期望原始路径 %q", report.File, path)
	}
	if !strings.Contains(issue.Path, path+":") || !strings.Contains(issue.Message, "第") {
		t.Fatalf("缺少行列信息: %#v", issue)
	}
}

func TestValidateUnreadableFileExitTwo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	code, stdout, stderr := runValidateForTest(t, "--json", path)
	if code != 2 {
		t.Fatalf("退出码 = %d", code)
	}
	report := decodeValidateReport(t, stdout)
	if len(report.Issues) != 1 || report.Issues[0].Code != "cli.read_error" || report.Issues[0].Source != "cli" {
		t.Fatalf("读取错误报告异常: %#v", report)
	}
	if stderr != "" {
		t.Fatalf("--json 的 stderr 应保持干净: %q", stderr)
	}

	code, _, stderr = runValidateForTest(t, path)
	if code != 2 || !strings.Contains(stderr, "读取配置文件") {
		t.Fatalf("文本模式退出码=%d stderr=%q", code, stderr)
	}
}

func TestValidateCorruptSettingsRemainsUntouched(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".xrayforge")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := writeValidateFixture(t, validValidateConfig)
	code, _, stderr := runValidateForTest(t, "--native", "--xray", filepath.Join(t.TempDir(), "missing-xray"), path)
	if code != 3 {
		t.Fatalf("原生不可用应返回 3，实际 %d", code)
	}
	if !strings.Contains(stderr, "读取设置失败") {
		t.Fatalf("应警告损坏设置: %q", stderr)
	}
	matches, err := filepath.Glob(settingsPath + ".corrupt-*")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Fatalf("只读 validate 不应改名备份设置: %v", matches)
	}
	if data, err := os.ReadFile(settingsPath); err != nil || string(data) != "{broken" {
		t.Fatalf("设置文件被修改: %q, %v", data, err)
	}
}

func TestValidateLocalErrorExitOne(t *testing.T) {
	path := writeValidateFixture(t, `{"routing":{"rules":[{"outboundTag":"missing"}]}}`)
	code, stdout, _ := runValidateForTest(t, "--json", path)
	if code != 1 {
		t.Fatalf("退出码 = %d，输出=%s", code, stdout)
	}
	report := decodeValidateReport(t, stdout)
	found := false
	for _, issue := range report.Issues {
		if issue.Code == "reference.unknown_outbound_tag" && issue.Severity == "error" {
			found = true
		}
	}
	if !found {
		t.Fatalf("缺少悬空 outbound error: %#v", report.Issues)
	}
}

func TestValidateFailOnWarning(t *testing.T) {
	path := writeValidateFixture(t, `{"log":{"logLevel":"verbose"}}`)
	code, stdout, _ := runValidateForTest(t, "--json", path)
	if code != 0 {
		t.Fatalf("默认有 warning 应返回 0，实际 %d：%s", code, stdout)
	}
	report := decodeValidateReport(t, stdout)
	if !report.Valid || report.Summary.Warning == 0 {
		t.Fatalf("报告应 valid 且有 warning: %#v", report)
	}
	code, _, _ = runValidateForTest(t, "--fail-on-warning", path)
	if code != 1 {
		t.Fatalf("--fail-on-warning 应返回 1，实际 %d", code)
	}

	infoPath := writeValidateFixture(t, `{"dns":{"servers":[{"tag":"dns-remote","address":"1.1.1.1"}]},"outbounds":[{"protocol":"freedom","tag":"direct"}],"routing":{"rules":[{"outboundTag":"direct"}]}}`)
	code, stdout, _ = runValidateForTest(t, "--json", "--fail-on-warning", infoPath)
	report = decodeValidateReport(t, stdout)
	if code != 0 || report.Summary.Info == 0 {
		t.Fatalf("仅 info 时应返回 0：code=%d report=%#v", code, report)
	}
}

func TestValidateUsageErrorsExitTwo(t *testing.T) {
	for _, args := range [][]string{{}, {"--unknown"}, {"a", "b"}} {
		code, _, stderr := runValidateForTest(t, args...)
		if code != 2 {
			t.Errorf("args=%v 退出码 = %d，期望 2", args, code)
		}
		if !strings.Contains(stderr, "用法") && !strings.Contains(stderr, "flag provided but not defined") {
			t.Errorf("args=%v 缺少用法/错误提示: %q", args, stderr)
		}
	}
	if code, _, _ := runValidateForTest(t, "--help"); code != 0 {
		t.Fatalf("validate --help 退出码 = %d，期望 0", code)
	}
}

func TestNativeUnavailableExitThreeAndNotConfigRejected(t *testing.T) {
	path := writeValidateFixture(t, validValidateConfig)
	missing := filepath.Join(t.TempDir(), "missing-xray")
	code, stdout, _ := runValidateForTest(t, "--native", "--xray", missing, "--json", path)
	if code != 3 {
		t.Fatalf("退出码 = %d，输出=%s", code, stdout)
	}
	report := decodeValidateReport(t, stdout)
	found := false
	for _, issue := range report.Issues {
		if issue.Code == "xray.unavailable" {
			found = true
		}
		if issue.Code == "xray.config_rejected" {
			t.Fatalf("不可用不应被判为配置拒绝: %#v", issue)
		}
	}
	if !found {
		t.Fatalf("缺少 xray.unavailable: %#v", report.Issues)
	}
}

func TestNativeTimeoutAndUnknownResultExitThree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假二进制为 POSIX shell 脚本")
	}
	bin, err := filepath.Abs(filepath.Join("testdata", "fake-xray.sh"))
	if err != nil {
		t.Fatal(err)
	}
	path := writeValidateFixture(t, validValidateConfig)
	for _, tc := range []struct {
		result string
		code   string
	}{
		{"unknown", "xray.unknown_result"},
		{"timeout", "xray.timeout"},
	} {
		t.Run(tc.result, func(t *testing.T) {
			link := filepath.Join(t.TempDir(), "xray-"+tc.result)
			if err := os.Symlink(bin, link); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := runValidateWithTimeout([]string{"--native", "--xray", link, "--json", path},
				func(string) string { return "" }, &stdout, &stderr, 150*time.Millisecond)
			if code != 3 {
				t.Fatalf("退出码 = %d，stderr=%s stdout=%s", code, stderr.String(), stdout.String())
			}
			report := decodeValidateReport(t, stdout.String())
			found := false
			for _, issue := range report.Issues {
				if issue.Code == tc.code {
					found = true
				}
			}
			if !found {
				t.Fatalf("缺少 %s: %#v", tc.code, report.Issues)
			}
		})
	}
}

func TestValidateLocalUsesDetectedVersionWithoutNativeCheck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假二进制为 POSIX shell 脚本")
	}
	bin, err := filepath.Abs(filepath.Join("testdata", "fake-xray.sh"))
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "xray")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatal(err)
	}
	path := writeValidateFixture(t, `{"outbounds":[{"protocol":"vless","settings":{"address":"10.0.0.1","port":443,"id":"`+testUUIDForCLI+`","encryption":"none","multiplex":{}}}]}`)
	code, stdout, _ := runValidateForTest(t, "--xray", link, "--json", path)
	if code != 0 {
		t.Fatalf("版本 warning 不应阻止通过：%d %s", code, stdout)
	}
	report := decodeValidateReport(t, stdout)
	for _, issue := range report.Issues {
		if issue.Code == "version.unsupported_field" {
			t.Fatalf("假版本为 26.12.22，不应触发 since warning: %#v", issue)
		}
	}

	old := filepath.Join(t.TempDir(), "xray-old")
	if err := os.WriteFile(old, []byte("#!/bin/sh\necho 'Xray 26.10.31 (fake)'\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ = runValidateForTest(t, "--xray", old, "--json", path)
	if code != 0 {
		t.Fatalf("本地模式不应执行 run -test，退出码=%d", code)
	}
	report = decodeValidateReport(t, stdout)
	found := false
	for _, issue := range report.Issues {
		if issue.Code == "version.unsupported_field" && issue.Severity == "warning" {
			found = true
		}
	}
	if !found {
		t.Fatalf("未带入探测版本：%#v", report.Issues)
	}
}

const testUUIDForCLI = "aaaaaaaabbbbccccddddeeeeffff0000"

func TestValidateJSONSchemaAndStdoutClean(t *testing.T) {
	path := writeValidateFixture(t, `{"log":{"logLevel":"verbose"}}`)
	code, stdout, stderr := runValidateForTest(t, "--json", path)
	if code != 0 || stderr != "" {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
	if strings.HasPrefix(strings.TrimSpace(stdout), "{") == false || !strings.HasSuffix(strings.TrimSpace(stdout), "}") {
		t.Fatalf("stdout 不是单个 JSON 对象: %q", stdout)
	}
	report := decodeValidateReport(t, stdout)
	if report.File != path || len(report.Issues) != report.Summary.Warning {
		t.Fatalf("JSON 字段或计数不一致: %#v", report)
	}
	for _, issue := range report.Issues {
		if issue.Severity == "" || issue.Code == "" || issue.Path == "" || issue.Source == "" {
			t.Fatalf("issue 字段不完整: %#v", issue)
		}
	}
}

func TestValidateDoesNotModifySourceOrImportConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := writeValidateFixture(t, validValidateConfig)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	beforeInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	code, _, _ := runValidateForTest(t, path)
	if code != 0 {
		t.Fatalf("退出码 = %d", code)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	afterInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) || !beforeInfo.ModTime().Equal(afterInfo.ModTime()) {
		t.Fatal("源文件内容或 mtime 被修改")
	}
	if _, err := os.Stat(filepath.Join(home, ".xrayforge", "configs")); !os.IsNotExist(err) {
		t.Fatalf("不应创建受管配置目录: %v", err)
	}
}

func TestValidateLegacyEntryAndVersionDispatch(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	var stdout, stderr bytes.Buffer
	if code := run(runOptions{args: []string{"--version"}, getenv: func(string) string { return "" }, stdout: &stdout, stderr: &stderr}); code != 0 {
		t.Fatalf("--version code = %d", code)
	} else if !strings.Contains(stdout.String(), "xrayforge ") {
		t.Fatalf("--version stdout = %q", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".xrayforge")); !os.IsNotExist(err) {
		t.Fatalf("--version 不应初始化数据目录: %v", err)
	}

	path := writeValidateFixture(t, validValidateConfig)
	stdout.Reset()
	code := run(runOptions{args: []string{path}, getenv: func(string) string { return "" }, stdout: &stdout, stderr: &stderr, skipTUI: true})
	if code != 0 {
		t.Fatalf("启动参数路径回归 code=%d stderr=%s", code, stderr.String())
	}
}

func TestValidateNativeUsesPATHFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("假二进制为 POSIX shell 脚本")
	}
	bin, err := filepath.Abs(filepath.Join("testdata", "fake-xray.sh"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	link := filepath.Join(dir, "xray")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	path := writeValidateFixture(t, validValidateConfig)
	code, stdout, stderr := runValidateForTest(t, "--native", path)
	if code != 0 {
		t.Fatalf("PATH 中的 xray 应可用：code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
}

func TestValidateRealXraySuccessAndRejection(t *testing.T) {
	bin := os.Getenv("XRAYFORGE_TEST_XRAY")
	if bin == "" {
		t.Skip("未设置 XRAYFORGE_TEST_XRAY，跳过真实二进制校验")
	}
	if runtime.GOOS == "windows" {
		t.Skip("测试配置仅在 POSIX 环境验证")
	}
	path := writeValidateFixture(t, validValidateConfig)
	code, stdout, _ := runValidateForTest(t, "--native", "--xray", bin, path)
	if code != 0 {
		t.Fatalf("合法配置退出码 = %d，输出=%s", code, stdout)
	}

	bad := writeValidateFixture(t, `{"routing":{"rules":[{}]},"outbounds":[]}`)
	code, stdout, _ = runValidateForTest(t, "--native", "--xray", bin, "--json", bad)
	if code != 1 {
		t.Fatalf("拒绝配置退出码 = %d，输出=%s", code, stdout)
	}
	report := decodeValidateReport(t, stdout)
	foundRejected := false
	for _, issue := range report.Issues {
		if issue.Code == "xray.config_rejected" {
			foundRejected = true
		}
	}
	if !foundRejected {
		t.Fatalf("未执行到 Xray 拒绝分支: %#v", report.Issues)
	}
}

func decodeValidateReport(t *testing.T, text string) validateReport {
	t.Helper()
	var report validateReport
	if err := json.Unmarshal([]byte(text), &report); err != nil {
		t.Fatalf("无法解析 JSON: %v\n%s", err, text)
	}
	return report
}
