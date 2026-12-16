package biopage

import (
	"fmt"
	"net/url"
	"strings"

	qrcode "github.com/Linkxtr/laravel-qrcode-go"
)

// RouteURI returns the SPEC.md section 3 route pattern matching prefix ('@', ”, or path).
func RouteURI(prefix string) string {
	trimmed := strings.Trim(strings.TrimSpace(prefix), "/")
	switch trimmed {
	case "":
		return "{handle}"
	case "@":
		return "@{handle}"
	default:
		return trimmed + "/{handle}"
	}
}

// PublicPath returns the relative URL path for handle without leading slash.
func PublicPath(prefix, handle string) string {
	normalized := NormalizeHandle(handle)
	trimmed := strings.Trim(strings.TrimSpace(prefix), "/")
	switch trimmed {
	case "":
		return normalized
	case "@":
		return "@" + normalized
	default:
		return trimmed + "/" + normalized
	}
}

// PublicURL resolves the canonical external URL for handle honoring BaseURL, Domain, appRootURL, and ?src=qr.
func PublicURL(cfg Config, handle string, qr bool, appRootURL ...string) string {
	norm := cfg.WithDefaults()
	relPath := PublicPath(norm.Prefix, handle)

	var base string
	switch {
	case norm.BaseURL != "":
		base = strings.TrimRight(norm.BaseURL, "/") + "/" + relPath
	case norm.Domain != "":
		base = "https://" + strings.TrimRight(norm.Domain, "/") + "/" + relPath
	case len(appRootURL) > 0 && strings.TrimSpace(appRootURL[0]) != "":
		base = strings.TrimRight(strings.TrimSpace(appRootURL[0]), "/") + "/" + relPath
	default:
		base = "/" + relPath
	}

	if !qr {
		return base
	}
	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	return base + sep + url.QueryEscape(norm.QRQueryParam) + "=" + url.QueryEscape(norm.QRQueryValue)
}

// ShortLinkURL builds the public redirect URL for a tracked short link slug.
func ShortLinkURL(cfg Config, slug string) string {
	norm := cfg.WithDefaults()
	trimmed := strings.Trim(norm.LinksPrefix, "/")
	path := "/" + slug
	if trimmed != "" {
		path = "/" + trimmed + "/" + slug
	}
	if norm.LinksDomain != "" {
		return "https://" + strings.TrimRight(norm.LinksDomain, "/") + path
	}
	return path
}

// GenerateQRSvg renders an inline-ready SVG QR code for targetURL using laravel-qrcode-go.
func GenerateQRSvg(targetURL string, cfg QRConfig, pageQROptions map[string]any, overrideSize *int) (string, error) {
	res, err := generateQRResult(targetURL, cfg, pageQROptions, overrideSize)
	if err != nil {
		return "", err
	}
	return res.ToHTML(), nil
}

// GenerateQRDataURI renders a Base64 SVG data URI QR code for targetURL using laravel-qrcode-go.
func GenerateQRDataURI(targetURL string, cfg QRConfig, pageQROptions map[string]any, overrideSize *int) (string, error) {
	res, err := generateQRResult(targetURL, cfg, pageQROptions, overrideSize)
	if err != nil {
		return "", err
	}
	return res.ToDataURI(), nil
}

func generateQRResult(targetURL string, cfg QRConfig, pageQROptions map[string]any, overrideSize *int) (*qrcode.Result, error) {
	gen := qrcode.New().Format(qrcode.FormatSVG)

	size := cfg.Size
	if size <= 0 {
		size = 280
	}
	if rawSize, ok := pageQROptions["size"]; ok {
		if parsed, okInt := parseStrictInt(rawSize); okInt && parsed > 0 {
			size = parsed
		}
	}
	if overrideSize != nil && *overrideSize > 0 {
		size = *overrideSize
	}
	gen = gen.Size(size)

	margin := cfg.Margin
	if rawMargin, ok := pageQROptions["margin"]; ok {
		if parsed, okInt := parseStrictInt(rawMargin); okInt && parsed >= 0 {
			margin = parsed
		}
	}
	if margin >= 0 {
		gen = gen.Margin(margin)
	}

	gen = applyQRStyleOptions(gen, cfg, pageQROptions)
	gen = applyQRColorOptions(gen, cfg, pageQROptions)
	return gen.Generate(targetURL)
}

func applyQRStyleOptions(gen *qrcode.Generator, cfg QRConfig, opts map[string]any) *qrcode.Generator {
	ecStr := pickOptionString(opts, "error_correction", cfg.ErrorCorrection)
	if ec, err := qrcode.ParseErrorCorrectionLevel(ecStr); err == nil {
		gen = gen.ErrorCorrection(ec)
	}
	styleStr := pickOptionString(opts, "style", cfg.Style)
	if st, err := qrcode.ParseStyle(styleStr); err == nil {
		gen = gen.Style(st)
	}
	eyeStr := pickOptionString(opts, "eye_style", cfg.EyeStyle)
	if es, err := qrcode.ParseEyeStyle(eyeStr); err == nil {
		gen = gen.Eye(es)
	}
	return gen
}

func applyQRColorOptions(gen *qrcode.Generator, cfg QRConfig, opts map[string]any) *qrcode.Generator {
	if rgb, ok := parseQRColorOption(opts["color"], cfg.Color); ok {
		gen = gen.Color(rgb)
	}
	if rgb, ok := parseQRColorOption(opts["background_color"], cfg.BackgroundColor); ok {
		gen = gen.BackgroundColor(rgb)
	}
	return gen
}

func pickOptionString(opts map[string]any, key, fallback string) string {
	if raw, ok := opts[key].(string); ok && strings.TrimSpace(raw) != "" {
		return strings.TrimSpace(raw)
	}
	return strings.TrimSpace(fallback)
}

func parseQRColorOption(optVal any, fallback string) (qrcode.RGB, bool) {
	if optVal != nil {
		switch v := optVal.(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				if rgb, err := qrcode.ParseRGB(v); err == nil {
					return rgb, true
				}
			}
		case []int:
			if len(v) >= 3 {
				return qrcode.NewRGB(uint8(v[0]), uint8(v[1]), uint8(v[2])), true
			}
		case []any:
			if len(v) >= 3 {
				r, okR := parseStrictInt(v[0])
				g, okG := parseStrictInt(v[1])
				b, okB := parseStrictInt(v[2])
				if okR && okG && okB {
					return qrcode.NewRGB(uint8(r), uint8(g), uint8(b)), true
				}
			}
		}
	}
	if strings.TrimSpace(fallback) != "" {
		if rgb, err := qrcode.ParseRGB(fallback); err == nil {
			return rgb, true
		}
	}
	return qrcode.RGB{}, false
}

// ValidateQRURL checks that targetURL is non-empty for QR rendering.
func validateQRTarget(targetURL string) error {
	if strings.TrimSpace(targetURL) == "" {
		return fmt.Errorf("%w: QR target URL cannot be empty", ErrInvalidBioPage)
	}
	return nil
}
