package biopage

import "context"

// Analytics exposes portable view and click-funnel aggregations matching SPEC.md section 7.
type Analytics struct {
	store BioPageStore
}

// NewAnalytics constructs an Analytics facade backed by store.
func NewAnalytics(store BioPageStore) *Analytics {
	return &Analytics{store: store}
}

// Summary computes high-level view, unique visitor, QR scan, human/bot, click, and CTR metrics.
func (a *Analytics) Summary(ctx context.Context, page *BioPage, filter AnalyticsFilter) (BioPageAnalyticsSummary, error) {
	if page == nil {
		return BioPageAnalyticsSummary{}, ErrBioPageNotFound
	}
	tv, uv, qr, bots, clicks, err := a.store.SummaryMetrics(ctx, page.ID, filter)
	if err != nil {
		return BioPageAnalyticsSummary{}, err
	}
	return BioPageAnalyticsSummary{
		BioPageID:        page.ID,
		Handle:           page.Handle,
		TotalViews:       tv,
		UniqueVisitors:   uv,
		QRScans:          qr,
		HumanViews:       tv - bots,
		BotViews:         bots,
		TotalBlockClicks: clicks,
		ClickThroughRate: roundCTR(clicks, tv),
	}, nil
}

// ViewsPerDay returns daily view aggregations sorted ascending by date.
func (a *Analytics) ViewsPerDay(ctx context.Context, page *BioPage, filter AnalyticsFilter) ([]DailyBioViewsPoint, error) {
	if page == nil {
		return nil, ErrBioPageNotFound
	}
	return a.store.ViewsPerDay(ctx, page.ID, filter)
}

// ViewsByCountry returns views grouped by country_code ("UNKNOWN" when empty/null).
func (a *Analytics) ViewsByCountry(ctx context.Context, page *BioPage, filter AnalyticsFilter) ([]CountryViewsBreakdownRow, error) {
	if page == nil {
		return nil, ErrBioPageNotFound
	}
	return a.store.ViewsByCountry(ctx, page.ID, filter)
}

// ViewsByDevice returns views grouped by device_type.
func (a *Analytics) ViewsByDevice(ctx context.Context, page *BioPage, filter AnalyticsFilter) ([]DeviceViewsBreakdownRow, error) {
	if page == nil {
		return nil, ErrBioPageNotFound
	}
	return a.store.ViewsByDevice(ctx, page.ID, filter)
}

// TopReferrers returns top referrer domains ("DIRECT" when empty/null) up to limit (default 10).
func (a *Analytics) TopReferrers(ctx context.Context, page *BioPage, filter AnalyticsFilter, limit int) ([]ReferrerBreakdownRow, error) {
	if page == nil {
		return nil, ErrBioPageNotFound
	}
	if limit <= 0 {
		limit = 10
	}
	return a.store.TopReferrers(ctx, page.ID, filter, limit)
}

// BlockClickBreakdown returns click-funnel metrics for each link or link-backed block.
func (a *Analytics) BlockClickBreakdown(ctx context.Context, page *BioPage, filter AnalyticsFilter) ([]BlockClickBreakdownRow, error) {
	if page == nil {
		return nil, ErrBioPageNotFound
	}
	tv, _, _, _, _, err := a.store.SummaryMetrics(ctx, page.ID, filter)
	if err != nil {
		return nil, err
	}
	return a.store.BlockClickBreakdown(ctx, page.ID, tv, filter)
}

// CountryByBlockMatrix returns click volume grouped by country_code and block.
func (a *Analytics) CountryByBlockMatrix(ctx context.Context, page *BioPage, filter AnalyticsFilter) ([]CountryBlockMatrixRow, error) {
	if page == nil {
		return nil, ErrBioPageNotFound
	}
	return a.store.CountryByBlockMatrix(ctx, page.ID, filter)
}
