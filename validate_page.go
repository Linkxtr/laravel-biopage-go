package biopage

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateBioPage validates and normalizes BioPage fields before persistence.
func ValidateBioPage(p *BioPage, cfg Config, requireHandle bool) error {
	if p == nil {
		return fmt.Errorf("%w: nil bio page", ErrInvalidBioPage)
	}
	if requireHandle || strings.TrimSpace(p.Handle) != "" {
		normalized, err := ValidateHandle(p.Handle, cfg.ReservedHandles)
		if err != nil {
			return err
		}
		p.Handle = normalized
	}
	p.DisplayName = strings.TrimSpace(p.DisplayName)
	if p.DisplayName == "" || utf8.RuneCountInString(p.DisplayName) > 150 {
		return fmt.Errorf("%w: display_name must be 1..150 characters", ErrInvalidBioPage)
	}
	if err := normalizeAvatarURL(p); err != nil {
		return err
	}
	if err := validateBioPageSEOMeta(p); err != nil {
		return err
	}
	if err := normalizeBioPageStatus(p); err != nil {
		return err
	}
	if p.Theme != nil {
		normalizedTheme, err := NormalizeThemeConfig(*p.Theme, cfg.Theme)
		if err != nil {
			return err
		}
		p.Theme = &normalizedTheme
	}
	return nil
}

func normalizeAvatarURL(p *BioPage) error {
	if p.AvatarURL == nil || strings.TrimSpace(*p.AvatarURL) == "" {
		p.AvatarURL = nil
		return nil
	}
	trimmed := strings.TrimSpace(*p.AvatarURL)
	if !IsSafeURL(trimmed, "http", "https") {
		return fmt.Errorf("%w: avatar_url must be a valid http or https URL", ErrInvalidBioPage)
	}
	p.AvatarURL = &trimmed
	return nil
}

func validateBioPageSEOMeta(p *BioPage) error {
	if p.SEOTitle != nil && utf8.RuneCountInString(*p.SEOTitle) > 160 {
		return fmt.Errorf("%w: seo_title cannot exceed 160 characters", ErrInvalidBioPage)
	}
	if p.SEODescription != nil && utf8.RuneCountInString(*p.SEODescription) > 320 {
		return fmt.Errorf("%w: seo_description cannot exceed 320 characters", ErrInvalidBioPage)
	}
	return nil
}

func normalizeBioPageStatus(p *BioPage) error {
	if p.Status == "" {
		p.Status = BioPageStatusPublished
		return nil
	}
	status, err := ParseBioPageStatus(string(p.Status))
	if err != nil {
		return err
	}
	p.Status = status
	return nil
}
