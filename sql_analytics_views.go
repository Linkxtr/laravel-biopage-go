package biopage

import (
	"context"
	"fmt"
	"strings"
)

// BuildViewsPerDayQuery constructs the dialect-rebound SQL query for ViewsPerDay.
func (s *SQLStore) BuildViewsPerDayQuery(pageID int64, filter AnalyticsFilter) (string, []any) {
	viewsTbl := s.dialect.Quote(s.tables.BioPageViews)
	dateExpr := s.dialect.DateTruncExpr("created_at")
	where, args := s.viewWhereClauses("", pageID, filter)

	rawSQL := fmt.Sprintf(
		`SELECT %s AS view_date, COUNT(*) AS total_views, COUNT(DISTINCT ip_hash) AS unique_visitors,
		        COALESCE(SUM(CASE WHEN is_qr_scan = %s THEN 1 ELSE 0 END), 0) AS qr_scans
		 FROM %s%s
		 GROUP BY %s
		 ORDER BY view_date ASC`,
		dateExpr, sqlTrueLiteral(s.dialect), viewsTbl, where, dateExpr,
	)
	return s.dialect.Rebind(rawSQL), args
}

// ViewsPerDay aggregates views, unique visitors, and QR scans grouped by YYYY-MM-DD ascending.
func (s *SQLStore) ViewsPerDay(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]DailyBioViewsPoint, error) {
	query, args := s.BuildViewsPerDayQuery(pageID, filter)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DailyBioViewsPoint
	for rows.Next() {
		var pt DailyBioViewsPoint
		if err := rows.Scan(&pt.Date, &pt.TotalViews, &pt.UniqueVisitors, &pt.QRScans); err != nil {
			return nil, err
		}
		out = append(out, pt)
	}
	return out, rows.Err()
}

// ViewsByCountry aggregates views grouped by country_code ("UNKNOWN" when empty/null).
func (s *SQLStore) ViewsByCountry(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]CountryViewsBreakdownRow, error) {
	expr := sqlCoalesceEmpty("country_code", "UNKNOWN")
	rows, err := s.groupedViewBreakdown(ctx, pageID, expr, "country_code", filter, 0)
	if err != nil {
		return nil, err
	}
	out := make([]CountryViewsBreakdownRow, len(rows))
	for i, r := range rows {
		out[i] = CountryViewsBreakdownRow{CountryCode: r.key, TotalViews: r.total, UniqueVisitors: r.unique}
	}
	return out, nil
}

// ViewsByDevice aggregates views grouped by device_type.
func (s *SQLStore) ViewsByDevice(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]DeviceViewsBreakdownRow, error) {
	rows, err := s.groupedViewBreakdown(ctx, pageID, "device_type", "device_type", filter, 0)
	if err != nil {
		return nil, err
	}
	out := make([]DeviceViewsBreakdownRow, len(rows))
	for i, r := range rows {
		out[i] = DeviceViewsBreakdownRow{DeviceType: r.key, TotalViews: r.total, UniqueVisitors: r.unique}
	}
	return out, nil
}

// BuildTopReferrersQuery constructs the dialect-rebound SQL query for TopReferrers.
func (s *SQLStore) BuildTopReferrersQuery(pageID int64, filter AnalyticsFilter, limit int) (string, []any) {
	expr := sqlCoalesceEmpty("referrer_domain", "DIRECT")
	return s.buildGroupedViewQuery(pageID, expr, "referrer_domain", filter, limit)
}

// TopReferrers returns top referrer domains ("DIRECT" when empty/null) up to limit.
func (s *SQLStore) TopReferrers(ctx context.Context, pageID int64, filter AnalyticsFilter, limit int) ([]ReferrerBreakdownRow, error) {
	expr := sqlCoalesceEmpty("referrer_domain", "DIRECT")
	rows, err := s.groupedViewBreakdown(ctx, pageID, expr, "referrer_domain", filter, limit)
	if err != nil {
		return nil, err
	}
	out := make([]ReferrerBreakdownRow, len(rows))
	for i, r := range rows {
		out[i] = ReferrerBreakdownRow{ReferrerDomain: r.key, TotalViews: r.total, UniqueVisitors: r.unique}
	}
	return out, nil
}

func (s *SQLStore) buildGroupedViewQuery(pageID int64, keyExpr, alias string, filter AnalyticsFilter, limit int) (string, []any) {
	viewsTbl := s.dialect.Quote(s.tables.BioPageViews)
	where, args := s.viewWhereClauses("", pageID, filter)
	limitClause := ""
	if limit > 0 {
		if s.dialect == DialectSQLServer {
			limitClause = " OFFSET 0 ROWS FETCH NEXT ? ROWS ONLY"
		} else {
			limitClause = " LIMIT ?"
		}
		args = append(args, limit)
	}
	rawSQL := fmt.Sprintf(
		`SELECT %s AS %s, COUNT(*) AS total_views, COUNT(DISTINCT ip_hash) AS unique_visitors
		 FROM %s%s
		 GROUP BY %s
		 ORDER BY total_views DESC, %s ASC%s`,
		keyExpr, alias, viewsTbl, where, keyExpr, alias, limitClause,
	)
	return s.dialect.Rebind(rawSQL), args
}

func (s *SQLStore) groupedViewBreakdown(ctx context.Context, pageID int64, keyExpr, alias string, filter AnalyticsFilter, limit int) ([]viewGroupRow, error) {
	query, args := s.buildGroupedViewQuery(pageID, keyExpr, alias, filter, limit)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []viewGroupRow
	for rows.Next() {
		var r viewGroupRow
		if err := rows.Scan(&r.key, &r.total, &r.unique); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) viewWhereClauses(alias string, pageID int64, filter AnalyticsFilter) (string, []any) {
	clauses := []string{alias + "bio_page_id = ?"}
	args := []any{pageID}
	if filter.From != nil {
		clauses = append(clauses, alias+"created_at >= ?")
		args = append(args, sqlBindTime(s.dialect, *filter.From))
	}
	if filter.To != nil {
		clauses = append(clauses, alias+"created_at <= ?")
		args = append(args, sqlBindTime(s.dialect, *filter.To))
	}
	if filter.TenantID != nil && *filter.TenantID != "" {
		clauses = append(clauses, alias+s.dialect.Quote(s.tenancyColumn)+" = ?")
		args = append(args, *filter.TenantID)
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}
