package biopage

import (
	"context"
	"sort"
)

// SummaryMetrics computes high-level view and block click counters for pageID.
func (s *MemoryStore) SummaryMetrics(_ context.Context, pageID int64, filter AnalyticsFilter) (totalViews, uniqueVisitors, qrScans, botViews, totalBlockClicks int, err error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	visitors := make(map[string]struct{})
	for _, v := range s.views {
		if !viewMatches(v, pageID, filter) {
			continue
		}
		totalViews++
		visitors[v.IPHash] = struct{}{}
		if v.IsQRScan {
			qrScans++
		}
		if v.IsRobot {
			botViews++
		}
	}
	uniqueVisitors = len(visitors)

	linkIDs := s.pageLinkIDSetLocked(pageID)
	if len(linkIDs) > 0 {
		for _, c := range s.clicks {
			if _, ok := linkIDs[c.LinkID]; !ok {
				continue
			}
			if !tenantMatches(c.TenantID, filter.TenantID) || !timeMatchesFilter(c.CreatedAt, filter) {
				continue
			}
			totalBlockClicks++
		}
	}
	return totalViews, uniqueVisitors, qrScans, botViews, totalBlockClicks, nil
}

// ViewsPerDay returns daily view aggregations sorted ascending by YYYY-MM-DD.
func (s *MemoryStore) ViewsPerDay(_ context.Context, pageID int64, filter AnalyticsFilter) ([]DailyBioViewsPoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type dayAgg struct {
		total    int
		visitors map[string]struct{}
		qr       int
	}
	byDay := make(map[string]*dayAgg)
	for _, v := range s.views {
		if !viewMatches(v, pageID, filter) {
			continue
		}
		day := v.CreatedAt.UTC().Format("2006-01-02")
		agg := byDay[day]
		if agg == nil {
			agg = &dayAgg{visitors: make(map[string]struct{})}
			byDay[day] = agg
		}
		agg.total++
		agg.visitors[v.IPHash] = struct{}{}
		if v.IsQRScan {
			agg.qr++
		}
	}

	out := make([]DailyBioViewsPoint, 0, len(byDay))
	for day, agg := range byDay {
		out = append(out, DailyBioViewsPoint{
			Date:           day,
			TotalViews:     agg.total,
			UniqueVisitors: len(agg.visitors),
			QRScans:        agg.qr,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

// ViewsByCountry returns views grouped by country_code ("UNKNOWN" when empty) sorted by totalViews DESC, countryCode ASC.
func (s *MemoryStore) ViewsByCountry(_ context.Context, pageID int64, filter AnalyticsFilter) ([]CountryViewsBreakdownRow, error) {
	groups := s.groupViewsByKey(pageID, filter, func(v BioPageView) string {
		return normalizeCountryOrUnknown(v.CountryCode)
	})
	out := make([]CountryViewsBreakdownRow, len(groups))
	for i, g := range groups {
		out[i] = CountryViewsBreakdownRow{CountryCode: g.key, TotalViews: g.total, UniqueVisitors: g.unique}
	}
	return out, nil
}

// ViewsByDevice returns views grouped by device_type sorted by totalViews DESC, deviceType ASC.
func (s *MemoryStore) ViewsByDevice(_ context.Context, pageID int64, filter AnalyticsFilter) ([]DeviceViewsBreakdownRow, error) {
	groups := s.groupViewsByKey(pageID, filter, func(v BioPageView) string {
		return v.DeviceType.String()
	})
	out := make([]DeviceViewsBreakdownRow, len(groups))
	for i, g := range groups {
		out[i] = DeviceViewsBreakdownRow{DeviceType: g.key, TotalViews: g.total, UniqueVisitors: g.unique}
	}
	return out, nil
}

// TopReferrers returns top referrer domains ("DIRECT" when empty) sorted by totalViews DESC, referrerDomain ASC.
func (s *MemoryStore) TopReferrers(_ context.Context, pageID int64, filter AnalyticsFilter, limit int) ([]ReferrerBreakdownRow, error) {
	groups := s.groupViewsByKey(pageID, filter, func(v BioPageView) string {
		return normalizeReferrerOrDirect(v.ReferrerDomain)
	})
	if limit > 0 && len(groups) > limit {
		groups = groups[:limit]
	}
	out := make([]ReferrerBreakdownRow, len(groups))
	for i, g := range groups {
		out[i] = ReferrerBreakdownRow{ReferrerDomain: g.key, TotalViews: g.total, UniqueVisitors: g.unique}
	}
	return out, nil
}

// BlockClickBreakdown returns click metrics for all link or link-backed blocks ordered by sort_order ASC, id ASC.
func (s *MemoryStore) BlockClickBreakdown(ctx context.Context, pageID int64, totalViews int, filter AnalyticsFilter) ([]BlockClickBreakdownRow, error) {
	s.mu.RLock()
	blocks := s.collectBlocksLocked(pageID)
	type clickAgg struct {
		total    int
		visitors map[string]struct{}
		qr       int
	}
	byLink := make(map[int64]*clickAgg)
	for _, c := range s.clicks {
		if !tenantMatches(c.TenantID, filter.TenantID) || !timeMatchesFilter(c.CreatedAt, filter) {
			continue
		}
		agg := byLink[c.LinkID]
		if agg == nil {
			agg = &clickAgg{visitors: make(map[string]struct{})}
			byLink[c.LinkID] = agg
		}
		agg.total++
		agg.visitors[c.IPHash] = struct{}{}
		if c.IsQRScan {
			agg.qr++
		}
	}
	s.mu.RUnlock()

	var out []BlockClickBreakdownRow
	for _, b := range blocks {
		if b.Type != BlockTypeLink && b.LinkID == nil {
			continue
		}
		var slugPtr *string
		if b.LinkID != nil {
			if lnk, err := s.innerLinks.FindLinkByID(ctx, *b.LinkID, nil); err == nil && lnk != nil {
				sl := lnk.Slug
				slugPtr = &sl
			}
		}
		var clicks, uniq, qr int
		if b.LinkID != nil {
			if agg := byLink[*b.LinkID]; agg != nil {
				clicks = agg.total
				uniq = len(agg.visitors)
				qr = agg.qr
			}
		}
		out = append(out, BlockClickBreakdownRow{
			BlockID:        b.ID,
			BlockUUID:      b.UUID,
			Type:           b.Type.String(),
			Label:          cloneStringPtr(b.Label),
			URL:            cloneStringPtr(b.URL),
			LinkID:         cloneInt64Ptr(b.LinkID),
			LinkSlug:       slugPtr,
			TotalClicks:    clicks,
			UniqueVisitors: uniq,
			QRScans:        qr,
			CTRPercentage:  roundCTR(clicks, totalViews),
		})
	}
	return out, nil
}

// CountryByBlockMatrix aggregates clicks and unique visitors by country code and bio block.
func (s *MemoryStore) CountryByBlockMatrix(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]CountryBlockMatrixRow, error) {
	s.mu.RLock()
	blocks := s.collectBlocksLocked(pageID)
	blockByLink := make(map[int64]BioBlock)
	for _, b := range blocks {
		if b.LinkID != nil {
			blockByLink[*b.LinkID] = b
		}
	}
	type key struct {
		country string
		blockID int64
	}
	type agg struct {
		label    *string
		linkID   int64
		total    int
		visitors map[string]struct{}
	}
	matrix := make(map[key]*agg)
	for _, c := range s.clicks {
		blk, ok := blockByLink[c.LinkID]
		if !ok || !tenantMatches(c.TenantID, filter.TenantID) || !timeMatchesFilter(c.CreatedAt, filter) {
			continue
		}
		k := key{country: normalizeCountryOrUnknown(c.CountryCode), blockID: blk.ID}
		entry := matrix[k]
		if entry == nil {
			entry = &agg{label: cloneStringPtr(blk.Label), linkID: c.LinkID, visitors: make(map[string]struct{})}
			matrix[k] = entry
		}
		entry.total++
		entry.visitors[c.IPHash] = struct{}{}
	}
	s.mu.RUnlock()

	out := make([]CountryBlockMatrixRow, 0, len(matrix))
	for k, entry := range matrix {
		var slugPtr *string
		if lnk, err := s.innerLinks.FindLinkByID(ctx, entry.linkID, nil); err == nil && lnk != nil {
			sl := lnk.Slug
			slugPtr = &sl
		}
		out = append(out, CountryBlockMatrixRow{
			CountryCode:    k.country,
			BlockID:        k.blockID,
			Label:          entry.label,
			LinkSlug:       slugPtr,
			TotalClicks:    entry.total,
			UniqueVisitors: len(entry.visitors),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TotalClicks != out[j].TotalClicks {
			return out[i].TotalClicks > out[j].TotalClicks
		}
		if out[i].BlockID != out[j].BlockID {
			return out[i].BlockID < out[j].BlockID
		}
		return out[i].CountryCode < out[j].CountryCode
	})
	return out, nil
}

type viewGroupRow struct {
	key    string
	total  int
	unique int
}

func (s *MemoryStore) groupViewsByKey(pageID int64, filter AnalyticsFilter, keyFn func(BioPageView) string) []viewGroupRow {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type agg struct {
		total    int
		visitors map[string]struct{}
	}
	byKey := make(map[string]*agg)
	for _, v := range s.views {
		if !viewMatches(v, pageID, filter) {
			continue
		}
		k := keyFn(v)
		a := byKey[k]
		if a == nil {
			a = &agg{visitors: make(map[string]struct{})}
			byKey[k] = a
		}
		a.total++
		a.visitors[v.IPHash] = struct{}{}
	}

	rows := make([]viewGroupRow, 0, len(byKey))
	for k, a := range byKey {
		rows = append(rows, viewGroupRow{key: k, total: a.total, unique: len(a.visitors)})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].total != rows[j].total {
			return rows[i].total > rows[j].total
		}
		return rows[i].key < rows[j].key
	})
	return rows
}

func (s *MemoryStore) pageLinkIDSetLocked(pageID int64) map[int64]struct{} {
	set := make(map[int64]struct{})
	for _, b := range s.blocks {
		if b.BioPageID == pageID && b.LinkID != nil {
			set[*b.LinkID] = struct{}{}
		}
	}
	return set
}

func viewMatches(v BioPageView, pageID int64, filter AnalyticsFilter) bool {
	if v.BioPageID != pageID {
		return false
	}
	if !tenantMatches(v.TenantID, filter.TenantID) {
		return false
	}
	return timeMatchesFilter(v.CreatedAt, filter)
}
