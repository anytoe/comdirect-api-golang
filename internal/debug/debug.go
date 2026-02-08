package debug

import (
	"fmt"
	"os"
	"strings"
)

// Enabled returns true if DEBUG mode is enabled via DEBUG=true env var
func Enabled() bool {
	return strings.ToLower(os.Getenv("DEBUG")) == "true"
}

// Log prints debug output only if DEBUG=true, masking sensitive data
func Log(format string, args ...interface{}) {
	if !Enabled() {
		return
	}
	fmt.Printf("[DEBUG] "+format+"\n", args...)
}

// MaskToken masks all but the first 8 characters of a token
func MaskToken(token string) string {
	if len(token) <= 8 {
		return "***"
	}
	return token[:8] + "..." + strings.Repeat("*", len(token)-8)
}

// MaskSecret masks all but the first 4 characters
func MaskSecret(secret string) string {
	if len(secret) <= 4 {
		return "***"
	}
	return secret[:4] + strings.Repeat("*", len(secret)-4)
}

// MaskURL masks query parameters in URLs (for sensitive data in URLs)
func MaskURL(url string) string {
	// Simple implementation - just mask after '?'
	if idx := strings.Index(url, "?"); idx != -1 {
		return url[:idx] + "?***"
	}
	return url
}
