package biopage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

var safeIdentPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// SQLStoreOption customizes SQLStore configuration.
type SQLStoreOption func(*SQLStore)

// WithSQLConfig sets validation defaults and table names from cfg.
func WithSQLConfig(cfg Config) SQLStoreOption {
	return func(s *SQLStore) {
		norm := cfg.WithDefaults()
		s.cfg = norm
		s.tables = norm.TableNames
		s.linksTables = norm.LinksTableNames
		if safeIdentPattern.MatchString(norm.TenancyColumn) {
			s.tenancyColumn = norm.TenancyColumn
		}
	}
}

// WithTableNames configures custom BioPage SQL table names on SQLStore.
func WithTableNames(tables TableNames) SQLStoreOption {
	return func(s *SQLStore) { s.tables = tables.WithDefaults() }
}

// WithLinksTableNames configures custom laravel-links table names referenced by SQLStore.
func WithLinksTableNames(tables links.TableNames) SQLStoreOption {
	return func(s *SQLStore) { s.linksTables = tables.WithDefaults() }
}

// WithTenancyColumn configures the tenant identifier column name (default "tenant_id").
func WithTenancyColumn(column string) SQLStoreOption {
	return func(s *SQLStore) {
		if safeIdentPattern.MatchString(column) {
			s.tenancyColumn = column
		}
	}
}

// WithSQLLinkStore overrides the composed links.LinkStore on SQLStore.
func WithSQLLinkStore(ls links.LinkStore) SQLStoreOption {
	return func(s *SQLStore) {
		if ls != nil {
			s.linkStore = ls
		}
	}
}

// SQLStore implements BioPageStore on database/sql across all 5 Laravel SQL dialects.
type SQLStore struct {
	db            *sql.DB
	dialect       SQLDialect
	cfg           Config
	tables        TableNames
	linksTables   links.TableNames
	tenancyColumn string
	linksSQL      *links.SQLStore
	linkStore     links.LinkStore
}

// NewSQLStore constructs a SQLStore for db and dialect.
func NewSQLStore(db *sql.DB, dialect SQLDialect, opts ...SQLStoreOption) (*SQLStore, error) {
	if !dialect.IsValid() {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedDialect, dialect)
	}
	s := &SQLStore{
		db:            db,
		dialect:       dialect,
		cfg:           DefaultConfig(),
		tables:        DefaultTableNames(),
		linksTables:   links.DefaultTableNames(),
		tenancyColumn: "tenant_id",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	ls, err := links.NewSQLStore(
		db,
		dialect,
		links.WithTableNames(s.linksTables),
		links.WithTenancyColumn(s.tenancyColumn),
	)
	if err != nil {
		return nil, err
	}
	s.linksSQL = ls
	if s.linkStore == nil {
		s.linkStore = ls
	}
	return s, nil
}

// Dialect returns the configured SQLDialect.
func (s *SQLStore) Dialect() SQLDialect { return s.dialect }

// LinkStore returns the composed links.LinkStore.
func (s *SQLStore) LinkStore() links.LinkStore { return s.linkStore }

// Migrate runs the 4-table BioPage DDL migration for the configured dialect.
func (s *SQLStore) Migrate(ctx context.Context) error {
	schema, err := NewSQLSchema(s.dialect, WithSchemaTableNames(s.tables), WithSchemaLinksTableNames(s.linksTables))
	if err != nil {
		return err
	}
	return schema.Migrate(ctx, s.db)
}

// MigrateAll runs laravel-links migrations followed by laravel-biopage migrations.
func (s *SQLStore) MigrateAll(ctx context.Context) error {
	if s.linksSQL != nil {
		if err := s.linksSQL.Migrate(ctx); err != nil {
			return err
		}
	}
	return s.Migrate(ctx)
}

// Rollback drops the 4 BioPage tables in reverse dependency order.
func (s *SQLStore) Rollback(ctx context.Context) error {
	schema, err := NewSQLSchema(s.dialect, WithSchemaTableNames(s.tables), WithSchemaLinksTableNames(s.linksTables))
	if err != nil {
		return err
	}
	return schema.Rollback(ctx, s.db)
}

// RollbackAll drops BioPage tables followed by laravel-links tables.
func (s *SQLStore) RollbackAll(ctx context.Context) error {
	if err := s.Rollback(ctx); err != nil {
		return err
	}
	if s.linksSQL != nil {
		return s.linksSQL.Rollback(ctx)
	}
	return nil
}

