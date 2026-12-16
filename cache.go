package biopage

import (
	"context"
	"sync"
	"time"
)

// BioPageCache stores and invalidates CachedBioPage DTOs for fast handle resolution.
type BioPageCache interface {
	Get(ctx context.Context, key string) (*CachedBioPage, bool, error)
	Put(ctx context.Context, key string, page CachedBioPage, ttl time.Duration) error
	Forget(ctx context.Context, key string) error
}

// BuildCacheKey formats the SPEC.md section 4 cache key:
// {cache_prefix}{handle} or {cache_prefix}{tenant_id}:{handle} when tenant-scoped.
func BuildCacheKey(prefix, handle string, tenantID *string) string {
	normalized := NormalizeHandle(handle)
	if tenantID != nil && *tenantID != "" {
		return prefix + *tenantID + ":" + normalized
	}
	return prefix + normalized
}

type cachedPageEntry struct {
	page      CachedBioPage
	expiresAt time.Time
}

// MemoryBioPageCache is a thread-safe in-memory TTL cache implementing BioPageCache.
type MemoryBioPageCache struct {
	mu      sync.RWMutex
	entries map[string]cachedPageEntry
}

// NewMemoryBioPageCache creates an empty MemoryBioPageCache.
func NewMemoryBioPageCache() *MemoryBioPageCache {
	return &MemoryBioPageCache{
		entries: make(map[string]cachedPageEntry),
	}
}

// Get returns a defensive clone of CachedBioPage if present and unexpired.
func (c *MemoryBioPageCache) Get(_ context.Context, key string) (*CachedBioPage, bool, error) {
	now := time.Now()
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || !entry.expiresAt.After(now) {
		return nil, false, nil
	}
	cloned := entry.page.Clone()
	return &cloned, true, nil
}

// Put stores a defensive clone of page under key for ttl.
func (c *MemoryBioPageCache) Put(_ context.Context, key string, page CachedBioPage, ttl time.Duration) error {
	if ttl <= 0 {
		return nil
	}
	now := time.Now()
	c.mu.Lock()
	for k, e := range c.entries {
		if !e.expiresAt.After(now) {
			delete(c.entries, k)
		}
	}
	c.entries[key] = cachedPageEntry{
		page:      page.Clone(),
		expiresAt: now.Add(ttl),
	}
	c.mu.Unlock()
	return nil
}

// Forget removes key from the cache.
func (c *MemoryBioPageCache) Forget(_ context.Context, key string) error {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
	return nil
}
