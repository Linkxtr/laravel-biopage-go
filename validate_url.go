package biopage

import (
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

var phoneCharsPattern = regexp.MustCompile(`^[+0-9(). -]+$`)

// IsSafeURL verifies that raw uses one of allowedSchemes (defaulting to http, https)
// and has a valid, non-XSS structure.
func IsSafeURL(raw string, allowedSchemes ...string) bool {
	if hasControlChar(raw) {
		return false
	}
	if len(allowedSchemes) == 0 {
		allowedSchemes = []string{"http", "https"}
	}

	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.HasPrefix(trimmed, "//") {
		return false
	}

	scheme := ExtractURLScheme(trimmed)
	if scheme == "" || !slices.Contains(allowedSchemes, scheme) {
		return false
	}

	switch scheme {
	case "http", "https":
		return isValidHTTPURL(trimmed)
	case "mailto":
		return isValidMailtoURI(trimmed)
	case "tel", "sms":
		return isValidPhoneURI(trimmed, scheme)
	default:
		return false
	}
}

// ExtractURLScheme returns the lowercased URL scheme, or "" if absent or invalid.
func ExtractURLScheme(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Scheme)
}

// IsValidPhoneNumber validates standalone phone strings for contact/tel/sms targets.
func IsValidPhoneNumber(phone string) bool {
	if hasControlChar(phone) || !phoneCharsPattern.MatchString(phone) {
		return false
	}
	digits := countDigits(phone)
	return digits >= 5 && digits <= 20
}

// IsValidEmail checks strict email syntax matching web form/URI expectations.
func IsValidEmail(raw string) bool {
	if raw == "" || hasControlChar(raw) || strings.ContainsAny(raw, " \t<>") {
		return false
	}
	addr, err := mail.ParseAddress(raw)
	if err != nil || addr.Address != raw {
		return false
	}
	at := strings.LastIndex(raw, "@")
	if at <= 0 || at >= len(raw)-1 {
		return false
	}
	domain := raw[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return false
	}
	return true
}

func isValidHTTPURL(raw string) bool {
	if strings.ContainsAny(raw, " \t") {
		return false
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	return host != "" && !strings.ContainsAny(host, " \t")
}

func isValidMailtoURI(raw string) bool {
	if len(raw) <= len("mailto:") {
		return false
	}
	target := raw[len("mailto:"):]
	email, _, _ := strings.Cut(target, "?")
	return IsValidEmail(email)
}

func isValidPhoneURI(raw, scheme string) bool {
	prefixLen := len(scheme) + 1
	if len(raw) <= prefixLen {
		return false
	}
	target := raw[prefixLen:]
	phone, _, _ := strings.Cut(target, "?")
	return IsValidPhoneNumber(phone)
}

func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func countDigits(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			n++
		}
	}
	return n
}

func stripNonDigits(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
