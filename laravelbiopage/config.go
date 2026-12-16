// Package laravelbiopage integrates github.com/Linkxtr/laravel-biopage-go with
// go.laravel.com (LARAVEL_BIOPAGE_* config, Laravel cache backend, web.Handler routes,
// template helpers, and laravel.Package).
package laravelbiopage

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"

	biopage "github.com/Linkxtr/laravel-biopage-go"
	links "github.com/Linkxtr/laravel-links-go"
)

// LoadConfigFromEnv loads BioPage configuration from LARAVEL_BIOPAGE_* environment variables.
func LoadConfigFromEnv(envs ...*config.Env) (biopage.Config, error) {
	env := resolveEnv(envs...)
	cfg := biopage.DefaultConfig()

	cfg.RoutesEnabled = env.Bool("LARAVEL_BIOPAGE_ROUTES_ENABLED", cfg.RoutesEnabled)
	if rawPrefix, ok := env.Lookup("LARAVEL_BIOPAGE_PREFIX"); ok {
		cfg.Prefix = strings.Trim(strings.TrimSpace(rawPrefix), "/")
	}
	cfg.Domain = strings.TrimSpace(env.String("LARAVEL_BIOPAGE_DOMAIN", ""))
	cfg.BaseURL = strings.TrimSpace(env.String("LARAVEL_BIOPAGE_BASE_URL", ""))
	if rawRes, ok := env.Lookup("LARAVEL_BIOPAGE_RESERVED_HANDLES"); ok {
		cfg.ReservedHandles = parseCSVList(rawRes)
	}
	cfg.AutoCreateShortLinks = env.Bool("LARAVEL_BIOPAGE_AUTO_CREATE_SHORT_LINKS", cfg.AutoCreateShortLinks)
	if col := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_TENANCY_COLUMN", "")); col != "" {
		cfg.TenancyColumn = col
	}
	cfg.OwnerEnabled = env.Bool("LARAVEL_BIOPAGE_OWNER_ENABLED", cfg.OwnerEnabled)
	if drv, ok := env.Lookup("LARAVEL_BIOPAGE_GEO_DRIVER"); ok && strings.TrimSpace(drv) != "" {
		cfg.GeoDriver = strings.ToLower(strings.TrimSpace(drv))
	}
	cfg.MaxMindDatabasePath = strings.TrimSpace(env.String("LARAVEL_BIOPAGE_MAXMIND_DATABASE_PATH", ""))

	applyThemeAndQREnv(env, &cfg)
	applyCacheAndPrivacyEnv(env, &cfg)

	if err := env.Err(); err != nil {
		return cfg, err
	}
	return cfg.WithDefaults(), nil
}

func applyThemeAndQREnv(env *config.Env, cfg *biopage.Config) {
	if c := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_PRIMARY_COLOR", "")); c != "" {
		cfg.Theme.PrimaryColor = c
	}
	if m := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_MODE", "")); m != "" {
		if mode, err := biopage.ParseThemeMode(m); err == nil {
			cfg.Theme.Mode = mode
		}
	}
	cfg.QR.Size = envValue(env, "LARAVEL_BIOPAGE_QR_SIZE", cfg.QR.Size, parseNonNegativeInt)
	cfg.QR.Margin = envValue(env, "LARAVEL_BIOPAGE_QR_MARGIN", cfg.QR.Margin, parseNonNegativeInt)
	if ec := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_QR_ERROR_CORRECTION", "")); ec != "" {
		cfg.QR.ErrorCorrection = ec
	}
	if st := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_QR_STYLE", "")); st != "" {
		cfg.QR.Style = st
	}
	if es := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_QR_EYE_STYLE", "")); es != "" {
		cfg.QR.EyeStyle = es
	}
	if fg := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_QR_COLOR", "")); fg != "" {
		cfg.QR.Color = fg
	}
	if bg := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_QR_BACKGROUND_COLOR", "")); bg != "" {
		cfg.QR.BackgroundColor = bg
	}
}

