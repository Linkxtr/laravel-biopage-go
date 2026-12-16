package biopage

import (
	"context"
	"maps"
	"sort"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// CreateBioBlock validates and persists a new BioBlock.
func (s *MemoryStore) CreateBioBlock(_ context.Context, block *BioBlock) error {
	if err := prepareNewBioBlock(block); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.pages[block.BioPageID]
	if !ok || p.DeletedAt != nil {
		return ErrBioPageNotFound
	}
	s.nextBlockID++
	block.ID = s.nextBlockID
	s.blocks[block.ID] = cloneBioBlock(block)
	return nil
}

// FindBioBlockByID retrieves a BioBlock by ID.
func (s *MemoryStore) FindBioBlockByID(ctx context.Context, id int64) (*BioBlock, error) {
	s.mu.RLock()
	b, ok := s.blocks[id]
	s.mu.RUnlock()
	if !ok {
		return nil, ErrBlockNotFound
	}
	cp := cloneBioBlock(b)
	if cp.LinkID != nil {
		if lnk, err := s.innerLinks.FindLinkByID(ctx, *cp.LinkID, nil); err == nil && lnk != nil {
			slug := lnk.Slug
			cp.LinkSlug = &slug
		}
	}
	return cp, nil
}

// UpdateBioBlock validates and updates an existing BioBlock.
func (s *MemoryStore) UpdateBioBlock(_ context.Context, block *BioBlock) error {
	if err := ValidateBlock(block); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	cur, ok := s.blocks[block.ID]
	if !ok {
		return ErrBlockNotFound
	}
	block.UpdatedAt = time.Now().UTC()
	if block.CreatedAt.IsZero() {
		block.CreatedAt = cur.CreatedAt
	}
	if block.UUID == "" {
		block.UUID = cur.UUID
	}
	s.blocks[block.ID] = cloneBioBlock(block)
	return nil
}

// DeleteBioBlock removes a BioBlock by ID.
func (s *MemoryStore) DeleteBioBlock(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.blocks[id]; !ok {
		return ErrBlockNotFound
	}
	delete(s.blocks, id)
	return nil
}

// ReorderBioBlocks sets sequential sort_order (0, 1, ...) per orderedBlockIDs followed by remaining blocks.
func (s *MemoryStore) ReorderBioBlocks(_ context.Context, pageID int64, orderedBlockIDs []int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.pages[pageID]
	if !ok || p.DeletedAt != nil {
		return ErrBioPageNotFound
	}
	remaining := s.collectBlocksLocked(pageID)
	byID := make(map[int64]*BioBlock, len(remaining))
	for i := range remaining {
		byID[remaining[i].ID] = s.blocks[remaining[i].ID]
	}

	pos := 0
	now := time.Now().UTC()
	for _, id := range orderedBlockIDs {
		blk, exists := byID[id]
		if !exists {
			continue
		}
		blk.SortOrder = pos
		blk.UpdatedAt = now
		pos++
		delete(byID, id)
	}
	for _, blk := range remaining {
		if ptr, left := byID[blk.ID]; left {
			ptr.SortOrder = pos
			ptr.UpdatedAt = now
			pos++
		}
	}
	return nil
}

// RecordView persists a BioPageView and atomically increments views_count.
func (s *MemoryStore) RecordView(_ context.Context, view *BioPageView) error {
	if view == nil {
		return nil
	}
	if view.CreatedAt.IsZero() {
		view.CreatedAt = time.Now().UTC()
	}
	if view.DeviceType == "" {
		view.DeviceType = links.DeviceOther
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	p, ok := s.pages[view.BioPageID]
	if !ok || p.DeletedAt != nil {
		return ErrBioPageNotFound
	}
	s.nextViewID++
	view.ID = s.nextViewID
	cp := *view
	cp.CampaignID = cloneInt64Ptr(view.CampaignID)
	cp.TenantID = cloneStringPtr(view.TenantID)
	cp.CountryCode = cloneStringPtr(view.CountryCode)
	cp.City = cloneStringPtr(view.City)
	cp.OS = cloneStringPtr(view.OS)
	cp.Browser = cloneStringPtr(view.Browser)
	cp.ReferrerDomain = cloneStringPtr(view.ReferrerDomain)
	cp.ReferrerURL = cloneStringPtr(view.ReferrerURL)
	s.views = append(s.views, cp)
	p.ViewsCount++
	return nil
}

func (s *MemoryStore) collectBlocksLocked(pageID int64) []BioBlock {
	var out []BioBlock
	for _, b := range s.blocks {
		if b.BioPageID == pageID {
			out = append(out, *cloneBioBlock(b))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (s *MemoryStore) hydrateRelations(ctx context.Context, page *BioPage, blocks []BioBlock, pixIDs []int64) {
	for i := range blocks {
		if blocks[i].LinkID != nil {
			if lnk, err := s.innerLinks.FindLinkByID(ctx, *blocks[i].LinkID, nil); err == nil && lnk != nil {
				slug := lnk.Slug
				blocks[i].LinkSlug = &slug
			}
		}
	}
	page.Blocks = blocks

	pixels := make([]links.LinkPixel, 0, len(pixIDs))
	for _, pid := range pixIDs {
		px, err := s.innerLinks.FindPixelByID(ctx, pid, nil)
		if err == nil && px != nil && px.IsActive && px.DeletedAt == nil {
			pixels = append(pixels, *px)
		}
	}
	page.Pixels = pixels
}

func cloneBioPage(p *BioPage) *BioPage {
	cp := *p
	cp.TenantID = cloneStringPtr(p.TenantID)
	cp.OwnerType = cloneStringPtr(p.OwnerType)
	cp.OwnerID = cloneStringPtr(p.OwnerID)
	cp.CampaignID = cloneInt64Ptr(p.CampaignID)
	cp.Bio = cloneStringPtr(p.Bio)
	cp.AvatarURL = cloneStringPtr(p.AvatarURL)
	cp.SEOTitle = cloneStringPtr(p.SEOTitle)
	cp.SEODescription = cloneStringPtr(p.SEODescription)
	if p.Theme != nil {
		t := *p.Theme
		cp.Theme = &t
	}
	cp.QROptions = maps.Clone(p.QROptions)
	cp.CreatedBy = cloneInt64Ptr(p.CreatedBy)
	cp.DeletedAt = cloneTimePtr(p.DeletedAt)
	cp.Blocks = nil
	cp.Pixels = nil
	return &cp
}

func cloneBioBlock(b *BioBlock) *BioBlock {
	cp := *b
	cp.LinkID = cloneInt64Ptr(b.LinkID)
	cp.LinkSlug = cloneStringPtr(b.LinkSlug)
	cp.Label = cloneStringPtr(b.Label)
	cp.URL = cloneStringPtr(b.URL)
	cp.Payload = maps.Clone(b.Payload)
	cp.StartsAt = cloneTimePtr(b.StartsAt)
	cp.EndsAt = cloneTimePtr(b.EndsAt)
	return &cp
}
