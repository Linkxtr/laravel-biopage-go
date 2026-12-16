package biopage

import (
	"maps"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// BioPage represents a persisted Link-in-Bio page matching the `bio_pages` table.
type BioPage struct {
	ID             int64             `json:"id"`
	UUID           string            `json:"uuid"`
	TenantID       *string           `json:"tenant_id,omitempty"`
	OwnerType      *string           `json:"owner_type,omitempty"`
	OwnerID        *string           `json:"owner_id,omitempty"`
	CampaignID     *int64            `json:"campaign_id,omitempty"`
	Handle         string            `json:"handle"`
	DisplayName    string            `json:"display_name"`
	Bio            *string           `json:"bio,omitempty"`
	AvatarURL      *string           `json:"avatar_url,omitempty"`
	SEOTitle       *string           `json:"seo_title,omitempty"`
	SEODescription *string           `json:"seo_description,omitempty"`
	Theme          *ThemeConfig      `json:"theme,omitempty"`
	QROptions      map[string]any    `json:"qr_options,omitempty"`
	Status         BioPageStatus     `json:"status"`
	ViewsCount     int64             `json:"views_count"`
	CreatedBy      *int64            `json:"created_by,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      *time.Time        `json:"deleted_at,omitempty"`
	Blocks         []BioBlock        `json:"blocks,omitempty"`
	Pixels         []links.LinkPixel `json:"pixels,omitempty"`
}

// BioBlock represents a persisted content or link block matching the `bio_blocks` table.
type BioBlock struct {
	ID        int64          `json:"id"`
	UUID      string         `json:"uuid"`
	BioPageID int64          `json:"bio_page_id"`
	LinkID    *int64         `json:"link_id,omitempty"`
	LinkSlug  *string        `json:"link_slug,omitempty"`
	Type      BlockType      `json:"type"`
	Label     *string        `json:"label,omitempty"`
	URL       *string        `json:"url,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`
	SortOrder int            `json:"sort_order"`
	IsActive  bool           `json:"is_active"`
	StartsAt  *time.Time     `json:"starts_at,omitempty"`
	EndsAt    *time.Time     `json:"ends_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// BioPageView represents a privacy-safe bio page view event in `bio_page_views`.
type BioPageView struct {
	ID             int64            `json:"id"`
	BioPageID      int64            `json:"bio_page_id"`
	CampaignID     *int64           `json:"campaign_id,omitempty"`
	TenantID       *string          `json:"tenant_id,omitempty"`
	IPHash         string           `json:"ip_hash"`
	CountryCode    *string          `json:"country_code,omitempty"`
	City           *string          `json:"city,omitempty"`
	DeviceType     links.DeviceType `json:"device_type"`
	OS             *string          `json:"os,omitempty"`
	Browser        *string          `json:"browser,omitempty"`
	ReferrerDomain *string          `json:"referrer_domain,omitempty"`
	ReferrerURL    *string          `json:"referrer_url,omitempty"`
	IsRobot        bool             `json:"is_robot"`
	IsQRScan       bool             `json:"is_qr_scan"`
	CreatedAt      time.Time        `json:"created_at"`
}

// CachedBioPage is the cache-first DTO stored for fast public bio page resolution.
type CachedBioPage struct {
	ID             int64                `json:"id"`
	UUID           string               `json:"uuid"`
	Handle         string               `json:"handle"`
	DisplayName    string               `json:"display_name"`
	Bio            *string              `json:"bio,omitempty"`
	AvatarURL      *string              `json:"avatar_url,omitempty"`
	SEOTitle       *string              `json:"seo_title,omitempty"`
	SEODescription *string              `json:"seo_description,omitempty"`
	Theme          ThemeConfig          `json:"theme"`
	QROptions      map[string]any       `json:"qr_options,omitempty"`
	Status         BioPageStatus        `json:"status"`
	CampaignID     *int64               `json:"campaign_id,omitempty"`
	TenantID       *string              `json:"tenant_id,omitempty"`
	Blocks         []CachedBioBlock     `json:"blocks,omitempty"`
	Pixels         []links.PixelPayload `json:"pixels,omitempty"`
}

// CachedBioBlock is the immutable-friendly cached block DTO.
type CachedBioBlock struct {
	ID        int64          `json:"id"`
	UUID      string         `json:"uuid"`
	Type      BlockType      `json:"type"`
	Label     *string        `json:"label,omitempty"`
	URL       *string        `json:"url,omitempty"`
	LinkSlug  *string        `json:"link_slug,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`
	SortOrder int            `json:"sort_order"`
	IsActive  bool           `json:"is_active"`
	StartsAt  *time.Time     `json:"starts_at,omitempty"`
	EndsAt    *time.Time     `json:"ends_at,omitempty"`
}

// ToCachedBioPage converts p (with ordered blocks and active pixels) into a CachedBioPage DTO.
func (p BioPage) ToCachedBioPage(defaults ...ThemeConfig) CachedBioPage {
	defTheme := ThemeConfig{PrimaryColor: "#ff5600", Mode: ThemeModeSystem}
	if len(defaults) > 0 {
		defTheme = ResolveDefaultTheme(defaults[0])
	}
	theme := defTheme
	if p.Theme != nil {
		theme = ResolveDefaultTheme(*p.Theme)
	}

	blocks := make([]CachedBioBlock, len(p.Blocks))
	for i, b := range p.Blocks {
		blocks[i] = CachedBioBlock{
			ID:        b.ID,
			UUID:      b.UUID,
			Type:      b.Type,
			Label:     cloneStringPtr(b.Label),
			URL:       cloneStringPtr(b.URL),
			LinkSlug:  cloneStringPtr(b.LinkSlug),
			Payload:   maps.Clone(b.Payload),
			SortOrder: b.SortOrder,
			IsActive:  b.IsActive,
			StartsAt:  cloneTimePtr(b.StartsAt),
			EndsAt:    cloneTimePtr(b.EndsAt),
		}
	}

	pixels := make([]links.PixelPayload, 0, len(p.Pixels))
	for _, px := range p.Pixels {
		if px.IsActive && px.DeletedAt == nil {
			pixels = append(pixels, px.ToPayload())
		}
	}

	return CachedBioPage{
		ID:             p.ID,
		UUID:           p.UUID,
		Handle:         p.Handle,
		DisplayName:    p.DisplayName,
		Bio:            cloneStringPtr(p.Bio),
		AvatarURL:      cloneStringPtr(p.AvatarURL),
		SEOTitle:       cloneStringPtr(p.SEOTitle),
		SEODescription: cloneStringPtr(p.SEODescription),
		Theme:          theme,
		QROptions:      maps.Clone(p.QROptions),
		Status:         p.Status,
		CampaignID:     cloneInt64Ptr(p.CampaignID),
		TenantID:       cloneStringPtr(p.TenantID),
		Blocks:         blocks,
		Pixels:         pixels,
	}
}

// IsPublished reports whether the bio page status is published.
func (c CachedBioPage) IsPublished() bool { return c.Status == BioPageStatusPublished }

// IsArchived reports whether the bio page status is archived.
func (c CachedBioPage) IsArchived() bool { return c.Status == BioPageStatusArchived }

// HasPixels reports whether at least one active pixel is attached.
func (c CachedBioPage) HasPixels() bool { return len(c.Pixels) > 0 }

// ActiveBlocks returns blocks that are active and within their scheduled window at now (inclusive).
func (c CachedBioPage) ActiveBlocks(now ...time.Time) []CachedBioBlock {
	ref := time.Now().UTC()
	if len(now) > 0 && !now[0].IsZero() {
		ref = now[0].UTC()
	}
	active := make([]CachedBioBlock, 0, len(c.Blocks))
	for _, b := range c.Blocks {
		if b.IsCurrentlyActive(ref) {
			active = append(active, b)
		}
	}
	return active
}

// IsCurrentlyActive reports whether b is active and within [StartsAt, EndsAt] (inclusive).
func (b CachedBioBlock) IsCurrentlyActive(now ...time.Time) bool {
	if !b.IsActive {
		return false
	}
	ref := time.Now().UTC()
	if len(now) > 0 && !now[0].IsZero() {
		ref = now[0].UTC()
	}
	if b.StartsAt != nil && b.StartsAt.After(ref) {
		return false
	}
	if b.EndsAt != nil && b.EndsAt.Before(ref) {
		return false
	}
	return true
}

// Clone returns a deep copy of c so cached values cannot alias across callers.
func (c CachedBioPage) Clone() CachedBioPage {
	out := c
	out.Bio = cloneStringPtr(c.Bio)
	out.AvatarURL = cloneStringPtr(c.AvatarURL)
	out.SEOTitle = cloneStringPtr(c.SEOTitle)
	out.SEODescription = cloneStringPtr(c.SEODescription)
	out.QROptions = maps.Clone(c.QROptions)
	out.CampaignID = cloneInt64Ptr(c.CampaignID)
	out.TenantID = cloneStringPtr(c.TenantID)
	if c.Blocks != nil {
		out.Blocks = make([]CachedBioBlock, len(c.Blocks))
		for i, b := range c.Blocks {
			out.Blocks[i] = CachedBioBlock{
				ID:        b.ID,
				UUID:      b.UUID,
				Type:      b.Type,
				Label:     cloneStringPtr(b.Label),
				URL:       cloneStringPtr(b.URL),
				LinkSlug:  cloneStringPtr(b.LinkSlug),
				Payload:   maps.Clone(b.Payload),
				SortOrder: b.SortOrder,
				IsActive:  b.IsActive,
				StartsAt:  cloneTimePtr(b.StartsAt),
				EndsAt:    cloneTimePtr(b.EndsAt),
			}
		}
	}
	if c.Pixels != nil {
		out.Pixels = make([]links.PixelPayload, len(c.Pixels))
		for i, p := range c.Pixels {
			out.Pixels[i] = links.PixelPayload{
				Provider:     p.Provider,
				PixelID:      p.PixelID,
				CustomScript: cloneStringPtr(p.CustomScript),
			}
		}
	}
	return out
}
