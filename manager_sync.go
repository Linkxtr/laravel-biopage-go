package biopage

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	links "github.com/Linkxtr/laravel-links-go"
)

func (m *Manager) setStatus(ctx context.Context, id int64, tenantID *string, status BioPageStatus) (*BioPage, error) {
	page, err := m.store.FindBioPageByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	page.Status = status
	if err := m.UpdatePage(ctx, page, nil); err != nil {
		return nil, err
	}
	return m.store.FindBioPageByID(ctx, id, tenantID)
}

func (m *Manager) shouldAutoCreateLink(b *BioBlock) bool {
	if !m.engine.cfg.AutoCreateShortLinks || b.Type != BlockTypeLink || b.LinkID != nil || b.URL == nil {
		return false
	}
	return isTrackableWebURL(*b.URL)
}

func (m *Manager) createShortLinkForPage(ctx context.Context, page *BioPage, b *BioBlock) (*links.Link, error) {
	pixelIDs := make([]int64, 0, len(page.Pixels))
	for _, px := range page.Pixels {
		pixelIDs = append(pixelIDs, px.ID)
	}
	lnk := &links.Link{
		TenantID:       cloneStringPtr(page.TenantID),
		OwnerType:      cloneStringPtr(page.OwnerType),
		OwnerID:        cloneStringPtr(page.OwnerID),
		CampaignID:     cloneInt64Ptr(page.CampaignID),
		Slug:           newBioShortSlug(),
		DestinationURL: *b.URL,
		Title:          cloneStringPtr(b.Label),
		Status:         links.LinkStatusActive,
		RedirectType:   links.Redirect302,
		CreatedBy:      cloneInt64Ptr(page.CreatedBy),
	}
	if err := m.store.LinkStore().CreateLink(ctx, lnk, pixelIDs); err != nil {
		return nil, err
	}
	return lnk, nil
}

func (m *Manager) syncBlockShortLink(ctx context.Context, page *BioPage, b *BioBlock) {
	if b.Type != BlockTypeLink || b.URL == nil || !isTrackableWebURL(*b.URL) {
		return
	}
	ls := m.store.LinkStore()
	if b.LinkID != nil {
		lnk, err := ls.FindLinkByID(ctx, *b.LinkID, nil)
		if err != nil || lnk == nil {
			return
		}
		lnk.DestinationURL = *b.URL
		if b.Label != nil {
			lnk.Title = cloneStringPtr(b.Label)
		}
		if err := ls.UpdateLink(ctx, lnk, nil); err == nil {
			m.forgetLinkCache(ctx, lnk.Slug, lnk.TenantID, page.TenantID)
		}
		return
	}
	if m.engine.cfg.AutoCreateShortLinks {
		if created, err := m.createShortLinkForPage(ctx, page, b); err == nil {
			b.LinkID = &created.ID
			slug := created.Slug
			b.LinkSlug = &slug
			_ = m.store.UpdateBioBlock(ctx, b)
		}
	}
}

func (m *Manager) syncPagePixelsToLinks(ctx context.Context, pageID int64, pixelIDs []int64, oldTenant, newTenant *string) {
	page, err := m.store.FindBioPageByID(ctx, pageID, nil)
	if err != nil {
		return
	}
	ls := m.store.LinkStore()
	idsCopy := append([]int64(nil), pixelIDs...)
	for _, b := range page.Blocks {
		if b.LinkID == nil {
			continue
		}
		lnk, err := ls.FindLinkByID(ctx, *b.LinkID, nil)
		if err != nil || lnk == nil {
			continue
		}
		if err := ls.UpdateLink(ctx, lnk, &idsCopy); err == nil {
			m.forgetLinkCache(ctx, lnk.Slug, oldTenant, newTenant)
		}
	}
}

func (m *Manager) syncPageMetadataToLinks(ctx context.Context, page *BioPage, oldTenant *string) {
	reloaded, err := m.store.FindBioPageByID(ctx, page.ID, nil)
	if err != nil {
		return
	}
	ls := m.store.LinkStore()
	for _, b := range reloaded.Blocks {
		if b.LinkID == nil {
			continue
		}
		lnk, err := ls.FindLinkByID(ctx, *b.LinkID, nil)
		if err != nil || lnk == nil {
			continue
		}
		lnk.CampaignID = cloneInt64Ptr(page.CampaignID)
		lnk.TenantID = cloneStringPtr(page.TenantID)
		if err := ls.UpdateLink(ctx, lnk, nil); err == nil {
			m.forgetLinkCache(ctx, lnk.Slug, oldTenant, page.TenantID)
		}
	}
}

func (m *Manager) forgetLinkCache(ctx context.Context, slug string, tenants ...*string) {
	if m.linkCache == nil || slug == "" {
		return
	}
	prefix := "laravel-links:slug:"
	_ = m.linkCache.Forget(ctx, links.BuildCacheKey(prefix, slug, nil))
	for _, t := range tenants {
		if t != nil && *t != "" {
			_ = m.linkCache.Forget(ctx, links.BuildCacheKey(prefix, slug, t))
		}
	}
}

func isTrackableWebURL(raw string) bool {
	scheme := ExtractURLScheme(raw)
	return scheme == "http" || scheme == "https"
}

func newBioShortSlug() string {
	var b [10]byte
	_, _ = rand.Read(b[:])
	return "bp-" + hex.EncodeToString(b[:])
}

func int64PtrEqual(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func strPtrEqual(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
