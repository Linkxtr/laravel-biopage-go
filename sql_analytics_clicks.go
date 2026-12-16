package biopage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// SummaryMetrics computes view, unique visitor, QR scan, bot, and block click counters via SQL.
func (s *SQLStore) SummaryMetrics(ctx context.Context, pageID int64, filter AnalyticsFilter) (totalViews, uniqueVisitors, qrScans, botViews, totalBlockClicks int, err error) {
	viewsTbl := s.dialect.Quote(s.tables.BioPageViews)
	where, args := s.viewWhereClauses("", pageID, filter)
	viewSQL := s.dialect.Rebind(fmt.Sprintf(
		`SELECT COUNT(*), COUNT(DISTINCT ip_hash),
		        COALESCE(SUM(CASE WHEN is_qr_scan = %s THEN 1 ELSE 0 END), 0),
		        COALESCE(SUM(CASE WHEN is_robot = %s THEN 1 ELSE 0 END), 0)
		 FROM %s%s`,
		sqlTrueLiteral(s.dialect), sqlTrueLiteral(s.dialect), viewsTbl, where,
	))
	if err = s.db.QueryRowContext(ctx, viewSQL, args...).Scan(&totalViews, &uniqueVisitors, &qrScans, &botViews); err != nil {
		return 0, 0, 0, 0, 0, err
	}

	clicksTbl := s.dialect.Quote(s.linksTables.LinkClicks)
	blocksTbl := s.dialect.Quote(s.tables.BioBlocks)
	clickWhere, clickArgs := s.clickWhereClauses("k.", pageID, filter)
	clickSQL := s.dialect.Rebind(fmt.Sprintf(
		`SELECT COUNT(*)
		 FROM %s k
		 INNER JOIN %s b ON b.link_id = k.link_id%s`,
		clicksTbl, blocksTbl, clickWhere,
	))
	if err = s.db.QueryRowContext(ctx, clickSQL, clickArgs...).Scan(&totalBlockClicks); err != nil {
		return 0, 0, 0, 0, 0, err
	}
	return totalViews, uniqueVisitors, qrScans, botViews, totalBlockClicks, nil
}

// BlockClickBreakdown returns click metrics for all link or link-backed blocks ordered by sort_order ASC, id ASC.
func (s *SQLStore) BlockClickBreakdown(ctx context.Context, pageID int64, totalViews int, filter AnalyticsFilter) ([]BlockClickBreakdownRow, error) {
	blocks, err := s.loadLinkableBlocks(ctx, pageID)
	if err != nil {
		return nil, err
	}
	var linkIDs []int64
	for _, b := range blocks {
		if b.LinkID != nil {
			linkIDs = append(linkIDs, *b.LinkID)
		}
	}

	type clickAgg struct {
		total  int
		unique int
		qr     int
	}
	aggByLink := make(map[int64]clickAgg)
	if len(linkIDs) > 0 {
		m, err := s.aggregateClicksByLinkID(ctx, linkIDs, filter)
		if err != nil {
			return nil, err
		}
		for k, v := range m {
			aggByLink[k] = clickAgg{total: v.total, unique: v.unique, qr: v.qr}
		}
	}

	out := make([]BlockClickBreakdownRow, 0, len(blocks))
	for _, b := range blocks {
		var agg clickAgg
		if b.LinkID != nil {
			agg = aggByLink[*b.LinkID]
		}
		out = append(out, BlockClickBreakdownRow{
			BlockID:        b.ID,
			BlockUUID:      b.UUID,
			Type:           b.Type.String(),
			Label:          b.Label,
			URL:            b.URL,
			LinkID:         b.LinkID,
			LinkSlug:       b.LinkSlug,
			TotalClicks:    agg.total,
			UniqueVisitors: agg.unique,
			QRScans:        agg.qr,
			CTRPercentage:  roundCTR(agg.total, totalViews),
		})
	}
	return out, nil
}

