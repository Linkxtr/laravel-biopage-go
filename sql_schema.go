package biopage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	links "github.com/Linkxtr/laravel-links-go"
)

// SQLSchemaOption customizes SQLSchema table names.
type SQLSchemaOption func(*SQLSchema)

// WithSchemaTableNames sets custom BioPage table names on SQLSchema.
func WithSchemaTableNames(tables TableNames) SQLSchemaOption {
	return func(s *SQLSchema) { s.tables = tables.WithDefaults() }
}

// WithSchemaLinksTableNames sets custom laravel-links table names referenced by foreign keys.
func WithSchemaLinksTableNames(tables links.TableNames) SQLSchemaOption {
	return func(s *SQLSchema) { s.linksTables = tables.WithDefaults() }
}

// SQLSchema builds and runs SPEC.md section 1 DDL migrations across all 5 SQL dialects.
type SQLSchema struct {
	dialect     SQLDialect
	tables      TableNames
	linksTables links.TableNames
}

// NewSQLSchema creates a SQLSchema for dialect.
func NewSQLSchema(dialect SQLDialect, opts ...SQLSchemaOption) (*SQLSchema, error) {
	if !dialect.IsValid() {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedDialect, dialect)
	}
	s := &SQLSchema{
		dialect:     dialect,
		tables:      DefaultTableNames(),
		linksTables: links.DefaultTableNames(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

// UpStatements returns ordered DDL statements creating the 4 BioPage tables and indexes.
func (s *SQLSchema) UpStatements() []string {
	var stmts []string
	stmts = append(stmts, s.bioPagesDDL()...)
	stmts = append(stmts, s.bioBlocksDDL()...)
	stmts = append(stmts, s.bioPagePixelDDL()...)
	stmts = append(stmts, s.bioPageViewsDDL()...)
	return stmts
}

// DownStatements returns ordered DROP TABLE statements in reverse dependency order.
func (s *SQLSchema) DownStatements() []string {
	order := []string{
		s.tables.BioPageViews,
		s.tables.BioPagePixel,
		s.tables.BioBlocks,
		s.tables.BioPages,
	}
	stmts := make([]string, 0, len(order))
	for _, tbl := range order {
		stmts = append(stmts, "DROP TABLE IF EXISTS "+s.dialect.Quote(tbl))
	}
	return stmts
}

// Migrate executes all UpStatements inside db.
func (s *SQLSchema) Migrate(ctx context.Context, db *sql.DB) error {
	for _, stmt := range s.UpStatements() {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("biopage migrate (%s): %w\nSQL: %s", s.dialect, err, stmt)
		}
	}
	return nil
}

// Rollback executes all DownStatements inside db.
func (s *SQLSchema) Rollback(ctx context.Context, db *sql.DB) error {
	for _, stmt := range s.DownStatements() {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("biopage rollback (%s): %w\nSQL: %s", s.dialect, err, stmt)
		}
	}
	return nil
}

func (s *SQLSchema) bioPagesDDL() []string {
	d := s.dialect
	tbl := d.Quote(s.tables.BioPages)
	campTbl := d.Quote(s.linksTables.LinkCampaigns)
	create := fmt.Sprintf(`CREATE TABLE %s (
	id %s,
	uuid %s NOT NULL UNIQUE,
	tenant_id %s NULL,
	owner_type %s NULL,
	owner_id %s NULL,
	campaign_id %s NULL,
	handle %s NOT NULL UNIQUE,
	display_name %s NOT NULL,
	bio %s NULL,
	avatar_url %s NULL,
	seo_title %s NULL,
	seo_description %s NULL,
	theme %s NULL,
	qr_options %s NULL,
	status %s NOT NULL DEFAULT 'published',
	views_count %s NOT NULL DEFAULT 0,
	created_by %s NULL,
	created_at %s NULL,
	updated_at %s NULL,
	deleted_at %s NULL,
	CONSTRAINT fk_bio_pages_campaign FOREIGN KEY (campaign_id) REFERENCES %s (id) ON DELETE SET NULL
)`,
		tbl, s.pkCol(), s.charCol(36), s.varcharCol(64), s.varcharCol(255), s.varcharCol(64),
		s.bigIntCol(), s.handleCol(), s.varcharCol(150), s.textCol(), s.textCol(),
		s.varcharCol(160), s.varcharCol(320), s.jsonCol(), s.jsonCol(),
		s.varcharCol(20), s.bigIntCol(), s.bigIntCol(),
		s.timestampCol(), s.timestampCol(), s.timestampCol(), campTbl,
	)

	return []string{
		create,
		s.indexStmt(s.tables.BioPages, "idx_bio_pages_tenant", "tenant_id"),
		s.indexStmt(s.tables.BioPages, "idx_bio_pages_status", "status"),
		s.indexStmt(s.tables.BioPages, "idx_bio_pages_created_by", "created_by"),
		s.indexStmt(s.tables.BioPages, "idx_bio_pages_owner", "owner_type", "owner_id"),
	}
}

