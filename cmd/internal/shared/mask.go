package shared

import "strings"

// visibleSecretSuffix is how many trailing characters of a secret are shown
// when it is printed, enough to tell tokens apart without exposing them.
const visibleSecretSuffix = 8

// MaskSecret returns a printable form of a secret such as an API access token:
// every character except the last 8 is replaced by "*", so the masked value
// keeps the secret's length. Secrets too short to keep most of their
// characters hidden are masked completely. An empty secret stays empty so
// debug output still shows that none was configured.
func MaskSecret(secret string) string {
	if len(secret) < 2*visibleSecretSuffix {
		return strings.Repeat("*", len(secret))
	}
	hidden := len(secret) - visibleSecretSuffix
	return strings.Repeat("*", hidden) + secret[hidden:]
}
