package biopage

import (
	"slices"
	"strings"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// TableNames defines customizable SQL table names matching SPEC.md section 1.
type TableNames struct {
	BioPages     string `json:"bio_pages"`
	BioBlocks    string `json:"bio_blocks"`
	BioPagePixel string `json:"bio_page_pixel"`
	BioPageViews string `json:"bio_page_views"`
}

// DefaultTableNames returns the standard Linkxtr BioPage table names.
func DefaultTableNames() TableNames {
	return TableNames{
		BioPages:     "bio_pages",
		BioBlocks:    "bio_blocks",
		BioPagePixel: "bio_page_pixel",
		BioPageViews: "bio_page_views",
	}
}

// WithDefaults fills any empty table name with its specification default.
func (t TableNames) WithDefaults() TableNames {
	d := DefaultTableNames()
	if t.BioPages == "" {
		t.BioPages = d.BioPages
	}
	if t.BioBlocks == "" {
		t.BioBlocks = d.BioBlocks
	}
	if t.BioPagePixel == "" {
		t.BioPagePixel = d.BioPagePixel
	}
	if t.BioPageViews == "" {
		t.BioPageViews = d.BioPageViews
	}
	return t
}

// ThemeConfig holds the single-primary-color light/dark theme settings.
type ThemeConfig struct {
	PrimaryColor string    `json:"primary_color"`
	Mode         ThemeMode `json:"mode"`
}

// QRConfig configures default QR code rendering options via laravel-qrcode-go.
type QRConfig struct {
	Size            int    `json:"size"`
	Margin          int    `json:"margin"`
	ErrorCorrection string `json:"error_correction"`
	Style           string `json:"style"`
	EyeStyle        string `json:"eye_style"`
	Color           string `json:"color,omitempty"`
	BackgroundColor string `json:"background_color,omitempty"`
}

// DefaultReservedHandles returns the SPEC.md section 2 default reserved handles list.
func DefaultReservedHandles() []string {
	return []string{
		"admin",
		"api",
		"login",
		"logout",
		"register",
		"dashboard",
		"up",
		"health",
		"l",
		"filament",
		"livewire",
		"storage",
		"assets",
		"favicon.ico",
		"robots.txt",
		"sitemap.xml",
	}
}

// Config configures bio page routing, handles, theme, QR defaults, caching, privacy, and storage.
type Config struct {
	RoutesEnabled        bool             `json:"routes_enabled"`
	Prefix               string           `json:"prefix"`
	Domain               string           `json:"domain"`
	BaseURL              string           `json:"base_url"`
	ReservedHandles      []string         `json:"reserved_handles"`
	AutoCreateShortLinks bool             `json:"auto_create_short_links"`
	TenancyColumn        string           `json:"tenancy_column"`
	OwnerEnabled         bool             `json:"owner_enabled"`
	GeoDriver            string           `json:"geo_driver"`
	MaxMindDatabasePath  string           `json:"maxmind_database_path"`
	Theme                ThemeConfig      `json:"theme"`
	QR                   QRConfig         `json:"qr"`
	AllowCustomScripts   bool             `json:"allow_custom_scripts"`
	CacheEnabled         bool             `json:"cache_enabled"`
	CacheStore           string           `json:"cache_store"`
	CachePrefix          string           `json:"cache_prefix"`
	CacheTTL             time.Duration    `json:"cache_ttl"`
	IPHashSalt           string           `json:"ip_hash_salt"`
	QRQueryParam         string           `json:"qr_query_param"`
	QRQueryValue         string           `json:"qr_query_value"`
	LinksPrefix          string           `json:"links_prefix"`
	LinksDomain          string           `json:"links_domain"`
	TableNames           TableNames       `json:"table_names"`
	LinksTableNames      links.TableNames `json:"links_table_names"`
}

// DefaultConfig returns the specification-compliant default configuration.
func DefaultConfig() Config {
	return Config{
		RoutesEnabled:        true,
		Prefix:               "@",
		ReservedHandles:      DefaultReservedHandles(),
		AutoCreateShortLinks: true,
		TenancyColumn:        "tenant_id",
		OwnerEnabled:         false,
		GeoDriver:            "cloudflare",
		Theme: ThemeConfig{
			PrimaryColor: "#ff5600",
			Mode:         ThemeModeSystem,
		},
		QR: QRConfig{
			Size:            280,
			Margin:          2,
			ErrorCorrection: "M",
			Style:           "square",
			EyeStyle:        "square",
			BackgroundColor: "#ffffff",
		},
		AllowCustomScripts: false,
		CacheEnabled:       true,
		CachePrefix:        "laravel-biopage:handle:",
		CacheTTL:           24 * time.Hour,
		IPHashSalt:         "laravel-biopage-default-salt",
		QRQueryParam:       "src",
		QRQueryValue:       "qr",
		LinksPrefix:        "l",
		TableNames:         DefaultTableNames(),
		LinksTableNames:    links.DefaultTableNames(),
	}
}

// WithDefaults normalizes empty fields on c while preserving explicit root prefix "" and empty []string{} reserved lists.
func (c Config) WithDefaults() Config {
	d := DefaultConfig()
	c.Prefix = strings.Trim(strings.TrimSpace(c.Prefix), "/")
	c.Domain = strings.TrimSpace(c.Domain)
	c.BaseURL = strings.TrimSpace(c.BaseURL)

	if c.ReservedHandles == nil {
		c.ReservedHandles = d.ReservedHandles
	} else {
		c.ReservedHandles = slices.Clone(c.ReservedHandles)
	}
	if strings.TrimSpace(c.TenancyColumn) == "" {
		c.TenancyColumn = d.TenancyColumn
	}
	if strings.TrimSpace(c.GeoDriver) == "" {
		c.GeoDriver = d.GeoDriver
	}

	c.Theme = ResolveDefaultTheme(c.Theme)

	if c.QR.Size <= 0 {
		c.QR.Size = d.QR.Size
	}
	if c.QR.Margin < 0 {
		c.QR.Margin = d.QR.Margin
	}
	if c.QR.ErrorCorrection == "" {
		c.QR.ErrorCorrection = d.QR.ErrorCorrection
	}
	if c.QR.Style == "" {
		c.QR.Style = d.QR.Style
	}
	if c.QR.EyeStyle == "" {
		c.QR.EyeStyle = d.QR.EyeStyle
	}
	if c.QR.BackgroundColor == "" {
		c.QR.BackgroundColor = d.QR.BackgroundColor
	}

	if c.CachePrefix == "" {
		c.CachePrefix = d.CachePrefix
	}
	if c.CacheTTL <= 0 {
		c.CacheTTL = d.CacheTTL
	}
	if strings.TrimSpace(c.IPHashSalt) == "" {
		c.IPHashSalt = d.IPHashSalt
	}
	if strings.TrimSpace(c.QRQueryParam) == "" {
		c.QRQueryParam = d.QRQueryParam
	}
	if strings.TrimSpace(c.QRQueryValue) == "" {
		c.QRQueryValue = d.QRQueryValue
	}
	if strings.TrimSpace(c.LinksPrefix) == "" {
		c.LinksPrefix = d.LinksPrefix
	}

	c.TableNames = c.TableNames.WithDefaults()
	c.LinksTableNames = c.LinksTableNames.WithDefaults()
	return c
}