func (s *SQLSchema) bioBlocksDDL() []string {
	d := s.dialect
	tbl := d.Quote(s.tables.BioBlocks)
	pagesTbl := d.Quote(s.tables.BioPages)
	linksTbl := d.Quote(s.linksTables.Links)
	create := fmt.Sprintf(`CREATE TABLE %s (
	id %s,
	uuid %s NOT NULL UNIQUE,
	bio_page_id %s NOT NULL,
	link_id %s NULL,
	type %s NOT NULL,
	label %s NULL,
	url %s NULL,
	payload %s NULL,
	sort_order %s NOT NULL DEFAULT 0,
	is_active %s NOT NULL DEFAULT %s,
	starts_at %s NULL,
	ends_at %s NULL,
	created_at %s NULL,
	updated_at %s NULL,
	CONSTRAINT fk_bio_blocks_page FOREIGN KEY (bio_page_id) REFERENCES %s (id) ON DELETE CASCADE,
	CONSTRAINT fk_bio_blocks_link FOREIGN KEY (link_id) REFERENCES %s (id) ON DELETE SET NULL
)`,
		tbl, s.pkCol(), s.charCol(36), s.bigIntCol(), s.bigIntCol(),
		s.varcharCol(32), s.varcharCol(255), s.textCol(), s.jsonCol(),
		s.intCol(), s.boolCol(), s.boolDefault(true),
		s.timestampCol(), s.timestampCol(), s.timestampCol(), s.timestampCol(),
		pagesTbl, linksTbl,
	)

	return []string{
		create,
		s.indexStmt(s.tables.BioBlocks, "idx_bio_blocks_type", "type"),
		s.indexStmt(s.tables.BioBlocks, "idx_bio_blocks_page_sort", "bio_page_id", "sort_order"),
	}
}

func (s *SQLSchema) bioPagePixelDDL() []string {
	d := s.dialect
	tbl := d.Quote(s.tables.BioPagePixel)
	pagesTbl := d.Quote(s.tables.BioPages)
	pixelsTbl := d.Quote(s.linksTables.LinkPixels)
	create := fmt.Sprintf(`CREATE TABLE %s (
	id %s,
	bio_page_id %s NOT NULL,
	link_pixel_id %s NOT NULL,
	created_at %s NULL,
	updated_at %s NULL,
	CONSTRAINT uq_bio_page_pixel UNIQUE (bio_page_id, link_pixel_id),
	CONSTRAINT fk_bp_pixel_page FOREIGN KEY (bio_page_id) REFERENCES %s (id) ON DELETE CASCADE,
	CONSTRAINT fk_bp_pixel_pixel FOREIGN KEY (link_pixel_id) REFERENCES %s (id) ON DELETE CASCADE
)`,
		tbl, s.pkCol(), s.bigIntCol(), s.bigIntCol(), s.timestampCol(), s.timestampCol(), pagesTbl, pixelsTbl,
	)
	return []string{create}
}

func (s *SQLSchema) bioPageViewsDDL() []string {
	d := s.dialect
	tbl := d.Quote(s.tables.BioPageViews)
	pagesTbl := d.Quote(s.tables.BioPages)
	campTbl := d.Quote(s.linksTables.LinkCampaigns)

	campaignOnDelete := "ON DELETE SET NULL"
	if d == DialectSQLServer {
		campaignOnDelete = "ON DELETE NO ACTION"
	}

	create := fmt.Sprintf(`CREATE TABLE %s (
	id %s,
	bio_page_id %s NOT NULL,
	campaign_id %s NULL,
	tenant_id %s NULL,
	ip_hash %s NOT NULL,
	country_code %s NULL,
	city %s NULL,
	device_type %s NOT NULL DEFAULT 'other',
	os %s NULL,
	browser %s NULL,
	referrer_domain %s NULL,
	referrer_url %s NULL,
	is_robot %s NOT NULL DEFAULT %s,
	is_qr_scan %s NOT NULL DEFAULT %s,
	created_at %s NOT NULL,
	CONSTRAINT fk_bp_views_page FOREIGN KEY (bio_page_id) REFERENCES %s (id) ON DELETE CASCADE,
	CONSTRAINT fk_bp_views_campaign FOREIGN KEY (campaign_id) REFERENCES %s (id) %s
)`,
		tbl, s.pkCol(), s.bigIntCol(), s.bigIntCol(), s.varcharCol(64),
		s.charCol(64), s.charCol(2), s.varcharCol(100), s.varcharCol(20),
		s.varcharCol(50), s.varcharCol(50), s.varcharCol(255), s.textCol(),
		s.boolCol(), s.boolDefault(false), s.boolCol(), s.boolDefault(false),
		s.timestampCol(), pagesTbl, campTbl, campaignOnDelete,
	)

	return []string{
		create,
		s.indexStmt(s.tables.BioPageViews, "idx_bp_views_tenant", "tenant_id"),
		s.indexStmt(s.tables.BioPageViews, "idx_bp_views_created_at", "created_at"),
		s.indexStmt(s.tables.BioPageViews, "idx_bp_views_page_time", "bio_page_id", "created_at"),
		s.indexStmt(s.tables.BioPageViews, "idx_bp_views_page_country", "bio_page_id", "country_code"),
		s.indexStmt(s.tables.BioPageViews, "idx_bp_views_page_device", "bio_page_id", "device_type"),
	}
}

func (s *SQLSchema) indexStmt(table, indexName string, cols ...string) string {
	d := s.dialect
	quotedCols := make([]string, len(cols))
	for i, c := range cols {
		quotedCols[i] = d.Quote(c)
	}
	return fmt.Sprintf("CREATE INDEX %s ON %s (%s)", d.Quote(indexName), d.Quote(table), strings.Join(quotedCols, ", "))
}
