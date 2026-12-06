package storage

import (
	"bytes"
	"errors"
	"fmt"
	"os"
)

var ErrExportConfirmation = errors.New("目标文件已存在且内容不同，需要确认覆盖")

// ExportResult 描述导出结果，供界面显示「相同/已备份/已写入」。
type ExportResult struct {
	Unchanged bool
	BackedUp  bool
}

// ExportFile 原子写入目标；内容相同则不写。overwrite=false 时不同内容返回 ErrExportConfirmation。
func ExportFile(path string, data []byte, overwrite bool) (ExportResult, error) {
	existing, err := os.ReadFile(path)
	switch {
	case err == nil:
		if bytes.Equal(existing, data) {
			return ExportResult{Unchanged: true}, nil
		}
		if !overwrite {
			return ExportResult{}, ErrExportConfirmation
		}
		if err := WriteAtomic(path+".bak", existing, 0o600); err != nil {
			return ExportResult{}, fmt.Errorf("写入备份: %w", err)
		}
		if err := WriteAtomic(path, data, 0o600); err != nil {
			return ExportResult{}, err
		}
		return ExportResult{BackedUp: true}, nil
	case errors.Is(err, os.ErrNotExist):
		if err := WriteAtomic(path, data, 0o600); err != nil {
			return ExportResult{}, err
		}
		return ExportResult{}, nil
	default:
		return ExportResult{}, err
	}
}
