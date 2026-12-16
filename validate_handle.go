package biopage

import (
	"fmt"
	"regexp"
	"strings"
)

var handleFormatPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9._-]{0,62}[a-z0-9])?$`)

// NormalizeHandle converts a raw handle into its canonical trimmed lowercase form.
func NormalizeHandle(handle string) string {
	return strings.ToLower(strings.TrimSpace(handle))
}

// IsValidHandleFormat reports whether a normalized handle meets SPEC.md section 2 constraints.
func IsValidHandleFormat(normalizedHandle string) bool {
	if len(normalizedHandle) < 1 || len(normalizedHandle) > 64 {
		return false
	}
	if strings.Contains(normalizedHandle, "..") {
		return false
	}
	return handleFormatPattern.MatchString(normalizedHandle)
}

// IsReservedHandle checks case-insensitively whether handle is present in reserved.
func IsReservedHandle(handle string, reserved []string) bool {
	normalized := NormalizeHandle(handle)
	for _, item := range reserved {
		if NormalizeHandle(item) == normalized {
			return true
		}
	}
	return false
}

// ValidateHandle normalizes handle and verifies both format and reserved-handle rules.
func ValidateHandle(handle string, reserved []string) (string, error) {
	normalized := NormalizeHandle(handle)
	if !IsValidHandleFormat(normalized) {
		return "", fmt.Errorf("%w: invalid format %q", ErrInvalidHandle, handle)
	}
	if IsReservedHandle(normalized, reserved) {
		return "", fmt.Errorf("%w: handle %q is reserved", ErrInvalidHandle, normalized)
	}
	return normalized, nil
}
