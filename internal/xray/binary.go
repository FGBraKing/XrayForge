package xray

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type BinaryState int

const (
	StateUnset BinaryState = iota
	StateNotFound
	StateNotExecutable
	StateNotXray
	StateReady
)

func (s BinaryState) String() string {
	switch s {
	case StateUnset:
		return "未配置"
	case StateNotFound:
		return "路径不存在"
	case StateNotExecutable:
		return "不可执行"
	case StateNotXray:
		return "不是有效的 Xray"
	default:
		return "可用"
	}
}

type ProbeResult struct {
	State   BinaryState
	Version Version
	Detail  string
}

// Probe 检查路径并调用 version；超时 5 秒。
func Probe(ctx context.Context, path string) ProbeResult {
	if strings.TrimSpace(path) == "" {
		return ProbeResult{State: StateUnset}
	}
	resolved, err := ResolveBinary(path)
	if err != nil {
		return ProbeResult{State: StateNotFound, Detail: path}
	}
	info, err := os.Stat(resolved)
	if err != nil || info.IsDir() {
		return ProbeResult{State: StateNotFound, Detail: resolved}
	}
	if info.Mode().Perm()&0o111 == 0 {
		return ProbeResult{State: StateNotExecutable, Detail: resolved}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, resolved, "version")
	out, err := cmd.Output()
	if err != nil {
		return ProbeResult{State: StateNotXray, Detail: err.Error()}
	}
	v, ok := ParseVersion(string(out))
	if !ok {
		return ProbeResult{State: StateNotXray, Detail: strings.SplitN(string(out), "\n", 2)[0]}
	}
	return ProbeResult{State: StateReady, Version: v}
}

// ResolveBinary 允许配置为绝对路径或 PATH 中的命令名。
func ResolveBinary(path string) (string, error) {
	if strings.ContainsRune(path, filepath.Separator) {
		return path, nil
	}
	return exec.LookPath(path)
}

var ErrUnavailable = errors.New("xray unavailable")