// CountryByBlockMatrix aggregates clicks and unique visitors by country code and bio block.
func (s *SQLStore) CountryByBlockMatrix(ctx context.Context, pageID int64, filter AnalyticsFilter) ([]CountryBlockMatrixRow, error) {
	clicksTbl := s.dialect.Quote(s.linksTables.LinkClicks)
	linksTbl := s.dialect.Quote(s.linksTables.Links)
	blocksTbl := s.dialect.Quote(s.tables.BioBlocks)
	countryExpr := sqlCoalesceEmpty("k.country_code", "UNKNOWN")
	where, args := s.clickWhereClauses("k.", pageID, filter)

	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT %s AS country_code, b.id, b.label, l.slug,
		        COUNT(*) AS total_clicks, COUNT(DISTINCT k.ip_hash) AS unique_visitors
		 FROM %s k
		 INNER JOIN %s l ON l.id = k.link_id
		 INNER JOIN %s b ON b.link_id = l.id%s
		 GROUP BY %s, b.id, b.label, l.slug
		 ORDER BY total_clicks DESC, b.id ASC, country_code ASC`,
		countryExpr, clicksTbl, linksTbl, blocksTbl, where, countryExpr,
	))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CountryBlockMatrixRow
	for rows.Next() {
		var row CountryBlockMatrixRow
		var label, slug sql.NullString
		if err := rows.Scan(&row.CountryCode, &row.BlockID, &label, &slug, &row.TotalClicks, &row.UniqueVisitors); err != nil {
			return nil, err
		}
		row.Label = nullStringPtr(label)
		row.LinkSlug = nullStringPtr(slug)
		out = append(out, row)
	}
	return out, rows.Err()
}

type sqlClickAgg struct {
	total  int
	unique int
	qr     int
}

func (s *SQLStore) aggregateClicksByLinkID(ctx context.Context, linkIDs []int64, filter AnalyticsFilter) (map[int64]sqlClickAgg, error) {
	placeholders := make([]string, len(linkIDs))
	args := make([]any, 0, len(linkIDs)+3)
	for i, id := range linkIDs {
		placeholders[i] = "?"
		args = append(args, id)
	}
	clauses := []string{fmt.Sprintf("link_id IN (%s)", strings.Join(placeholders, ", "))}
	if filter.From != nil {
		clauses = append(clauses, "created_at >= ?")
		args = append(args, sqlBindTime(s.dialect, *filter.From))
	}
	if filter.To != nil {
		clauses = append(clauses, "created_at <= ?")
		args = append(args, sqlBindTime(s.dialect, *filter.To))
	}
	if filter.TenantID != nil && *filter.TenantID != "" {
		clauses = append(clauses, s.dialect.Quote(s.tenancyColumn)+" = ?")
		args = append(args, *filter.TenantID)
	}

	clicksTbl := s.dialect.Quote(s.linksTables.LinkClicks)
	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT link_id, COUNT(*), COUNT(DISTINCT ip_hash),
		        COALESCE(SUM(CASE WHEN is_qr_scan = %s THEN 1 ELSE 0 END), 0)
		 FROM %s WHERE %s GROUP BY link_id`,
		sqlTrueLiteral(s.dialect), clicksTbl, strings.Join(clauses, " AND "),
	))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[int64]sqlClickAgg)
	for rows.Next() {
		var linkID int64
		var a sqlClickAgg
		if err := rows.Scan(&linkID, &a.total, &a.unique, &a.qr); err != nil {
			return nil, err
		}
		out[linkID] = a
	}
	return out, rows.Err()
}

func (s *SQLStore) loadLinkableBlocks(ctx context.Context, pageID int64) ([]BioBlock, error) {
	blocks, err := s.loadBlocks(ctx, s.db, pageID)
	if err != nil {
		return nil, err
	}
	var out []BioBlock
	for _, b := range blocks {
		if b.Type == BlockTypeLink || b.LinkID != nil {
			out = append(out, b)
		}
	}
	return out, nil
}

func (s *SQLStore) clickWhereClauses(alias string, pageID int64, filter AnalyticsFilter) (string, []any) {
	clauses := []string{"b.bio_page_id = ?"}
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
