package laravelbiopage_test

import (
	"bytes"
	"html/template"
	"net/http"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	biopage "github.com/Linkxtr/laravel-biopage-go"
	"github.com/Linkxtr/laravel-biopage-go/laravelbiopage"
	links "github.com/Linkxtr/laravel-links-go"
	"github.com/Linkxtr/laravel-links-go/laravellinks"
)

func TestLoadConfigFromEnv(t *testing.T) {
	t.Parallel()

	env := config.NewEnv(map[string]string{
		"APP_KEY":                                 "base64:appkeyfallback",
		"LARAVEL_BIOPAGE_ROUTES_ENABLED":          "false",
		"LARAVEL_BIOPAGE_PREFIX":                  "bio",
		"LARAVEL_BIOPAGE_DOMAIN":                  "bio.example.com",
		"LARAVEL_BIOPAGE_BASE_URL":                "https://pages.example.com",
		"LARAVEL_BIOPAGE_RESERVED_HANDLES":        "admin,support",
		"LARAVEL_BIOPAGE_AUTO_CREATE_SHORT_LINKS": "false",
		"LARAVEL_BIOPAGE_TENANCY_COLUMN":          "workspace_id",
		"LARAVEL_BIOPAGE_OWNER_ENABLED":           "true",
		"LARAVEL_BIOPAGE_GEO_DRIVER":              "maxmind",
		"LARAVEL_BIOPAGE_MAXMIND_DATABASE_PATH":   "/var/lib/GeoLite2-City.mmdb",
		"LARAVEL_BIOPAGE_PRIMARY_COLOR":           "#10B981",
		"LARAVEL_BIOPAGE_MODE":                    "dark",
		"LARAVEL_BIOPAGE_QR_SIZE":                 "320",
		"LARAVEL_BIOPAGE_QR_MARGIN":               "4",
		"LARAVEL_BIOPAGE_ALLOW_CUSTOM_SCRIPTS":    "true",
		"LARAVEL_BIOPAGE_CACHE_ENABLED":           "true",
		"LARAVEL_BIOPAGE_CACHE_STORE":             "memory",
		"LARAVEL_BIOPAGE_CACHE_PREFIX":            "bp:handle:",
		"LARAVEL_BIOPAGE_CACHE_TTL":               "3600",
		"LARAVEL_BIOPAGE_QR_QUERY_PARAM":          "via",
		"LARAVEL_BIOPAGE_QR_QUERY_VALUE":          "qr2",
	})

	cfg, err := laravelbiopage.LoadConfigFromEnv(env)
	if err != nil {
		t.Fatalf("LoadConfigFromEnv failed: %v", err)
	}
	if cfg.RoutesEnabled || cfg.Prefix != "bio" || cfg.Domain != "bio.example.com" ||
		cfg.BaseURL != "https://pages.example.com" || len(cfg.ReservedHandles) != 2 ||
		cfg.AutoCreateShortLinks || cfg.TenancyColumn != "workspace_id" || !cfg.OwnerEnabled ||
		cfg.GeoDriver != "maxmind" || cfg.Theme.PrimaryColor != "#10b981" || cfg.Theme.Mode != biopage.ThemeModeDark ||
		cfg.QR.Size != 320 || cfg.QR.Margin != 4 || !cfg.AllowCustomScripts ||
		cfg.CacheStore != "memory" || cfg.CachePrefix != "bp:handle:" || cfg.CacheTTL != time.Hour ||
		cfg.IPHashSalt != "base64:appkeyfallback" || cfg.QRQueryParam != "via" || cfg.QRQueryValue != "qr2" {
		t.Fatalf("unexpected loaded config: %+v", cfg)
	}

	rootEnv := config.NewEnv(map[string]string{
		"LARAVEL_BIOPAGE_PREFIX":       "/",
		"LARAVEL_BIOPAGE_IP_HASH_SALT": "explicit-salt",
	})
	rootCfg, err := laravelbiopage.LoadConfigFromEnv(rootEnv)
	if err != nil || rootCfg.Prefix != "" || rootCfg.IPHashSalt != "explicit-salt" {
		t.Fatalf("expected root prefix \"\" and explicit salt, got prefix=%q salt=%q err=%v", rootCfg.Prefix, rootCfg.IPHashSalt, err)
	}
}

