package domain

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// ValidateVLESSDecryption 校验 VLESS 入站 decryption 取值。
// 事实出处：infra/conf/vless.go:312-385（26.12.22）parseVLESSEncryption。
// 合法形态为 "none"，或 "mlkem768x25519plus.<mode>.<seconds>.<key>"：
// mode ∈ {native, xorpub, random}；seconds 形如 "600s" 或 "600-900s"；
// key 段为 32 字节（X25519）或 1184 字节（ML-KEM-768）的 base64。
func ValidateVLESSDecryption(text string) error {
	return validateVLESSEncryptionValue("decryption", text, false)
}

// ValidateVLESSEncryption 校验 VLESS 出站 users[].encryption 取值。
// 事实出处：infra/conf/vless.go:287-295、312-385（26.12.22）。
// 与入站的差别：秒数段只接受 "1rtt" / "0rtt"，且密钥段为 1184 字节。
func ValidateVLESSEncryption(text string) error {
	return validateVLESSEncryptionValue("encryption", text, true)
}

// validateVLESSEncryptionValue 是 decryption / encryption 的共同校验实现。
// 逐段规则与 infra/conf/vless.go:312-385（26.12.22）parseVLESSEncryption 对齐：
// 短于 20 字符的段是 padding，全部段都短于 20 时视为缺少密钥段并报错。
func validateVLESSEncryptionValue(field, raw string, isOutbound bool) error {
	if raw == "" {
		return fmt.Errorf("%s 不能为空", field)
	}
	if raw == "none" {
		return nil
	}
	segments := strings.Split(raw, ".")
	if len(segments) < 4 || segments[0] != "mlkem768x25519plus" {
		return fmt.Errorf("%s 取值 %q 不受支持", field, raw)
	}
	switch segments[1] {
	case "native", "xorpub", "random":
	default:
		return fmt.Errorf("%s 的模式 %q 不受支持，只接受 native / xorpub / random", field, segments[1])
	}
	if isOutbound {
		switch segments[2] {
		case "1rtt", "0rtt":
		default:
			return fmt.Errorf("%s 的 rtt %q 不受支持，只接受 1rtt / 0rtt", field, segments[2])
		}
	} else {
		text := strings.TrimSuffix(segments[2], "s")
		parts := strings.SplitN(text, "-", 2)
		if _, err := strconv.Atoi(parts[0]); err != nil {
			return fmt.Errorf("%s 的秒数 %q 不是整数", field, segments[2])
		}
		if len(parts) == 2 {
			if _, err := strconv.Atoi(parts[1]); err != nil {
				return fmt.Errorf("%s 的秒数区间 %q 不是整数", field, segments[2])
			}
		}
	}
	altKeyLen := 64
	if isOutbound {
		altKeyLen = 1184
	}
	keySegments := segments[3:]
	found := false
	for _, segment := range keySegments {
		if len(segment) < 20 {
			continue // 短段是 padding，不是密钥
		}
		found = true
		decoded, err := base64.RawURLEncoding.DecodeString(segment)
		if err != nil {
			return fmt.Errorf("%s 的密钥段不是合法 base64", field)
		}
		if len(decoded) != 32 && len(decoded) != altKeyLen {
			return fmt.Errorf("%s 的密钥段长度不合法", field)
		}
	}
	if !found {
		return fmt.Errorf("%s 缺少密钥段", field)
	}
	return nil
}
