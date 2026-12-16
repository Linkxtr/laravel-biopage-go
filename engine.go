package biopage

import (
	"context"
	"net/http"
	"sync"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

const defaultViewQueueSize = 1024

// ViewEvent carries transient request metadata for asynchronous view enrichment and persistence.
type ViewEvent struct {
	BioPageID  int64
	Handle     string
	CampaignID *int64
	TenantID   *string
	ClientIP   string
	UserAgent  string
	Headers    http.Header
	Referrer   string
	IsQRScan   bool
	ViewedAt   time.Time
}

type viewTask struct {
	event   ViewEvent
	flushCh chan struct{}
}

// EngineOption configures an Engine.
type EngineOption func(*Engine)

// WithConfig sets the Engine Config.
func WithConfig(cfg Config) EngineOption {
	return func(e *Engine) { e.cfg = cfg.WithDefaults() }
}

// WithCache sets a custom BioPageCache backend.
func WithCache(c BioPageCache) EngineOption {
	return func(e *Engine) { e.cache = c }
}

// WithLinkCache sets the links.LinkCache invalidated when bio pages sync short links or pixels.
func WithLinkCache(c links.LinkCache) EngineOption {
	return func(e *Engine) { e.linkCache = c }
}

// WithGeoDetector sets the links.GeoDetector used during view enrichment.
func WithGeoDetector(geo links.GeoDetector) EngineOption {
	return func(e *Engine) { e.geo = geo }
}

// WithDeviceDetector sets the links.DeviceDetector used during view enrichment.
func WithDeviceDetector(dev links.DeviceDetector) EngineOption {
	return func(e *Engine) { e.device = dev }
}

// Engine orchestrates cache-first handle resolution, HTML rendering, and async view tracking.
type Engine struct {
	cfg       Config
	store     BioPageStore
	cache     BioPageCache
	linkCache links.LinkCache
	geo       links.GeoDetector
	device    links.DeviceDetector
	analytics *Analytics
	manager   *Manager

	mu     sync.RWMutex
	closed bool
	jobs   chan viewTask
	done   chan struct{}
}

// NewEngine constructs an Engine and starts its background view-tracking worker.
func NewEngine(store BioPageStore, opts ...EngineOption) *Engine {
	e := &Engine{
		cfg:    DefaultConfig(),
		store:  store,
		cache:  NewMemoryBioPageCache(),
		geo:    links.CloudflareGeoDetector{},
		device: links.LightweightAgentDetector{},
		jobs:   make(chan viewTask, defaultViewQueueSize),
		done:   make(chan struct{}),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(e)
		}
	}
	e.analytics = NewAnalytics(store)
	e.manager = NewManager(store, e, e.linkCache)
	go e.worker()
	return e
}

// Config returns the active Config.
func (e *Engine) Config() Config { return e.cfg }

// Store returns the underlying BioPageStore.
func (e *Engine) Store() BioPageStore { return e.store }

// Cache returns the active BioPageCache.
func (e *Engine) Cache() BioPageCache { return e.cache }

// Analytics returns the Analytics facade backed by the engine's store.
func (e *Engine) Analytics() *Analytics { return e.analytics }

// Manager returns the headless Manager wired to this Engine's store and caches.
func (e *Engine) Manager() *Manager { return e.manager }

// ResolveByHandle performs cache-first lookup of a bio page by handle.
func (e *Engine) ResolveByHandle(ctx context.Context, handle string, tenantID *string) (*CachedBioPage, error) {
	normalized := NormalizeHandle(handle)
	if !IsValidHandleFormat(normalized) {
		return nil, ErrBioPageNotFound
	}
	cacheKey := BuildCacheKey(e.cfg.CachePrefix, normalized, tenantID)
	if e.cfg.CacheEnabled && e.cache != nil {
		if hit, ok, err := e.cache.Get(ctx, cacheKey); err == nil && ok && hit != nil {
			return hit, nil
		}
	}

	page, err := e.store.FindBioPageByHandle(ctx, normalized, tenantID)
	if err != nil {
		return nil, err
	}
	cached := page.ToCachedBioPage(e.cfg.Theme)
	if e.cfg.CacheEnabled && e.cache != nil {
		_ = e.cache.Put(ctx, cacheKey, cached, e.cfg.CacheTTL)
	}
	return &cached, nil
}

// ResolvePublishedByHandle resolves a handle and enforces published/archived HTTP status semantics.
func (e *Engine) ResolvePublishedByHandle(ctx context.Context, handle string, tenantID *string) (*CachedBioPage, error) {
	cached, err := e.ResolveByHandle(ctx, handle, tenantID)
	if err != nil {
		return nil, err
	}
	if cached.IsArchived() {
		return nil, ErrBioPageArchived
	}
	if !cached.IsPublished() {
		return nil, ErrBioPageNotFound
	}
	return cached, nil
}

// ForgetCachedHandle invalidates cached entries for handle (both plain and tenant-scoped).
func (e *Engine) ForgetCachedHandle(ctx context.Context, handle string, tenantID *string) error {
	if e.cache == nil {
		return nil
	}
	plainKey := BuildCacheKey(e.cfg.CachePrefix, handle, nil)
	if err := e.cache.Forget(ctx, plainKey); err != nil {
		return err
	}
	scopedKey := BuildCacheKey(e.cfg.CachePrefix, handle, tenantID)
	if scopedKey != plainKey {
		return e.cache.Forget(ctx, scopedKey)
	}
	return nil
}

// RenderPage builds the view model and renders the full HTML page for a cached bio page.
func (e *Engine) RenderPage(page *CachedBioPage, appRootURL string, now ...time.Time) (string, error) {
	if page == nil {
		return "", ErrBioPageNotFound
	}
	vm, err := BuildViewModel(*page, e.cfg, appRootURL, now...)
	if err != nil {
		return "", err
	}
	return RenderBioPageHTML(vm)
}
