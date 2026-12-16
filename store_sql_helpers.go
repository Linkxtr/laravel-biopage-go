package biopage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

type sqlExecQuerier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type sqlQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (s *SQLStore) insertReturningID(ctx context.Context, q sqlExecQuerier, rawQuery string, args ...any) (int64, error) {
	switch s.dialect {
	case DialectPostgres:
		rebound := s.dialect.Rebind(rawQuery + " RETURNING id")
		var id int64
		if err := q.QueryRowContext(ctx, rebound, args...).Scan(&id); err != nil {
			return 0, err
		}
		return id, nil
	case DialectSQLServer:
		idx := strings.Index(strings.ToUpper(rawQuery), "VALUES")
		withOutput := rawQuery
		if idx > 0 {
			withOutput = rawQuery[:idx] + "OUTPUT INSERTED.id " + rawQuery[idx:]
		}
		var id int64
		if err := q.QueryRowContext(ctx, s.dialect.Rebind(withOutput), args...).Scan(&id); err != nil {
			return 0, err
		}
		return id, nil
	default:
		res, err := q.ExecContext(ctx, s.dialect.Rebind(rawQuery), args...)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
}

func (s *SQLStore) syncPixelsTx(ctx context.Context, tx *sql.Tx, pageID int64, pixelIDs []int64) error {
	if len(pixelIDs) == 0 {
		return nil
	}
	now := sqlBindTime(s.dialect, time.Now().UTC())
	stmt := s.dialect.Rebind(fmt.Sprintf(
		`INSERT INTO %s (bio_page_id, link_pixel_id, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		s.dialect.Quote(s.tables.BioPagePixel),
	))
	for _, pid := range pixelIDs {
		if _, err := tx.ExecContext(ctx, stmt, pageID, pid, now, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) replacePixelsTx(ctx context.Context, tx *sql.Tx, pageID int64, pixelIDs []int64) error {
	del := s.dialect.Rebind(fmt.Sprintf(`DELETE FROM %s WHERE bio_page_id = ?`, s.dialect.Quote(s.tables.BioPagePixel)))
	if _, err := tx.ExecContext(ctx, del, pageID); err != nil {
		return err
	}
	return s.syncPixelsTx(ctx, tx, pageID, pixelIDs)
}

func (s *SQLStore) hydratePageRelations(ctx context.Context, p *BioPage) error {
	blocks, err := s.loadBlocks(ctx, s.db, p.ID)
	if err != nil {
		return err
	}
	p.Blocks = blocks
	pixels, err := s.loadActivePixels(ctx, p.ID)
	if err != nil {
		return err
	}
	p.Pixels = pixels
	return nil
}

func (s *SQLStore) loadBlocks(ctx context.Context, q sqlQuerier, pageID int64) ([]BioBlock, error) {
	blocksTbl := s.dialect.Quote(s.tables.BioBlocks)
	linksTbl := s.dialect.Quote(s.linksTables.Links)
	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT b.id, b.uuid, b.bio_page_id, b.link_id, l.slug, b.type, b.label, b.url, b.payload, b.sort_order, b.is_active, b.starts_at, b.ends_at, b.created_at, b.updated_at
		 FROM %s b
		 LEFT JOIN %s l ON l.id = b.link_id AND l.deleted_at IS NULL
		 WHERE b.bio_page_id = ?
		 ORDER BY b.sort_order ASC, b.id ASC`,
		blocksTbl, linksTbl,
	))
	rows, err := q.QueryContext(ctx, query, pageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []BioBlock
	for rows.Next() {
		b, err := scanBioBlockRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

func (s *SQLStore) loadActivePixels(ctx context.Context, pageID int64) ([]links.LinkPixel, error) {
	pixelsTbl := s.dialect.Quote(s.linksTables.LinkPixels)
	pivotTbl := s.dialect.Quote(s.tables.BioPagePixel)
	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT p.id, p.uuid, p.%s, p.owner_type, p.owner_id, p.name, p.provider, p.pixel_id, p.custom_script, p.is_active, p.created_at, p.updated_at
		 FROM %s p
		 INNER JOIN %s bp ON bp.link_pixel_id = p.id
		 WHERE bp.bio_page_id = ? AND p.is_active = %s AND p.deleted_at IS NULL
		 ORDER BY p.id ASC`,
		s.dialect.Quote(s.tenancyColumn), pixelsTbl, pivotTbl, sqlTrueLiteral(s.dialect),
	))
	rows, err := s.db.QueryContext(ctx, query, pageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []links.LinkPixel
	for rows.Next() {
		p, err := scanPixelRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func marshalNullableJSON(v any) (*string, error) {
	if v == nil {
		return nil, nil
	}
	switch m := v.(type) {
	case *ThemeConfig:
		if m == nil {
			return nil, nil
		}
	case map[string]any:
		if m == nil {
			return nil, nil
		}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	str := string(b)
	return &str, nil
}