func applyCacheAndPrivacyEnv(env *config.Env, cfg *biopage.Config) {
	cfg.AllowCustomScripts = env.Bool("LARAVEL_BIOPAGE_ALLOW_CUSTOM_SCRIPTS", cfg.AllowCustomScripts)
	cfg.CacheEnabled = env.Bool("LARAVEL_BIOPAGE_CACHE_ENABLED", cfg.CacheEnabled)
	cfg.CacheStore = strings.TrimSpace(env.String("LARAVEL_BIOPAGE_CACHE_STORE", ""))
	if cp := env.String("LARAVEL_BIOPAGE_CACHE_PREFIX", ""); cp != "" {
		cfg.CachePrefix = cp
	}
	if _, ok := env.Lookup("LARAVEL_BIOPAGE_CACHE_TTL"); ok {
		cfg.CacheTTL = envValue(env, "LARAVEL_BIOPAGE_CACHE_TTL", cfg.CacheTTL, parseTTLDuration)
	}
	if salt := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_IP_HASH_SALT", "")); salt != "" {
		cfg.IPHashSalt = salt
	} else if appKey := strings.TrimSpace(env.String("APP_KEY", "")); appKey != "" {
		cfg.IPHashSalt = appKey
	}
	if qp := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_QR_QUERY_PARAM", "")); qp != "" {
		cfg.QRQueryParam = qp
	}
	if qv := strings.TrimSpace(env.String("LARAVEL_BIOPAGE_QR_QUERY_VALUE", "")); qv != "" {
		cfg.QRQueryValue = qv
	}
	if lp := strings.TrimSpace(env.String("LARAVEL_LINKS_PREFIX", "")); lp != "" {
		cfg.LinksPrefix = strings.Trim(lp, "/")
	}
	if ld := strings.TrimSpace(env.String("LARAVEL_LINKS_DOMAIN", "")); ld != "" {
		cfg.LinksDomain = ld
	}
}

// GeoDetectorFromConfig builds the configured links.GeoDetector ("cloudflare", "maxmind", or "null"/"none").
func GeoDetectorFromConfig(cfg biopage.Config, opener ...links.MaxMindOpener) links.GeoDetector {
	switch strings.ToLower(strings.TrimSpace(cfg.GeoDriver)) {
	case "null", "none", "disabled":
		return links.NullGeoDetector{}
	case "maxmind":
		var op links.MaxMindOpener
		if len(opener) > 0 {
			op = opener[0]
		}
		return links.NewMaxMindGeoDetectorWithOpener(cfg.MaxMindDatabasePath, op)
	default:
		return links.CloudflareGeoDetector{}
	}
}

func resolveEnv(envs ...*config.Env) *config.Env {
	if len(envs) > 0 && envs[0] != nil {
		return envs[0]
	}
	return config.ReadEnv(config.Root())
}

func parseCSVList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func envValue[T any](env *config.Env, key string, fallback T, parse func(string) (T, error)) T {
	raw, ok := env.Lookup(key)
	if !ok {
		return fallback
	}
	if v, err := parse(raw); err == nil {
		return v
	}
	return env.Value(key, fallback, func(s string) (T, error) {
		val, parseErr := parse(s)
		if parseErr != nil {
			var zero T
			return zero, errors.New("is invalid: " + parseErr.Error())
		}
		return val, nil
	})
}

func parseNonNegativeInt(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 0 {
		return 0, errors.New("must be a non-negative integer")
	}
	return n, nil
}

func parseTTLDuration(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if secs, err := strconv.Atoi(trimmed); err == nil {
		if secs < 0 {
			return 0, errors.New("must be >= 0 seconds")
		}
		return time.Duration(secs) * time.Second, nil
	}
	d, err := time.ParseDuration(trimmed)
	if err != nil || d < 0 {
		return 0, errors.New("must be non-negative seconds or a valid duration")
	}
	return d, nil
}
