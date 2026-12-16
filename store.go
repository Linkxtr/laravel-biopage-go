package biopage

import (
	"context"
	"math"
	"strings"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
	"github.com/google/uuid"
)

// HandleScope identifies a cached handle and optional tenant namespace for invalidation.
type HandleScope struct {
	Handle   string
	TenantID *string
}

// BioPageStore abstracts persistence for bio pages, blocks, pixel links, views, and analytics.
type BioPageStore interface {
	LinkStore() links.LinkStore

	CreateBioPage(ctx context.Context, page *BioPage, pixelIDs []int64) error
	UpdateBioPage(ctx context.Context, page *BioPage, pixelIDs *[]int64) error
	DeleteBioPage(ctx context.Context, id int64, tenantID *string) error
	FindBioPageByID(ctx context.Context, id int64, tenantID *string) (*BioPage, error)
	FindBioPageByHandle(ctx context.Context, handle string, tenantID *string) (*BioPage, error)
	ListBioPages(ctx context.Context, filter BioPageFilter) ([]BioPage, error)
	SyncBioPagePixels(ctx context.Context, pageID int64, pixelIDs []int64) error
	PageHandlesByPixelID(ctx context.Context, pixelID int64) ([]HandleScope, error)

	CreateBioBlock(ctx context.Context, block *BioBlock) error
	FindBioBlockByID(ctx context.Context, id int64) (*BioBlock, error)
	UpdateBioBlock(ctx context.Context, block *BioBlock) error
	DeleteBioBlock(ctx context.Context, id int64) error
	ReorderBioBlocks(ctx context.Context, pageID int64, orderedBlockIDs []int64) error

	RecordView(ctx context.Context, view *BioPageView) error

	SummaryMetrics(ctx context.Context, pageID int64, filter AnalyticsFilter) (totalViews, uniqueVisitors, qrScans, botViews, totalBlockClicks int, err error)
	ViewsPerDay(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]DailyBioViewsPoint, error)
	ViewsByCountry(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]CountryViewsBreakdownRow, error)
	ViewsByDevice(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]DeviceViewsBreakdownRow, error)
	TopReferrers(ctx context.Context, pageID int64, filter AnalyticsFilter, limit int) ([]ReferrerBreakdownRow, error)
	BlockClickBreakdown(ctx context.Context, pageID int64, totalViews int, filter AnalyticsFilter) ([]BlockClickBreakdownRow, error)
	CountryByBlockMatrix(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]CountryBlockMatrixRow, error)
}

func prepareNewBioPage(p *BioPage, cfg Config) error {
	if err := ValidateBioPage(p, cfg, true); err != nil {
		return err
	}
	if p.UUID == "" {
		p.UUID = uuid.NewString()
	}
	if p.Theme == nil {
		def := ResolveDefaultTheme(cfg.Theme)
		p.Theme = &def
	}
	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = now
	}
	return nil
}

func prepareNewBioBlock(b *BioBlock) error {
	if err := ValidateBlock(b); err != nil {
		return err
	}
	if b.UUID == "" {
		b.UUID = uuid.NewString()
	}
	now := time.Now().UTC()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = now
	}
	return nil
}

func tenantMatches(recordTenant, queryTenant *string) bool {
	if queryTenant == nil || *queryTenant == "" {
		return true
	}
	return recordTenant != nil && *recordTenant == *queryTenant
}

func timeMatchesFilter(ts time.Time, filter AnalyticsFilter) bool {
	if filter.From != nil && ts.Before(*filter.From) {
		return false
	}
	if filter.To != nil && ts.After(*filter.To) {
		return false
	}
	return true
}

func normalizeCountryOrUnknown(raw *string) string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return "UNKNOWN"
	}
	return strings.TrimSpace(*raw)
}

func normalizeReferrerOrDirect(raw *string) string {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return "DIRECT"
	}
	return strings.TrimSpace(*raw)
}

func roundCTR(clicks, views int) float64 {
	if views <= 0 {
		return 0.0
	}
	return math.Round((float64(clicks)/float64(views))*10000) / 100
}
