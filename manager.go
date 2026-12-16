package biopage

import (
	"context"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// Manager orchestrates BioPage CRUD, block management, short-link syncing, QR rendering, and cache invalidation.
type Manager struct {
	store     BioPageStore
	engine    *Engine
	linkCache links.LinkCache
}

// NewManager constructs a Manager wired to store, engine, and optional linkCache.
func NewManager(store BioPageStore, engine *Engine, linkCache links.LinkCache) *Manager {
	return &Manager{store: store, engine: engine, linkCache: linkCache}
}

// CreatePage validates and persists a BioPage with optional attached pixel IDs.
func (m *Manager) CreatePage(ctx context.Context, page *BioPage, pixelIDs []int64) error {
	return m.store.CreateBioPage(ctx, page, pixelIDs)
}

// UpdatePage updates a BioPage, flushes old/new handle caches, and syncs pixels/metadata to linked short links.
func (m *Manager) UpdatePage(ctx context.Context, page *BioPage, pixelIDs *[]int64) error {
	oldPage, err := m.store.FindBioPageByID(ctx, page.ID, nil)
	if err != nil {
		return err
	}
	if err := m.store.UpdateBioPage(ctx, page, pixelIDs); err != nil {
		return err
	}

	_ = m.engine.ForgetCachedHandle(ctx, oldPage.Handle, oldPage.TenantID)
	_ = m.engine.ForgetCachedHandle(ctx, page.Handle, page.TenantID)

	if pixelIDs != nil {
		m.syncPagePixelsToLinks(ctx, page.ID, *pixelIDs, oldPage.TenantID, page.TenantID)
	}
	if !int64PtrEqual(oldPage.CampaignID, page.CampaignID) || !strPtrEqual(oldPage.TenantID, page.TenantID) {
		m.syncPageMetadataToLinks(ctx, page, oldPage.TenantID)
	}
	return nil
}

// Publish sets a BioPage status to published and invalidates cache.
func (m *Manager) Publish(ctx context.Context, id int64, tenantID *string) (*BioPage, error) {
	return m.setStatus(ctx, id, tenantID, BioPageStatusPublished)
}

// Draft sets a BioPage status to draft and invalidates cache.
func (m *Manager) Draft(ctx context.Context, id int64, tenantID *string) (*BioPage, error) {
	return m.setStatus(ctx, id, tenantID, BioPageStatusDraft)
}

// Archive sets a BioPage status to archived and invalidates cache.
func (m *Manager) Archive(ctx context.Context, id int64, tenantID *string) (*BioPage, error) {
	return m.setStatus(ctx, id, tenantID, BioPageStatusArchived)
}

// DeletePage soft-deletes a BioPage and invalidates its cached handle.
func (m *Manager) DeletePage(ctx context.Context, id int64, tenantID *string) error {
	page, err := m.store.FindBioPageByID(ctx, id, tenantID)
	if err != nil {
		return err
	}
	if err := m.store.DeleteBioPage(ctx, id, tenantID); err != nil {
		return err
	}
	return m.engine.ForgetCachedHandle(ctx, page.Handle, page.TenantID)
}

// FindByHandle returns a BioPage by normalized handle and optional tenant scope.
func (m *Manager) FindByHandle(ctx context.Context, handle string, tenantID *string) (*BioPage, error) {
	return m.store.FindBioPageByHandle(ctx, handle, tenantID)
}

// SyncPixels replaces attached pixels on pageID, propagates them to linked short links, and flushes caches.
func (m *Manager) SyncPixels(ctx context.Context, pageID int64, pixelIDs []int64) error {
	page, err := m.store.FindBioPageByID(ctx, pageID, nil)
	if err != nil {
		return err
	}
	if err := m.store.SyncBioPagePixels(ctx, pageID, pixelIDs); err != nil {
		return err
	}
	m.syncPagePixelsToLinks(ctx, pageID, pixelIDs, page.TenantID, page.TenantID)
	return m.engine.ForgetCachedHandle(ctx, page.Handle, page.TenantID)
}

// InvalidatePixelCaches flushes cached bio pages attached to pixelID after a pixel change.
func (m *Manager) InvalidatePixelCaches(ctx context.Context, pixelID int64) error {
	scopes, err := m.store.PageHandlesByPixelID(ctx, pixelID)
	if err != nil {
		return err
	}
	for _, s := range scopes {
		_ = m.engine.ForgetCachedHandle(ctx, s.Handle, s.TenantID)
	}
	return nil
}

// AddBlock validates and appends block to pageID, auto-creating a tracked short link when configured.
func (m *Manager) AddBlock(ctx context.Context, pageID int64, block *BioBlock) error {
	page, err := m.store.FindBioPageByID(ctx, pageID, nil)
	if err != nil {
		return err
	}
	if block == nil {
		return ErrInvalidBlock
	}
	block.BioPageID = pageID
	if err := ValidateBlock(block); err != nil {
		return err
	}

	if block.SortOrder < 0 || (block.SortOrder == 0 && len(page.Blocks) > 0) {
		maxOrder := -1
		for _, b := range page.Blocks {
			if b.SortOrder > maxOrder {
				maxOrder = b.SortOrder
			}
		}
		block.SortOrder = maxOrder + 1
	}

	if m.shouldAutoCreateLink(block) {
		lnk, err := m.createShortLinkForPage(ctx, page, block)
		if err != nil {
			return err
		}
		block.LinkID = &lnk.ID
		slug := lnk.Slug
		block.LinkSlug = &slug
	}

	if err := m.store.CreateBioBlock(ctx, block); err != nil {
		return err
	}
	return m.engine.ForgetCachedHandle(ctx, page.Handle, page.TenantID)
}

// UpdateBlock validates and updates block, syncing its tracked short link and flushing caches.
func (m *Manager) UpdateBlock(ctx context.Context, block *BioBlock) error {
	if err := m.store.UpdateBioBlock(ctx, block); err != nil {
		return err
	}
	page, err := m.store.FindBioPageByID(ctx, block.BioPageID, nil)
	if err == nil {
		m.syncBlockShortLink(ctx, page, block)
		_ = m.engine.ForgetCachedHandle(ctx, page.Handle, page.TenantID)
	}
	return nil
}

// DeleteBlock deletes a block and invalidates its parent bio page cache.
func (m *Manager) DeleteBlock(ctx context.Context, blockID int64) error {
	blk, err := m.store.FindBioBlockByID(ctx, blockID)
	if err != nil {
		return err
	}
	if err := m.store.DeleteBioBlock(ctx, blockID); err != nil {
		return err
	}
	if page, err := m.store.FindBioPageByID(ctx, blk.BioPageID, nil); err == nil {
		_ = m.engine.ForgetCachedHandle(ctx, page.Handle, page.TenantID)
	}
	return nil
}

// ReorderBlocks updates block display order and flushes the parent bio page cache.
func (m *Manager) ReorderBlocks(ctx context.Context, pageID int64, orderedBlockIDs []int64) error {
	if err := m.store.ReorderBioBlocks(ctx, pageID, orderedBlockIDs); err != nil {
		return err
	}
	if page, err := m.store.FindBioPageByID(ctx, pageID, nil); err == nil {
		_ = m.engine.ForgetCachedHandle(ctx, page.Handle, page.TenantID)
	}
	return nil
}

// ActiveBlocks returns currently active and scheduled blocks for pageID.
func (m *Manager) ActiveBlocks(ctx context.Context, pageID int64, now ...time.Time) ([]CachedBioBlock, error) {
	page, err := m.store.FindBioPageByID(ctx, pageID, nil)
	if err != nil {
		return nil, err
	}
	return page.ToCachedBioPage(m.engine.cfg.Theme).ActiveBlocks(now...), nil
}

// PublicURL builds the canonical public URL for handle.
func (m *Manager) PublicURL(handle string, qr bool, appRootURL ...string) string {
	return PublicURL(m.engine.cfg, handle, qr, appRootURL...)
}

// QRCodeSVG generates an inline SVG QR code targeting PublicURL(handle, true).
func (m *Manager) QRCodeSVG(page *BioPage, appRootURL ...string) (string, error) {
	if page == nil {
		return "", ErrBioPageNotFound
	}
	target := PublicURL(m.engine.cfg, page.Handle, true, appRootURL...)
	return GenerateQRSvg(target, m.engine.cfg.QR, page.QROptions, nil)
}

// QRCodeDataURI generates a Base64 SVG data URI QR code targeting PublicURL(handle, true).
func (m *Manager) QRCodeDataURI(page *BioPage, appRootURL ...string) (string, error) {
	if page == nil {
		return "", ErrBioPageNotFound
	}
	target := PublicURL(m.engine.cfg, page.Handle, true, appRootURL...)
	return GenerateQRDataURI(target, m.engine.cfg.QR, page.QROptions, nil)
}

// RenderPixels renders all active retargeting pixels attached to page.
func (m *Manager) RenderPixels(page *BioPage, allowCustom ...bool) (string, error) {
	if page == nil {
		return "", ErrBioPageNotFound
	}
	allow := m.engine.cfg.AllowCustomScripts
	if len(allowCustom) > 0 {
		allow = allowCustom[0]
	}
	payloads := make([]links.PixelPayload, 0, len(page.Pixels))
	for _, px := range page.Pixels {
		if px.IsActive && px.DeletedAt == nil {
			payloads = append(payloads, px.ToPayload())
		}
	}
	return (links.PixelScriptRenderer{AllowCustomScripts: allow}).RenderAll(payloads)
}
