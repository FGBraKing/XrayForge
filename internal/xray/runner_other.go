//go:build !darwin && !linux

package xray

import "os/exec"

func configureProcessGroup(cmd *exec.Cmd) {}

func killProcessGroup(pid int) {
	_ = pid
}