// CreateBioPage inserts a BioPage and optional pixel pivot links in a transaction.
func (s *SQLStore) CreateBioPage(ctx context.Context, p *BioPage, pixelIDs []int64) error {
	if err := prepareNewBioPage(p, s.cfg); err != nil {
		return err
	}
	themeJSON, err := marshalNullableJSON(p.Theme)
	if err != nil {
		return err
	}
	qrJSON, err := marshalNullableJSON(p.QROptions)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	query := fmt.Sprintf(
		`INSERT INTO %s (uuid, %s, owner_type, owner_id, campaign_id, handle, display_name, bio, avatar_url, seo_title, seo_description, theme, qr_options, status, views_count, created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.dialect.Quote(s.tables.BioPages), s.dialect.Quote(s.tenancyColumn),
	)
	id, err := s.insertReturningID(ctx, tx, query,
		p.UUID, p.TenantID, p.OwnerType, p.OwnerID, p.CampaignID,
		p.Handle, p.DisplayName, p.Bio, p.AvatarURL, p.SEOTitle, p.SEODescription,
		themeJSON, qrJSON, p.Status.String(), p.ViewsCount, p.CreatedBy,
		sqlBindTime(s.dialect, p.CreatedAt), sqlBindTime(s.dialect, p.UpdatedAt),
	)
	if err != nil {
		return mapSQLUniqueErr(err, ErrDuplicateHandle)
	}
	p.ID = id
	if err := s.syncPixelsTx(ctx, tx, p.ID, pixelIDs); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateBioPage updates a BioPage and optionally replaces its attached pixels.
func (s *SQLStore) UpdateBioPage(ctx context.Context, p *BioPage, pixelIDs *[]int64) error {
	if err := ValidateBioPage(p, s.cfg, true); err != nil {
		return err
	}
	themeJSON, err := marshalNullableJSON(p.Theme)
	if err != nil {
		return err
	}
	qrJSON, err := marshalNullableJSON(p.QROptions)
	if err != nil {
		return err
	}
	p.UpdatedAt = time.Now().UTC()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	query := s.dialect.Rebind(fmt.Sprintf(
		`UPDATE %s SET %s = ?, owner_type = ?, owner_id = ?, campaign_id = ?, handle = ?, display_name = ?, bio = ?, avatar_url = ?, seo_title = ?, seo_description = ?, theme = ?, qr_options = ?, status = ?, updated_at = ?
		 WHERE id = ? AND deleted_at IS NULL`,
		s.dialect.Quote(s.tables.BioPages), s.dialect.Quote(s.tenancyColumn),
	))
	res, err := tx.ExecContext(ctx, query,
		p.TenantID, p.OwnerType, p.OwnerID, p.CampaignID, p.Handle, p.DisplayName,
		p.Bio, p.AvatarURL, p.SEOTitle, p.SEODescription, themeJSON, qrJSON,
		p.Status.String(), sqlBindTime(s.dialect, p.UpdatedAt), p.ID,
	)
	if err != nil {
		return mapSQLUniqueErr(err, ErrDuplicateHandle)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBioPageNotFound
	}
	if pixelIDs != nil {
		if err := s.replacePixelsTx(ctx, tx, p.ID, *pixelIDs); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteBioPage soft-deletes a BioPage by ID and optional tenant scope.
func (s *SQLStore) DeleteBioPage(ctx context.Context, id int64, tenantID *string) error {
	args := []any{sqlBindTime(s.dialect, time.Now().UTC()), id}
	tenantClause := ""
	if tenantID != nil && *tenantID != "" {
		tenantClause = fmt.Sprintf(" AND %s = ?", s.dialect.Quote(s.tenancyColumn))
		args = append(args, *tenantID)
	}
	query := s.dialect.Rebind(fmt.Sprintf(
		`UPDATE %s SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL%s`,
		s.dialect.Quote(s.tables.BioPages), tenantClause,
	))
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBioPageNotFound
	}
	return nil
}

// FindBioPageByID retrieves a non-deleted BioPage with blocks and active pixels.
func (s *SQLStore) FindBioPageByID(ctx context.Context, id int64, tenantID *string) (*BioPage, error) {
	return s.findBioPage(ctx, "id = ?", id, tenantID)
}

// FindBioPageByHandle retrieves a non-deleted BioPage by normalized handle and optional tenant scope.
func (s *SQLStore) FindBioPageByHandle(ctx context.Context, handle string, tenantID *string) (*BioPage, error) {
	return s.findBioPage(ctx, "handle = ?", NormalizeHandle(handle), tenantID)
}

func (s *SQLStore) findBioPage(ctx context.Context, cond string, val any, tenantID *string) (*BioPage, error) {
	args := []any{val}
	tenantClause := ""
	if tenantID != nil && *tenantID != "" {
		tenantClause = fmt.Sprintf(" AND %s = ?", s.dialect.Quote(s.tenancyColumn))
		args = append(args, *tenantID)
	}
	query := s.dialect.Rebind(fmt.Sprintf(
		`SELECT id, uuid, %s, owner_type, owner_id, campaign_id, handle, display_name, bio, avatar_url, seo_title, seo_description, theme, qr_options, status, views_count, created_by, created_at, updated_at
		 FROM %s WHERE %s AND deleted_at IS NULL%s`,
		s.dialect.Quote(s.tenancyColumn), s.dialect.Quote(s.tables.BioPages), cond, tenantClause,
	))
	p, err := scanBioPageRow(s.db.QueryRowContext(ctx, query, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBioPageNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := s.hydratePageRelations(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}
