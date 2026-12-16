package biopage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// ListBioPages returns non-deleted bio pages matching filter ordered by ID ascending.
func (s *SQLStore) ListBioPages(ctx context.Context, filter BioPageFilter) ([]BioPage, error) {
	clauses := []string{"deleted_at IS NULL"}
	var args []any
	if filter.TenantID != nil && *filter.TenantID != "" {
		clauses = append(clauses, s.dialect.Quote(s.tenancyColumn)+" = ?")
		args = append(args, *filter.TenantID)
	}
	if filter.OwnerType != nil && *filter.OwnerType != "" {
		clauses = append(clauses, "owner_type = ?")
		args = append(args, *filter.OwnerType)
	}
	if filter.OwnerID != nil && *filter.OwnerID != "" {
		clauses = append(clauses, "owner_id = ?")
		args = append(args, *filter.OwnerID)
	}
	if filter.Status != nil {
		clauses = append(clauses, "status = ?")
		args = append(args, filter.Status.String())
	}
	if filter.CampaignID != nil {
		clauses = append(clauses, "campaign_id = ?")
		args = append(args, *filter.CampaignID)
	}

	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT id, uuid, %s, owner_type, owner_id, campaign_id, handle, display_name, bio, avatar_url, seo_title, seo_description, theme, qr_options, status, views_count, created_by, created_at, updated_at
		 FROM %s WHERE %s ORDER BY id ASC`,
		s.dialect.Quote(s.tenancyColumn), s.dialect.Quote(s.tables.BioPages), strings.Join(clauses, " AND "),
	))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []BioPage
	for rows.Next() {
		p, err := scanBioPageRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := s.hydratePageRelations(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// SyncBioPagePixels replaces the attached pixel IDs for pageID.
func (s *SQLStore) SyncBioPagePixels(ctx context.Context, pageID int64, pixelIDs []int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.replacePixelsTx(ctx, tx, pageID, pixelIDs); err != nil {
		return err
	}
	return tx.Commit()
}

// PageHandlesByPixelID returns all non-deleted page handles attached to pixelID.
func (s *SQLStore) PageHandlesByPixelID(ctx context.Context, pixelID int64) ([]HandleScope, error) {
	pagesTbl := s.dialect.Quote(s.tables.BioPages)
	pivotTbl := s.dialect.Quote(s.tables.BioPagePixel)
	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT p.handle, p.%s
		 FROM %s p
		 INNER JOIN %s bp ON bp.bio_page_id = p.id
		 WHERE bp.link_pixel_id = ? AND p.deleted_at IS NULL`,
		s.dialect.Quote(s.tenancyColumn), pagesTbl, pivotTbl,
	))
	rows, err := s.db.QueryContext(ctx, query, pixelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scopes []HandleScope
	for rows.Next() {
		var h string
		var t sql.NullString
		if err := rows.Scan(&h, &t); err != nil {
			return nil, err
		}
		scopes = append(scopes, HandleScope{Handle: h, TenantID: nullStringPtr(t)})
	}
	return scopes, rows.Err()
}

// CreateBioBlock validates and inserts a BioBlock.
func (s *SQLStore) CreateBioBlock(ctx context.Context, b *BioBlock) error {
	if err := prepareNewBioBlock(b); err != nil {
		return err
	}
	payloadJSON, err := marshalNullableJSON(b.Payload)
	if err != nil {
		return err
	}
	query := fmt.Sprintf(
		`INSERT INTO %s (uuid, bio_page_id, link_id, type, label, url, payload, sort_order, is_active, starts_at, ends_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.dialect.Quote(s.tables.BioBlocks),
	)
	id, err := s.insertReturningID(ctx, s.db, query,
		b.UUID, b.BioPageID, b.LinkID, b.Type.String(), b.Label, b.URL, payloadJSON,
		b.SortOrder, sqlBindBool(s.dialect, b.IsActive),
		sqlBindNullTime(s.dialect, b.StartsAt), sqlBindNullTime(s.dialect, b.EndsAt),
		sqlBindTime(s.dialect, b.CreatedAt), sqlBindTime(s.dialect, b.UpdatedAt),
	)
	if err != nil {
		return err
	}
	b.ID = id
	return nil
}

// FindBioBlockByID retrieves a BioBlock by ID including optional LinkSlug.
func (s *SQLStore) FindBioBlockByID(ctx context.Context, id int64) (*BioBlock, error) {
	blocksTbl := s.dialect.Quote(s.tables.BioBlocks)
	linksTbl := s.dialect.Quote(s.linksTables.Links)
	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT b.id, b.uuid, b.bio_page_id, b.link_id, l.slug, b.type, b.label, b.url, b.payload, b.sort_order, b.is_active, b.starts_at, b.ends_at, b.created_at, b.updated_at
		 FROM %s b
		 LEFT JOIN %s l ON l.id = b.link_id AND l.deleted_at IS NULL
		 WHERE b.id = ?`,
		blocksTbl, linksTbl,
	))
	b, err := scanBioBlockRow(s.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBlockNotFound
	}
	return b, err
}

