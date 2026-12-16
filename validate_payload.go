package biopage

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// ValidateBlockPayload strictly validates and normalizes a block payload map by BlockType.
func ValidateBlockPayload(blockType BlockType, payload map[string]any) (map[string]any, error) {
	switch blockType {
	case BlockTypeLink, BlockTypeHeading:
		return validateOptionalSubtitlePayload(payload)
	case BlockTypeSocial:
		return validateSocialPayload(payload)
	case BlockTypeContact:
		return validateContactPayload(payload)
	case BlockTypeText:
		return validateTextPayload(payload)
	case BlockTypeDivider:
		if len(payload) > 0 {
			return nil, fmt.Errorf("%w: divider block cannot contain payload data", ErrInvalidBlock)
		}
		return nil, nil
	case BlockTypeQRCard:
		return validateQRCardPayload(payload)
	default:
		return nil, fmt.Errorf("%w: invalid block type %q", ErrInvalidBlock, blockType)
	}
}

func validateOptionalSubtitlePayload(payload map[string]any) (map[string]any, error) {
	if len(payload) == 0 {
		return nil, nil
	}
	if err := assertAllowedPayloadKeys(payload, "subtitle"); err != nil {
		return nil, err
	}
	s, ok := payload["subtitle"].(string)
	if !ok || strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("%w: optional subtitle must be a non-empty string", ErrInvalidBlock)
	}
	return map[string]any{"subtitle": strings.TrimSpace(s)}, nil
}

func validateSocialPayload(payload map[string]any) (map[string]any, error) {
	if err := assertAllowedPayloadKeys(payload, "platform"); err != nil {
		return nil, err
	}
	raw, ok := payload["platform"].(string)
	if !ok {
		return nil, fmt.Errorf("%w: social block requires payload.platform", ErrInvalidBlock)
	}
	platform, err := ParseSocialPlatform(raw)
	if err != nil {
		return nil, err
	}
	return map[string]any{"platform": platform.String()}, nil
}

func validateContactPayload(payload map[string]any) (map[string]any, error) {
	allowed := []string{"email", "phone", "whatsapp", "website", "location"}
	if err := assertAllowedPayloadKeys(payload, allowed...); err != nil {
		return nil, err
	}
	out := make(map[string]any)
	for _, field := range allowed {
		raw, exists := payload[field]
		if !exists || raw == nil {
			continue
		}
		s, ok := raw.(string)
		if !ok || strings.TrimSpace(s) == "" {
			return nil, fmt.Errorf("%w: contact field %q must be a non-empty string", ErrInvalidBlock, field)
		}
		trimmed := strings.TrimSpace(s)
		if !isValidContactField(field, trimmed) {
			return nil, fmt.Errorf("%w: invalid contact value for %q", ErrInvalidBlock, field)
		}
		out[field] = trimmed
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: contact block requires at least one field", ErrInvalidBlock)
	}
	return out, nil
}

func validateTextPayload(payload map[string]any) (map[string]any, error) {
	if err := assertAllowedPayloadKeys(payload, "body"); err != nil {
		return nil, err
	}
	s, ok := payload["body"].(string)
	if !ok || strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("%w: text block requires non-empty payload.body", ErrInvalidBlock)
	}
	return map[string]any{"body": strings.TrimSpace(s)}, nil
}

func validateQRCardPayload(payload map[string]any) (map[string]any, error) {
	if len(payload) == 0 {
		return nil, nil
	}
	if err := assertAllowedPayloadKeys(payload, "caption", "size"); err != nil {
		return nil, err
	}
	out := make(map[string]any)
	if rawCap, exists := payload["caption"]; exists && rawCap != nil {
		s, ok := rawCap.(string)
		if !ok || strings.TrimSpace(s) == "" {
			return nil, fmt.Errorf("%w: qr_card caption must be a non-empty string", ErrInvalidBlock)
		}
		out["caption"] = strings.TrimSpace(s)
	}
	if rawSize, exists := payload["size"]; exists && rawSize != nil {
		size, ok := parseStrictInt(rawSize)
		if !ok || size < 120 || size > 1024 {
			return nil, fmt.Errorf("%w: qr_card size must be an integer between 120 and 1024", ErrInvalidBlock)
		}
		out["size"] = size
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func assertAllowedPayloadKeys(payload map[string]any, allowed ...string) error {
	for k := range payload {
		if !slices.Contains(allowed, k) {
			return fmt.Errorf("%w: unsupported payload key %q", ErrInvalidBlock, k)
		}
	}
	return nil
}

func isValidContactField(field, value string) bool {
	switch field {
	case "email":
		return IsValidEmail(value)
	case "phone":
		return IsValidPhoneNumber(value)
	case "whatsapp":
		return IsValidPhoneNumber(value) || IsSafeURL(value, "https")
	case "website":
		return IsSafeURL(value, "http", "https")
	case "location":
		return utf8.RuneCountInString(value) <= 255
	default:
		return false
	}
}

func parseStrictInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return 0, false
		}
		return int(n), true
	default:
		return 0, false
	}
}
