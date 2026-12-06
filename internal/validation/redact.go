package validation

import (
	"regexp"
	"strings"

	"XrayForge/internal/domain"
	"XrayForge/internal/jsonx"
)

var secretKeyPattern = regexp.MustCompile(`(?i)("(?:id|password|privateKey|publicKey|shortId|seed|auth)"\s*:\s*")[^"]*(")`)

// Redact 对文本中的敏感值与常见凭据键做脱敏。
func Redact(cfg *domain.Config, text string) string {
	return redact(cfg, text)
}

func redact(cfg *domain.Config, text string) string {
	if cfg != nil {
		for _, secret := range collectSecrets(cfg) {
			if len(secret) >= 4 {
				text = strings.ReplaceAll(text, secret, "<redacted>")
			}
		}
	}
	return secretKeyPattern.ReplaceAllString(text, `${1}<redacted>${2}`)
}

func collectSecrets(cfg *domain.Config) []string {
	var values []string
	for _, in := range cfg.Inbounds {
		if in.Settings != nil && in.Settings.VLESS != nil {
			values = append(values, secretsInValue(in.Settings.VLESS.Users)...)
			values = append(values, secretsInValue(in.Settings.VLESS.Clients)...)
		}
	}
	return values
}

func secretsInValue(v jsonx.Value) []string {
	var out []string
	switch x := v.(type) {
	case *jsonx.Object:
		for _, k := range x.Keys {
			if isSecretKey(k.Name) {
				if s, ok := k.Value.(*jsonx.String); ok {
					out = append(out, s.Decoded)
				}
			}
			out = append(out, secretsInValue(k.Value)...)
		}
	case *jsonx.Array:
		for _, item := range x.Items {
			out = append(out, secretsInValue(item)...)
		}
	}
	return out
}

func isSecretKey(name string) bool {
	switch strings.ToLower(name) {
	case "id", "password", "privatekey", "publickey", "shortid", "seed", "auth":
		return true
	default:
		return false
	}
}
