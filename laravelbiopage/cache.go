package laravelbiopage

import (
	"context"
	"time"

	"go.laravel.com/cache"

	biopage "github.com/Linkxtr/laravel-biopage-go"
)

// LaravelBioPageCache implements biopage.BioPageCache backed by go.laravel.com/cache.
type LaravelBioPageCache struct {
	storeName string
}

// NewLaravelBioPageCache constructs a LaravelBioPageCache targeting storeName (default store when empty).
func NewLaravelBioPageCache(storeName string) *LaravelBioPageCache {
	return &LaravelBioPageCache{storeName: storeName}
}

// Get retrieves a CachedBioPage from Laravel's cache store.
func (c *LaravelBioPageCache) Get(ctx context.Context, key string) (*biopage.CachedBioPage, bool, error) {
	if c.storeName != "" {
		v, ok, err := cache.Use(c.storeName).Get[biopage.CachedBioPage](ctx, key)
		if err != nil || !ok {
			return nil, false, err
		}
		return &v, true, nil
	}
	v, ok, err := cache.Get[biopage.CachedBioPage](ctx, key)
	if err != nil || !ok {
		return nil, false, err
	}
	return &v, true, nil
}

// Put stores page under key in Laravel's cache store for ttl.
func (c *LaravelBioPageCache) Put(ctx context.Context, key string, page biopage.CachedBioPage, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	if c.storeName != "" {
		return cache.Use(c.storeName).Put(ctx, key, page, ttl)
	}
	return cache.Put(ctx, key, page, ttl)
}

// Forget removes key from Laravel's cache store.
func (c *LaravelBioPageCache) Forget(ctx context.Context, key string) error {
	if c.storeName != "" {
		return cache.Use(c.storeName).Forget(ctx, key)
	}
	return cache.Forget(ctx, key)
}
