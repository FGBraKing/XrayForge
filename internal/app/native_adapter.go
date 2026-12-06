package app

import (
	"context"

	"XrayForge/internal/validation"
	"XrayForge/internal/xray"
)

// NativeAdapter 把 xray 进程结果转换为 validation 的接口类型，保持 xray 无内部依赖。
type NativeAdapter struct {
	runner *xray.Runner
}

func NewNativeAdapter(runner *xray.Runner) *NativeAdapter {
	return &NativeAdapter{runner: runner}
}

func (a *NativeAdapter) Check(ctx context.Context, text []byte) validation.NativeResult {
	r := a.runner.Check(ctx, text)
	return validation.NativeResult{
		OK: r.OK, Code: r.Code, Message: r.Message, ExitCode: r.ExitCode,
	}
}
