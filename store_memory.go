package biopage

import (
	"context"
	"slices"
	"sort"
	"sync"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// MemoryStoreOption configures MemoryStore.
type MemoryStoreOption func(*MemoryStore)

// WithMemoryConfig sets Config used for validation defaults on MemoryStore.
func WithMemoryConfig(cfg Config) MemoryStoreOption {
	return func(s *MemoryStore) { s.cfg = cfg.WithDefaults() }
}

// WithMemoryLinkStore supplies an existing links.LinkStore to compose with MemoryStore.
func WithMemoryLinkStore(ls links.LinkStore) MemoryStoreOption {
	return func(s *MemoryStore) {
		if ls != nil {
			s.innerLinks = ls
		}
	}
}

type trackingLinkStore struct {
	links.LinkStore
	owner *MemoryStore
}

func (t *trackingLinkStore) RecordClick(ctx context.Context, click *links.LinkClick) error {
	if err := t.LinkStore.RecordClick(ctx, click); err != nil {
		return err
	}
	if click != nil {
		cp := *click
		cp.TenantID = cloneStringPtr(click.TenantID)
		cp.CountryCode = cloneStringPtr(click.CountryCode)
		cp.City = cloneStringPtr(click.City)
		cp.OS = cloneStringPtr(click.OS)
		cp.Browser = cloneStringPtr(click.Browser)
		cp.ReferrerDomain = cloneStringPtr(click.ReferrerDomain)
		cp.ReferrerURL = cloneStringPtr(click.ReferrerURL)
		t.owner.mu.Lock()
		t.owner.clicks = append(t.owner.clicks, cp)
		t.owner.mu.Unlock()
	}
	return nil
}

// MemoryStore is a thread-safe in-memory implementation of BioPageStore.
type MemoryStore struct {
	mu         sync.RWMutex
	cfg        Config
	innerLinks links.LinkStore
	linkProxy  *trackingLinkStore

	nextPageID  int64
	nextBlockID int64
	nextViewID  int64

	pages      map[int64]*BioPage
	blocks     map[int64]*BioBlock
	pagePixels map[int64][]int64
	views      []BioPageView
	clicks     []links.LinkClick
}

// NewMemoryStore creates an initialized in-memory BioPageStore.
func NewMemoryStore(opts ...MemoryStoreOption) *MemoryStore {
	s := &MemoryStore{
		cfg:        DefaultConfig(),
		innerLinks: links.NewMemoryStore(),
		pages:      make(map[int64]*BioPage),
		blocks:     make(map[int64]*BioBlock),
		pagePixels: make(map[int64][]int64),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.linkProxy = &trackingLinkStore{LinkStore: s.innerLinks, owner: s}
	return s
}

// LinkStore returns the composed links.LinkStore.
func (s *MemoryStore) LinkStore() links.LinkStore { return s.linkProxy }

// CreateBioPage persists a new BioPage and attaches pixelIDs.
func (s *MemoryStore) CreateBioPage(_ context.Context, page *BioPage, pixelIDs []int64) error {
	if err := prepareNewBioPage(page, s.cfg); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.pages {
		if existing.DeletedAt == nil && existing.Handle == page.Handle {
			return ErrDuplicateHandle
		}
	}
	s.nextPageID++
	page.ID = s.nextPageID
	s.pages[page.ID] = cloneBioPage(page)
	s.pagePixels[page.ID] = slices.Clone(pixelIDs)
	return nil
}

// UpdateBioPage updates an existing BioPage and optionally replaces attached pixelIDs.
func (s *MemoryStore) UpdateBioPage(_ context.Context, page *BioPage, pixelIDs *[]int64) error {
	if err := ValidateBioPage(page, s.cfg, true); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	cur, ok := s.pages[page.ID]
	if !ok || cur.DeletedAt != nil {
		return ErrBioPageNotFound
	}
	for id, other := range s.pages {
		if id != page.ID && other.DeletedAt == nil && other.Handle == page.Handle {
			return ErrDuplicateHandle
		}
	}
	page.UpdatedAt = time.Now().UTC()
	if page.CreatedAt.IsZero() {
		page.CreatedAt = cur.CreatedAt
	}
	if page.UUID == "" {
		page.UUID = cur.UUID
	}
	if page.Theme == nil {
		t := ResolveDefaultTheme(s.cfg.Theme)
		page.Theme = &t
	}
	s.pages[page.ID] = cloneBioPage(page)
	if pixelIDs != nil {
		s.pagePixels[page.ID] = slices.Clone(*pixelIDs)
	}
	return nil
}

// DeleteBioPage soft-deletes a BioPage by ID and optional tenant scope.
func (s *MemoryStore) DeleteBioPage(_ context.Context, id int64, tenantID *string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.pages[id]
	if !ok || p.DeletedAt != nil || !tenantMatches(p.TenantID, tenantID) {
		return ErrBioPageNotFound
	}
	now := time.Now().UTC()
	p.DeletedAt = &now
	return nil
}

// FindBioPageByID retrieves a non-deleted BioPage with blocks and active pixels.
func (s *MemoryStore) FindBioPageByID(ctx context.Context, id int64, tenantID *string) (*BioPage, error) {
	s.mu.RLock()
	p, ok := s.pages[id]
	if !ok || p.DeletedAt != nil || !tenantMatches(p.TenantID, tenantID) {
		s.mu.RUnlock()
		return nil, ErrBioPageNotFound
	}
	cp := cloneBioPage(p)
	blocks := s.collectBlocksLocked(p.ID)
	pixIDs := slices.Clone(s.pagePixels[p.ID])
	s.mu.RUnlock()

	s.hydrateRelations(ctx, cp, blocks, pixIDs)
	return cp, nil
}

// FindBioPageByHandle retrieves a non-deleted BioPage by normalized handle and optional tenant scope.
func (s *MemoryStore) FindBioPageByHandle(ctx context.Context, handle string, tenantID *string) (*BioPage, error) {
	normalized := NormalizeHandle(handle)
	s.mu.RLock()
	var found *BioPage
	for _, p := range s.pages {
		if p.DeletedAt == nil && p.Handle == normalized && tenantMatches(p.TenantID, tenantID) {
			found = cloneBioPage(p)
			break
		}
	}
	if found == nil {
		s.mu.RUnlock()
		return nil, ErrBioPageNotFound
	}
	blocks := s.collectBlocksLocked(found.ID)
	pixIDs := slices.Clone(s.pagePixels[found.ID])
	s.mu.RUnlock()

	s.hydrateRelations(ctx, found, blocks, pixIDs)
	return found, nil
}

// ListBioPages returns non-deleted bio pages matching filter ordered by ID ascending.
func (s *MemoryStore) ListBioPages(ctx context.Context, filter BioPageFilter) ([]BioPage, error) {
	s.mu.RLock()
	var matched []*BioPage
	for _, p := range s.pages {
		if p.DeletedAt != nil || !tenantMatches(p.TenantID, filter.TenantID) {
			continue
		}
		if filter.OwnerType != nil && (p.OwnerType == nil || *p.OwnerType != *filter.OwnerType) {
			continue
		}
		if filter.OwnerID != nil && (p.OwnerID == nil || *p.OwnerID != *filter.OwnerID) {
			continue
		}
		if filter.Status != nil && p.Status != *filter.Status {
			continue
		}
		if filter.CampaignID != nil && (p.CampaignID == nil || *p.CampaignID != *filter.CampaignID) {
			continue
		}
		matched = append(matched, cloneBioPage(p))
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID < matched[j].ID })
	out := make([]BioPage, len(matched))
	for i, cp := range matched {
		blocks := s.collectBlocksLocked(cp.ID)
		pixIDs := slices.Clone(s.pagePixels[cp.ID])
		s.mu.RUnlock()
		s.hydrateRelations(ctx, cp, blocks, pixIDs)
		s.mu.RLock()
		out[i] = *cp
	}
	s.mu.RUnlock()
	return out, nil
}

// SyncBioPagePixels replaces the attached pixel IDs for pageID.
func (s *MemoryStore) SyncBioPagePixels(_ context.Context, pageID int64, pixelIDs []int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pages[pageID]
	if !ok || p.DeletedAt != nil {
		return ErrBioPageNotFound
	}
	s.pagePixels[pageID] = slices.Clone(pixelIDs)
	return nil
}

// PageHandlesByPixelID returns all non-deleted page handles attached to pixelID.
func (s *MemoryStore) PageHandlesByPixelID(_ context.Context, pixelID int64) ([]HandleScope, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var scopes []HandleScope
	for pageID, ids := range s.pagePixels {
		if !slices.Contains(ids, pixelID) {
			continue
		}
		if p, ok := s.pages[pageID]; ok && p.DeletedAt == nil {
			scopes = append(scopes, HandleScope{Handle: p.Handle, TenantID: cloneStringPtr(p.TenantID)})
		}
	}
	return scopes, nil
}
