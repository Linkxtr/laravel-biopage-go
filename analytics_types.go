package biopage

import "time"

// BioPageFilter scopes bio page listing queries.
type BioPageFilter struct {
	TenantID   *string
	OwnerType  *string
	OwnerID    *string
	Status     *BioPageStatus
	CampaignID *int64
}

// AnalyticsFilter scopes analytics aggregation queries across time and tenant.
type AnalyticsFilter struct {
	From     *time.Time
	To       *time.Time
	TenantID *string
}

// BioPageAnalyticsSummary summarizes views, unique visitors, QR scans, human/bot views, clicks, and CTR.
type BioPageAnalyticsSummary struct {
	BioPageID        int64   `json:"bioPageId"`
	Handle           string  `json:"handle"`
	TotalViews       int     `json:"totalViews"`
	UniqueVisitors   int     `json:"uniqueVisitors"`
	QRScans          int     `json:"qrScans"`
	HumanViews       int     `json:"humanViews"`
	BotViews         int     `json:"botViews"`
	TotalBlockClicks int     `json:"totalBlockClicks"`
	ClickThroughRate float64 `json:"clickThroughRate"`
}

// DailyBioViewsPoint represents daily bio page view metrics sorted ascending by Date.
type DailyBioViewsPoint struct {
	Date           string `json:"date"`
	TotalViews     int    `json:"totalViews"`
	UniqueVisitors int    `json:"uniqueVisitors"`
	QRScans        int    `json:"qrScans"`
}

// CountryViewsBreakdownRow represents view counts per country code ("UNKNOWN" when empty/null).
type CountryViewsBreakdownRow struct {
	CountryCode    string `json:"countryCode"`
	TotalViews     int    `json:"totalViews"`
	UniqueVisitors int    `json:"uniqueVisitors"`
}

// DeviceViewsBreakdownRow represents view counts per device type.
type DeviceViewsBreakdownRow struct {
	DeviceType     string `json:"deviceType"`
	TotalViews     int    `json:"totalViews"`
	UniqueVisitors int    `json:"uniqueVisitors"`
}

// ReferrerBreakdownRow represents view counts per referrer domain ("DIRECT" when empty/null).
type ReferrerBreakdownRow struct {
	ReferrerDomain string `json:"referrerDomain"`
	TotalViews     int    `json:"totalViews"`
	UniqueVisitors int    `json:"uniqueVisitors"`
}

// BlockClickBreakdownRow represents click-funnel metrics for a single link or link-backed block.
type BlockClickBreakdownRow struct {
	BlockID        int64   `json:"blockId"`
	BlockUUID      string  `json:"blockUuid"`
	Type           string  `json:"type"`
	Label          *string `json:"label"`
	URL            *string `json:"url"`
	LinkID         *int64  `json:"linkId"`
	LinkSlug       *string `json:"linkSlug"`
	TotalClicks    int     `json:"totalClicks"`
	UniqueVisitors int     `json:"uniqueVisitors"`
	QRScans        int     `json:"qrScans"`
	CTRPercentage  float64 `json:"ctrPercentage"`
}

// CountryBlockMatrixRow represents click volume per country and block.
type CountryBlockMatrixRow struct {
	CountryCode    string  `json:"countryCode"`
	BlockID        int64   `json:"blockId"`
	Label          *string `json:"label"`
	LinkSlug       *string `json:"linkSlug"`
	TotalClicks    int     `json:"totalClicks"`
	UniqueVisitors int     `json:"uniqueVisitors"`
}

func cloneStringPtr(v *string) *string {
	if v == nil {
		return nil
	}
	cp := *v
	return &cp
}

func cloneInt64Ptr(v *int64) *int64 {
	if v == nil {
		return nil
	}
	cp := *v
	return &cp
}

func cloneTimePtr(v *time.Time) *time.Time {
	if v == nil {
		return nil
	}
	cp := *v
	return &cp
}
