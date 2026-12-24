package xray

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// GenerateKind 是本项目可调用的值生成子命令；不接受任意参数，避免把 Xray
// CLI 变成通用子进程入口。
type GenerateKind string

const (
	GenerateUUID          GenerateKind = "uuid"
	GenerateX25519Private GenerateKind = "x25519-private"
	GenerateX25519Public  GenerateKind = "x25519-public"
	// GenerateVLESSDecryption 生成 VLESS 入站 decryption 参数。
	GenerateVLESSDecryption GenerateKind = "vlessenc-decryption"
	// GenerateVLESSEncryption 生成 VLESS 出站 encryption 参数。
	GenerateVLESSEncryption GenerateKind = "vlessenc-encryption"
)

var (
	uuidLinePattern = regexp.MustCompile(`(?m)^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}\s*$`)
	privateLine     = regexp.MustCompile(`(?m)^PrivateKey:\s*(\S+)\s*$`)
	publicLine      = regexp.MustCompile(`(?m)^Password \(PublicKey\):\s*(\S+)\s*$`)
	x25519Pattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	// decryptionLine 与 encryptionLine 匹配 xray vlessenc 的成对输出。
	// 事实出处：main/commands/all/vlessenc.go:23-38（26.12.22）。
	decryptionLine = regexp.MustCompile(`"decryption":\s*"([^"]+)"`)
	encryptionLine = regexp.MustCompile(`"encryption":\s*"([^"]+)"`)
)

// Generate 调用 xray 的值生成子命令并返回单个值。错误文本不含生成值。
func (r *Runner) Generate(ctx context.Context, kind GenerateKind) (string, error) {
	if strings.TrimSpace(r.Binary) == "" {
		return "", errors.New("未配置 Xray 二进制路径")
	}
	bin, err := ResolveBinary(r.Binary)
	if err != nil {
		return "", errors.New("找不到 Xray：" + r.Binary)
	}
	args := []string{"x25519"}
	if kind == GenerateUUID {
		args = []string{"uuid"}
	}
	if kind == GenerateVLESSDecryption || kind == GenerateVLESSEncryption {
		args = []string{"vlessenc"}
	}
	switch kind {
	case GenerateUUID, GenerateX25519Private, GenerateX25519Public,
		GenerateVLESSDecryption, GenerateVLESSEncryption:
	default:
		return "", errors.New("不支持的生成类型：" + string(kind))
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = r.safeEnv()
	configureProcessGroup(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		return "", err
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
		return "", errors.New("生成命令超时")
	}
	if err != nil {
		return "", err
	}
	text := stripVersionLine(out.String())
	switch kind {
	case GenerateUUID:
		match := uuidLinePattern.FindString(text)
		if match == "" {
			return "", errors.New("xray uuid 输出格式无法识别")
		}
		return strings.TrimSpace(match), nil
	case GenerateX25519Private:
		match := privateLine.FindStringSubmatch(text)
		if len(match) != 2 || !x25519Pattern.MatchString(match[1]) {
			return "", errors.New("xray x25519 私钥输出格式无法识别")
		}
		return match[1], nil
	case GenerateX25519Public:
		match := publicLine.FindStringSubmatch(text)
		if len(match) != 2 || !x25519Pattern.MatchString(match[1]) {
			return "", errors.New("xray x25519 公钥输出格式无法识别")
		}
		return match[1], nil
	case GenerateVLESSDecryption:
		match := decryptionLine.FindStringSubmatch(text)
		if len(match) != 2 {
			return "", errors.New("xray vlessenc 输出格式无法识别")
		}
		return match[1], nil
	case GenerateVLESSEncryption:
		match := encryptionLine.FindStringSubmatch(text)
		if len(match) != 2 {
			return "", errors.New("xray vlessenc 输出格式无法识别")
		}
		return match[1], nil
	}
	return "", errors.New("不支持的生成类型")
}
