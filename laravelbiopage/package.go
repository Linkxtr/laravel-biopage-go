package laravelbiopage

import (
	"context"
	"html/template"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	biopage "github.com/Linkxtr/laravel-biopage-go"
	links "github.com/Linkxtr/laravel-links-go"
	"github.com/Linkxtr/laravel-links-go/laravellinks"
)

// Option configures the laravelbiopage laravel.Package.
type Option func(*packageOptions)

type packageOptions struct {
	cfg            *biopage.Config
	store          biopage.BioPageStore
	cache          biopage.BioPageCache
	linkCache      links.LinkCache
	geo            links.GeoDetector
	device         links.DeviceDetector
	maxMindOpener  links.MaxMindOpener
	tenantResolver func(*web.Request) *string
	appRootURL     string
}

// WithConfig overrides the environment-loaded biopage.Config.
func WithConfig(cfg biopage.Config) Option {
	return func(o *packageOptions) {
		c := cfg.WithDefaults()
		o.cfg = &c
	}
}

// WithStore sets the biopage.BioPageStore backend (defaults to biopage.NewMemoryStore()).
func WithStore(store biopage.BioPageStore) Option {
	return func(o *packageOptions) { o.store = store }
}

// WithCache sets a custom biopage.BioPageCache backend (defaults to LaravelBioPageCache).
func WithCache(c biopage.BioPageCache) Option {
	return func(o *packageOptions) { o.cache = c }
}

// WithLinkCache sets the links.LinkCache invalidated on short-link synchronization.
func WithLinkCache(c links.LinkCache) Option {
	return func(o *packageOptions) { o.linkCache = c }
}

// WithGeoDetector overrides the configured links.GeoDetector.
func WithGeoDetector(geo links.GeoDetector) Option {
	return func(o *packageOptions) { o.geo = geo }
}

// WithDeviceDetector overrides the default links.LightweightAgentDetector.
func WithDeviceDetector(dev links.DeviceDetector) Option {
	return func(o *packageOptions) { o.device = dev }
}

// WithMaxMindOpener provides a .mmdb opener hook when LARAVEL_BIOPAGE_GEO_DRIVER=maxmind.
func WithMaxMindOpener(opener links.MaxMindOpener) Option {
	return func(o *packageOptions) { o.maxMindOpener = opener }
}

// WithPackageTenantResolver extracts a tenant ID for auto-registered public bio page routes.
func WithPackageTenantResolver(fn func(*web.Request) *string) Option {
	return func(o *packageOptions) { o.tenantResolver = fn }
}

// WithPackageAppRootURL overrides the fallback application root URL for public/canonical URLs.
func WithPackageAppRootURL(rootURL string) Option {
	return func(o *packageOptions) { o.appRootURL = rootURL }
}

type biopagePackage struct {
	opts packageOptions
}

// Services holds the package-owned services registered with go.laravel.com.
type Services struct {
	Config    biopage.Config
	Engine    *biopage.Engine
	Manager   *biopage.Manager
	Analytics *biopage.Analytics
}

// Package returns a laravel.Package integrating laravel-biopage-go into go.laravel.com.
func Package(opts ...Option) laravel.Package {
	var po packageOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&po)
		}
	}
	return &biopagePackage{opts: po}
}

// Register installs services, routes, and template helpers into app.
func (p *biopagePackage) Register(app *laravel.Registrar) error {
	cfg, err := p.resolveConfig(app)
	if err != nil {
		return err
	}

	store := p.opts.store
	if store == nil {
		store = biopage.NewMemoryStore(biopage.WithMemoryConfig(cfg))
	}
	bpCache := p.opts.cache
	if bpCache == nil {
		bpCache = NewLaravelBioPageCache(cfg.CacheStore)
	}
	linkCache := p.opts.linkCache
	if linkCache == nil {
		linkCache = laravellinks.NewLaravelLinkCache(cfg.CacheStore)
	}
	geo := p.opts.geo
	if geo == nil {
		geo = GeoDetectorFromConfig(cfg, p.opts.maxMindOpener)
	}
	device := p.opts.device
	if device == nil {
		device = links.LightweightAgentDetector{}
	}

	engine := biopage.NewEngine(
		store,
		biopage.WithConfig(cfg),
		biopage.WithCache(bpCache),
		biopage.WithLinkCache(linkCache),
		biopage.WithGeoDetector(geo),
		biopage.WithDeviceDetector(device),
	)

	app.Services(&Services{
		Config:    cfg,
		Engine:    engine,
		Manager:   engine.Manager(),
		Analytics: engine.Analytics(),
	})
	app.ViewFuncs(func(_ context.Context) template.FuncMap {
		return TemplateFuncs(cfg)
	})

	if cfg.RoutesEnabled {
		p.registerRoutes(app, cfg, engine)
	}
	return nil
}

func (p *biopagePackage) resolveConfig(app *laravel.Registrar) (biopage.Config, error) {
	if p.opts.cfg != nil {
		return *p.opts.cfg, nil
	}
	return LoadConfigFromEnv(app.Env())
}

func (p *biopagePackage) registerRoutes(app *laravel.Registrar, cfg biopage.Config, engine *biopage.Engine) {
	var hopts []HandlerOption
	if p.opts.tenantResolver != nil {
		hopts = append(hopts, WithTenantResolver(p.opts.tenantResolver))
	}
	if p.opts.appRootURL != "" {
		hopts = append(hopts, WithAppRootURL(p.opts.appRootURL))
	}
	app.Web(func(route *routing.Router, _ *config.Config) {
		r := route
		if cfg.Domain != "" {
			r = r.Domain(cfg.Domain)
		}
		trimmed := strings.Trim(cfg.Prefix, "/")
		constraint := `[a-zA-Z0-9._-]+`
		if trimmed == "@" {
			constraint = `@[a-zA-Z0-9._-]+`
		}
		pattern := biopage.ServeMuxPattern(cfg.Prefix)
		r.Get(pattern, ShowHandler(engine, hopts...)).
			Where("handle", routing.Matches(constraint)).
			Name("laravel-biopage.show")
	})
}

// From retrieves the *biopage.Engine registered on ctx's Laravel application.
func From(ctx context.Context) *biopage.Engine {
	return laravel.ServicesOf[*Services](ctx).Engine
}

// ManagerFrom retrieves the *biopage.Manager registered on ctx's Laravel application.
func ManagerFrom(ctx context.Context) *biopage.Manager {
	return laravel.ServicesOf[*Services](ctx).Manager
}

// AnalyticsFrom retrieves the *biopage.Analytics registered on ctx's Laravel application.
func AnalyticsFrom(ctx context.Context) *biopage.Analytics {
	return laravel.ServicesOf[*Services](ctx).Analytics
}

// ConfigFrom retrieves the biopage.Config registered on ctx's Laravel application.
func ConfigFrom(ctx context.Context) biopage.Config {
	return laravel.ServicesOf[*Services](ctx).Config
}
