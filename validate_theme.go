package biopage

import (
	"fmt"
	"regexp"
	"strings"
)

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// IsValidHexColor reports whether color is a strict 6-digit hex color (#RRGGBB).
func IsValidHexColor(color string) bool {
	return hexColorPattern.MatchString(strings.TrimSpace(color))
}

// ResolveDefaultTheme normalizes cfg into a valid ThemeConfig falling back to #ff5600 / system.
func ResolveDefaultTheme(cfg ThemeConfig) ThemeConfig {
	color := "#ff5600"
	if IsValidHexColor(cfg.PrimaryColor) {
		color = strings.ToLower(strings.TrimSpace(cfg.PrimaryColor))
	}

	mode, err := ParseThemeMode(string(cfg.Mode))
	if err != nil {
		mode = ThemeModeSystem
	}

	return ThemeConfig{
		PrimaryColor: color,
		Mode:         mode,
	}
}

// NormalizeThemeConfig validates and normalizes a typed ThemeConfig.
func NormalizeThemeConfig(t ThemeConfig, defaults ...ThemeConfig) (ThemeConfig, error) {
	def := ThemeConfig{PrimaryColor: "#ff5600", Mode: ThemeModeSystem}
	if len(defaults) > 0 {
		def = ResolveDefaultTheme(defaults[0])
	}

	color := def.PrimaryColor
	if strings.TrimSpace(t.PrimaryColor) != "" {
		if !IsValidHexColor(t.PrimaryColor) {
			return ThemeConfig{}, fmt.Errorf("%w: primary_color must be #RRGGBB, got %q", ErrInvalidTheme, t.PrimaryColor)
		}
		color = strings.ToLower(strings.TrimSpace(t.PrimaryColor))
	}

	mode := def.Mode
	if strings.TrimSpace(string(t.Mode)) != "" {
		parsed, err := ParseThemeMode(string(t.Mode))
		if err != nil {
			return ThemeConfig{}, err
		}
		mode = parsed
	}

	return ThemeConfig{PrimaryColor: color, Mode: mode}, nil
}

// ValidateTheme validates and merges a dynamic theme map against defaults.
func ValidateTheme(theme map[string]any, defaults ThemeConfig) (ThemeConfig, error) {
	resolvedDefaults := ResolveDefaultTheme(defaults)
	for key := range theme {
		if key != "primary_color" && key != "mode" {
			return ThemeConfig{}, fmt.Errorf("%w: unsupported theme property %q", ErrInvalidTheme, key)
		}
	}

	primaryColor := resolvedDefaults.PrimaryColor
	if rawColor, exists := theme["primary_color"]; exists {
		s, ok := rawColor.(string)
		if !ok || !IsValidHexColor(s) {
			return ThemeConfig{}, fmt.Errorf("%w: primary_color must be a valid 6-digit hex color (#RRGGBB)", ErrInvalidTheme)
		}
		primaryColor = strings.ToLower(strings.TrimSpace(s))
	}

	mode := resolvedDefaults.Mode
	if rawMode, exists := theme["mode"]; exists {
		s, ok := rawMode.(string)
		if !ok {
			return ThemeConfig{}, fmt.Errorf("%w: mode must be light, dark, or system", ErrInvalidTheme)
		}
		parsed, err := ParseThemeMode(s)
		if err != nil {
			return ThemeConfig{}, err
		}
		mode = parsed
	}

	return ThemeConfig{
		PrimaryColor: primaryColor,
		Mode:         mode,
	}, nil
}
