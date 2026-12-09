// Package logging 提供固定位置的诊断日志写入与轮转。
// 调用方不得把配置内容或凭据写入日志；只记录路径、错误码与状态。
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	// FileName 是诊断日志的固定文件名。
	FileName = "xrayforge.log"
	// DefaultMaxBytes 是单个日志文件的上限：1 MB。
	DefaultMaxBytes int64 = 1 << 20
	// DefaultFiles 是保留的日志文件总数：当前文件 + 2 个归档。
	DefaultFiles = 3
)

// RotatingWriter 是按大小轮转的文件写入器。
// 当前文件写满后改名为 .1，原有归档依次后移，最旧的归档被删除。
type RotatingWriter struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	backups  int
	file     *os.File
	size     int64
}

// NewRotatingWriter 打开或创建日志文件。
// files 是保留的文件总数（含当前文件），至少为 1；maxBytes 非正时使用默认值。
func NewRotatingWriter(dir string, maxBytes int64, files int) (*RotatingWriter, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if files < 1 {
		files = 1
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建日志目录: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, fmt.Errorf("设置日志目录权限: %w", err)
	}

	path := filepath.Join(dir, FileName)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件: %w", err)
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("设置日志文件权限: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("读取日志文件状态: %w", err)
	}

	w := &RotatingWriter{
		path:     path,
		maxBytes: maxBytes,
		backups:  files - 1,
		file:     file,
		size:     info.Size(),
	}
	if w.size >= w.maxBytes {
		if err := w.rotateLocked(); err != nil {
			return nil, err
		}
	}
	return w, nil
}

// Write 在写入前检查大小，必要时先轮转。
func (w *RotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return 0, os.ErrClosed
	}
	if w.size > 0 && w.size+int64(len(p)) > w.maxBytes {
		if err := w.rotateLocked(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

// Close 关闭当前日志文件。
func (w *RotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

func (w *RotatingWriter) rotateLocked() error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	if w.backups > 0 {
		_ = os.Remove(fmt.Sprintf("%s.%d", w.path, w.backups))
		for i := w.backups - 1; i >= 1; i-- {
			from := fmt.Sprintf("%s.%d", w.path, i)
			to := fmt.Sprintf("%s.%d", w.path, i+1)
			if err := os.Rename(from, to); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("轮转日志: %w", err)
			}
		}
		if err := os.Rename(w.path, w.path+".1"); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("轮转日志: %w", err)
		}
	} else if err := os.Remove(w.path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清理日志: %w", err)
	}

	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("重建日志文件: %w", err)
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return fmt.Errorf("设置日志文件权限: %w", err)
	}
	w.file = file
	w.size = 0
	return nil
}

// New 创建写向 dir 的诊断日志，默认使用 1 MB × 3 份的轮转参数。
func New(dir string, level slog.Level) (*slog.Logger, io.Closer, error) {
	writer, err := NewRotatingWriter(dir, DefaultMaxBytes, DefaultFiles)
	if err != nil {
		return nil, nil, err
	}
	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{Level: level})
	return slog.New(handler), writer, nil
}

// ParseLevel 解析 XRAYFORGE_LOG_LEVEL；未知值回退 info。
func ParseLevel(value string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
