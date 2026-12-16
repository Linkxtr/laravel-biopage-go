package biopage

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateBlock validates and normalizes block type, payload, label, URL, and schedule window.
func ValidateBlock(b *BioBlock) error {
	if b == nil {
		return fmt.Errorf("%w: nil block", ErrInvalidBlock)
	}
	blockType, err := ParseBlockType(string(b.Type))
	if err != nil {
		return err
	}
	payload, err := ValidateBlockPayload(blockType, b.Payload)
	if err != nil {
		return err
	}
	label, err := validateBlockLabel(blockType, b.Label, payload)
	if err != nil {
		return err
	}
	urlVal, err := validateBlockURL(blockType, b.URL)
	if err != nil {
		return err
	}
	if b.StartsAt != nil && b.EndsAt != nil && b.EndsAt.Before(*b.StartsAt) {
		return fmt.Errorf("%w: ends_at cannot be earlier than starts_at", ErrInvalidBlock)
	}

	b.Type = blockType
	b.Payload = payload
	b.Label = label
	b.URL = urlVal
	return nil
}

func validateBlockLabel(blockType BlockType, raw *string, payload map[string]any) (*string, error) {
	if blockType == BlockTypeDivider {
		return nil, nil
	}
	var label *string
	if raw != nil {
		if trimmed := strings.TrimSpace(*raw); trimmed != "" {
			label = &trimmed
		}
	}
	if label == nil && blockType == BlockTypeSocial {
		if rawPlat, ok := payload["platform"].(string); ok {
			if p, err := ParseSocialPlatform(rawPlat); err == nil {
				lbl := p.Label()
				label = &lbl
			}
		}
	}
	if (blockType == BlockTypeLink || blockType == BlockTypeHeading) && label == nil {
		return nil, fmt.Errorf("%w: block type %q requires a non-empty label", ErrInvalidBlock, blockType)
	}
	if label != nil && utf8.RuneCountInString(*label) > 255 {
		return nil, fmt.Errorf("%w: block label cannot exceed 255 characters", ErrInvalidBlock)
	}
	return label, nil
}

func validateBlockURL(blockType BlockType, raw *string) (*string, error) {
	requiresURL := blockType == BlockTypeLink || blockType == BlockTypeSocial
	if !requiresURL {
		if raw != nil && *raw != "" {
			return nil, fmt.Errorf("%w: block type %q cannot specify a URL", ErrInvalidBlock, blockType)
		}
		return nil, nil
	}
	if raw == nil {
		return nil, fmt.Errorf("%w: block type %q requires a valid URL", ErrInvalidBlock, blockType)
	}
	allowed := []string{"http", "https", "mailto", "tel"}
	if blockType == BlockTypeLink {
		allowed = append(allowed, "sms")
	}
	trimmed := strings.TrimSpace(*raw)
	if !IsSafeURL(trimmed, allowed...) {
		return nil, fmt.Errorf("%w: block URL must use a safe allowed scheme", ErrInvalidBlock)
	}
	return &trimmed, nil
}
