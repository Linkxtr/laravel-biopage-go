package biopage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"time"
)

const defaultIPHashSalt = "laravel-biopage-default-salt"

// HashIP computes the monthly rotating HMAC-SHA256 hex digest of clientIP using
// baseSalt + "-" + YYYY-MM. Raw IPs are never persisted.
func HashIP(clientIP, baseSalt string, at time.Time) string {
	if strings.TrimSpace(baseSalt) == "" {
		baseSalt = defaultIPHashSalt
	}
	if strings.TrimSpace(clientIP) == "" {
		clientIP = "127.0.0.1"
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}

	monthlySalt := baseSalt + "-" + at.Format("2006-01")
	mac := hmac.New(sha256.New, []byte(monthlySalt))
	_, _ = mac.Write([]byte(clientIP))
	return hex.EncodeToString(mac.Sum(nil))
}

func extractClientIP(r *http.Request) string {
	if r == nil {
		return "127.0.0.1"
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		if trimmed := strings.TrimSpace(first); trimmed != "" {
			return trimmed
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if strings.TrimSpace(r.RemoteAddr) != "" {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return "127.0.0.1"
}