func TestLaravelPackageIntegrationAndComposition(t *testing.T) {
	t.Parallel()

	store := biopage.NewMemoryStore()
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravellinks.Package(laravellinks.WithStore(store.LinkStore())),
			laravelbiopage.Package(laravelbiopage.WithStore(store)),
		},
	}, laraveltest.Env(map[string]string{
		"CACHE_STORE":                  "memory",
		"LARAVEL_BIOPAGE_PREFIX":       "@",
		"LARAVEL_BIOPAGE_IP_HASH_SALT": "laravel-bp-salt",
	}))
	ctx := client.Context()

	engine := laravelbiopage.From(ctx)
	mgr := laravelbiopage.ManagerFrom(ctx)
	analytics := laravelbiopage.AnalyticsFrom(ctx)
	if engine == nil || mgr == nil || analytics == nil {
		t.Fatal("expected laravelbiopage services to be registered")
	}
	defer engine.Close()
	defer laravellinks.From(ctx).Close()

	px := &links.LinkPixel{Name: "Meta", Provider: links.PixelProviderMeta, PixelID: "998877", IsActive: true}
	if err := store.LinkStore().CreatePixel(ctx, px); err != nil {
		t.Fatal(err)
	}

	page := &biopage.BioPage{
		Handle:      "khaled",
		DisplayName: "Khaled Sadek",
		Theme:       &biopage.ThemeConfig{PrimaryColor: "#10b981", Mode: biopage.ThemeModeDark},
		Status:      biopage.BioPageStatusPublished,
	}
	if err := mgr.CreatePage(ctx, page, []int64{px.ID}); err != nil {
		t.Fatal(err)
	}
	lbl := "Portfolio"
	u := "https://example.com/work"
	blk := &biopage.BioBlock{Type: biopage.BlockTypeLink, Label: &lbl, URL: &u, IsActive: true}
	if err := mgr.AddBlock(ctx, page.ID, blk); err != nil {
		t.Fatal(err)
	}

	client.Get("/@khaled?src=qr").
		AssertOK().
		AssertSee("Khaled Sadek").
		AssertSee("/l/" + *blk.LinkSlug).
		AssertSee(`fbq('init', "998877")`)

	// Verify Laravel cache was populated
	if has, err := cache.Has(ctx, "laravel-biopage:handle:khaled"); err != nil || !has {
		t.Fatalf("expected Laravel cache entry for khaled (has=%v, err=%v)", has, err)
	}

	// Missing and archived status codes
	client.Get("/@missing").AssertStatus(http.StatusNotFound)
	_, _ = mgr.Archive(ctx, page.ID, nil)
	client.Get("/@khaled").AssertStatus(http.StatusGone)

	// Verify template helpers
	tpl := template.Must(template.New("t").Funcs(laravelbiopage.TemplateFuncs(laravelbiopage.ConfigFrom(ctx))).Parse(`{{biopage_url "khaled" true}}|{{biopage_path "khaled"}}`))
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, nil); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "/@khaled?src=qr|/@khaled" {
		t.Fatalf("unexpected template helper output: %q", buf.String())
	}

	// Verify root prefix mode in laravelbiopage.Package
	rootStore := biopage.NewMemoryStore()
	rootClient := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelbiopage.Package(laravelbiopage.WithStore(rootStore)),
		},
	}, laraveltest.Env(map[string]string{
		"LARAVEL_BIOPAGE_PREFIX": "/",
	}))
	defer laravelbiopage.From(rootClient.Context()).Close()
	_ = laravelbiopage.ManagerFrom(rootClient.Context()).CreatePage(rootClient.Context(), &biopage.BioPage{Handle: "alex", DisplayName: "Alex"}, nil)
	rootClient.Get("/alex").AssertOK().AssertSee("Alex")
}