// UpdateBioBlock validates and updates an existing BioBlock.
func (s *SQLStore) UpdateBioBlock(ctx context.Context, b *BioBlock) error {
	if err := ValidateBlock(b); err != nil {
		return err
	}
	payloadJSON, err := marshalNullableJSON(b.Payload)
	if err != nil {
		return err
	}
	b.UpdatedAt = time.Now().UTC()
	query := s.dialect.Rebind(fmt.Sprintf(
		`UPDATE %s SET link_id = ?, type = ?, label = ?, url = ?, payload = ?, sort_order = ?, is_active = ?, starts_at = ?, ends_at = ?, updated_at = ?
		 WHERE id = ?`,
		s.dialect.Quote(s.tables.BioBlocks),
	))
	res, err := s.db.ExecContext(ctx, query,
		b.LinkID, b.Type.String(), b.Label, b.URL, payloadJSON,
		b.SortOrder, sqlBindBool(s.dialect, b.IsActive),
		sqlBindNullTime(s.dialect, b.StartsAt), sqlBindNullTime(s.dialect, b.EndsAt),
		sqlBindTime(s.dialect, b.UpdatedAt), b.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBlockNotFound
	}
	return nil
}

// DeleteBioBlock removes a BioBlock by ID.
func (s *SQLStore) DeleteBioBlock(ctx context.Context, id int64) error {
	query := s.dialect.Rebind(fmt.Sprintf(`DELETE FROM %s WHERE id = ?`, s.dialect.Quote(s.tables.BioBlocks)))
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBlockNotFound
	}
	return nil
}

// ReorderBioBlocks updates sort_order sequentially per orderedBlockIDs inside a transaction.
func (s *SQLStore) ReorderBioBlocks(ctx context.Context, pageID int64, orderedBlockIDs []int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	blocks, err := s.loadBlocks(ctx, tx, pageID)
	if err != nil {
		return err
	}
	remaining := make(map[int64]struct{}, len(blocks))
	for _, b := range blocks {
		remaining[b.ID] = struct{}{}
	}

	stmt := s.dialect.Rebind(fmt.Sprintf(
		`UPDATE %s SET sort_order = ?, updated_at = ? WHERE id = ? AND bio_page_id = ?`,
		s.dialect.Quote(s.tables.BioBlocks),
	))
	now := sqlBindTime(s.dialect, time.Now().UTC())
	pos := 0
	for _, id := range orderedBlockIDs {
		if _, ok := remaining[id]; !ok {
			continue
		}
		if _, err := tx.ExecContext(ctx, stmt, pos, now, id, pageID); err != nil {
			return err
		}
		delete(remaining, id)
		pos++
	}
	for _, b := range blocks {
		if _, ok := remaining[b.ID]; !ok {
			continue
		}
		if _, err := tx.ExecContext(ctx, stmt, pos, now, b.ID, pageID); err != nil {
			return err
		}
		pos++
	}
	return tx.Commit()
}

// RecordView inserts a BioPageView and atomically increments bio_pages.views_count.
func (s *SQLStore) RecordView(ctx context.Context, v *BioPageView) error {
	if v == nil {
		return nil
	}
	if v.CreatedAt.IsZero() {
		v.CreatedAt = time.Now().UTC()
	}
	if v.DeviceType == "" {
		v.DeviceType = links.DeviceOther
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	insertSQL := fmt.Sprintf(
		`INSERT INTO %s (bio_page_id, campaign_id, %s, ip_hash, country_code, city, device_type, os, browser, referrer_domain, referrer_url, is_robot, is_qr_scan, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.dialect.Quote(s.tables.BioPageViews), s.dialect.Quote(s.tenancyColumn),
	)
	id, err := s.insertReturningID(ctx, tx, insertSQL,
		v.BioPageID, v.CampaignID, v.TenantID, v.IPHash, v.CountryCode, v.City,
		v.DeviceType.String(), v.OS, v.Browser, v.ReferrerDomain, v.ReferrerURL,
		sqlBindBool(s.dialect, v.IsRobot), sqlBindBool(s.dialect, v.IsQRScan), sqlBindTime(s.dialect, v.CreatedAt),
	)
	if err != nil {
		return err
	}
	v.ID = id

	incSQL := s.dialect.Rebind(fmt.Sprintf(
		`UPDATE %s SET views_count = views_count + 1 WHERE id = ? AND deleted_at IS NULL`,
		s.dialect.Quote(s.tables.BioPages),
	))
	if _, err := tx.ExecContext(ctx, incSQL, v.BioPageID); err != nil {
		return err
	}
	return tx.Commit()
}
