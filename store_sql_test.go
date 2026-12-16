package biopage

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
	_ "modernc.org/sqlite"
)

func TestSQLSchemaAllFiveDialects(t *testing.T) {
	t.Parallel()

	dialects := []SQLDialect{
		DialectSQLite,
		DialectMySQL,
		DialectMariaDB,
		DialectPostgres,
		DialectSQLServer,
	}

	for _, d := range dialects {
		schema, err := NewSQLSchema(d)
		if err != nil {
			t.Fatalf("NewSQLSchema(%s) failed: %v", d, err)
		}
		up := strings.Join(schema.UpStatements(), "\n")
		down := strings.Join(schema.DownStatements(), "\n")

		for _, tbl := range []string{"bio_pages", "bio_blocks", "bio_page_pixel", "bio_page_views"} {
			if !strings.Contains(up, tbl) || !strings.Contains(down, tbl) {
				t.Fatalf("dialect %s missing table %s", d, tbl)
			}
		}

		switch d {
		case DialectSQLite:
			if !strings.Contains(up, "AUTOINCREMENT") {
				t.Fatalf("sqlite DDL missing AUTOINCREMENT")
			}
		case DialectMySQL, DialectMariaDB:
			if !strings.Contains(up, "AUTO_INCREMENT") || !strings.Contains(up, "`bio_pages`") {
				t.Fatalf("%s DDL missing AUTO_INCREMENT or backtick quoting", d)
			}
		case DialectPostgres:
			if !strings.Contains(up, "BIGSERIAL PRIMARY KEY") {
				t.Fatalf("postgres DDL missing BIGSERIAL")
			}
		case DialectSQLServer:
			if !strings.Contains(up, "IDENTITY(1,1)") || !strings.Contains(up, "ON DELETE NO ACTION") || !strings.Contains(up, "NVARCHAR(") {
				t.Fatalf("sqlsrv DDL missing IDENTITY/NO ACTION/NVARCHAR")
			}
		}
	}

	if _, err := NewSQLSchema(SQLDialect("oracle")); !errors.Is(err, ErrUnsupportedDialect) {
		t.Fatalf("expected ErrUnsupportedDialect, got %v", err)
	}
}

func TestSQLAnalyticsQueryDialects(t *testing.T) {
	t.Parallel()

	pgStore, err := NewSQLStore(nil, DialectPostgres)
	if err != nil {
		t.Fatal(err)
	}
	qPG, _ := pgStore.BuildTopReferrersQuery(1, AnalyticsFilter{}, 10)
	if !strings.Contains(qPG, "$1") || !strings.Contains(qPG, "LIMIT $2") {
		t.Fatalf("unexpected Postgres query: %s", qPG)
	}

	msStore, err := NewSQLStore(nil, DialectSQLServer)
	if err != nil {
		t.Fatal(err)
	}
	qMS, _ := msStore.BuildTopReferrersQuery(1, AnalyticsFilter{}, 10)
	if !strings.Contains(qMS, "@p1") || !strings.Contains(qMS, "FETCH NEXT @p2 ROWS ONLY") {
		t.Fatalf("unexpected SQL Server query: %s", qMS)
	}

	qDayMS, _ := msStore.BuildViewsPerDayQuery(1, AnalyticsFilter{})
	if !strings.Contains(qDayMS, "CONVERT(varchar(10)") {
		t.Fatalf("unexpected SQL Server date trunc query: %s", qDayMS)
	}
}

func TestSQLStoreSQLiteEndToEnd(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file::memory:?cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()

	store, err := NewSQLStore(db, DialectSQLite)
	if err != nil {
		t.Fatalf("NewSQLStore failed: %v", err)
	}
	if err := store.MigrateAll(ctx); err != nil {
		t.Fatalf("MigrateAll failed: %v", err)
	}

	ls := store.LinkStore()
	t1 := "t1"
	px := &links.LinkPixel{Name: "GA4", Provider: links.PixelProviderGA4, PixelID: "G-123", TenantID: &t1, IsActive: true}
	if err := ls.CreatePixel(ctx, px); err != nil {
		t.Fatal(err)
	}

	page := &BioPage{
		Handle:      "Khaled",
		DisplayName: "Khaled Sadek",
		TenantID:    &t1,
		Theme:       &ThemeConfig{PrimaryColor: "#10b981", Mode: ThemeModeDark},
		QROptions:   map[string]any{"size": 220},
		Status:      BioPageStatusPublished,
	}
	if err := store.CreateBioPage(ctx, page, []int64{px.ID}); err != nil {
		t.Fatalf("CreateBioPage failed: %v", err)
	}

	l1 := &links.Link{Slug: "bp-shop", DestinationURL: "https://shop.example.com", TenantID: &t1}
	l2 := &links.Link{Slug: "bp-docs", DestinationURL: "https://docs.example.com", TenantID: &t1}
	if err := ls.CreateLink(ctx, l1, nil); err != nil {
		t.Fatal(err)
	}
	if err := ls.CreateLink(ctx, l2, nil); err != nil {
		t.Fatal(err)
	}

	lbl1 := "Shop"
	lbl2 := "Docs"
	u1 := "https://shop.example.com"
	u2 := "https://docs.example.com"
	b1 := &BioBlock{BioPageID: page.ID, LinkID: &l1.ID, Type: BlockTypeLink, Label: &lbl1, URL: &u1, SortOrder: 0, IsActive: true}
	b2 := &BioBlock{BioPageID: page.ID, LinkID: &l2.ID, Type: BlockTypeLink, Label: &lbl2, URL: &u2, SortOrder: 1, IsActive: true}
	if err := store.CreateBioBlock(ctx, b1); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateBioBlock(ctx, b2); err != nil {
		t.Fatal(err)
	}
	if err := store.ReorderBioBlocks(ctx, page.ID, []int64{b2.ID, b1.ID}); err != nil {
		t.Fatal(err)
	}

	loaded, err := store.FindBioPageByHandle(ctx, "khaled", &t1)
	if err != nil {
		t.Fatalf("FindBioPageByHandle failed: %v", err)
	}
	if len(loaded.Blocks) != 2 || loaded.Blocks[0].ID != b2.ID || *loaded.Blocks[0].LinkSlug != "bp-docs" {
		t.Fatalf("unexpected blocks after reorder: %+v", loaded.Blocks)
	}
	if len(loaded.Pixels) != 1 || loaded.Pixels[0].PixelID != "G-123" {
		t.Fatalf("unexpected pixels: %+v", loaded.Pixels)
	}

	day1 := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 16, 14, 0, 0, 0, time.UTC)
	strPtr := func(s string) *string { return &s }

	if err := store.RecordView(ctx, &BioPageView{BioPageID: page.ID, TenantID: &t1, IPHash: strings.Repeat("1", 64), CountryCode: strPtr("EG"), DeviceType: links.DeviceMobile, ReferrerDomain: strPtr("x.com"), IsQRScan: true, CreatedAt: day1}); err != nil {
		t.Fatal(err)
	}
	if err := store.RecordView(ctx, &BioPageView{BioPageID: page.ID, TenantID: &t1, IPHash: strings.Repeat("2", 64), DeviceType: links.DeviceBot, IsRobot: true, CreatedAt: day2}); err != nil {
		t.Fatal(err)
	}

	if err := ls.RecordClick(ctx, &links.LinkClick{LinkID: l1.ID, TenantID: &t1, IPHash: strings.Repeat("1", 64), CountryCode: strPtr("EG"), IsQRScan: true, CreatedAt: day1}); err != nil {
		t.Fatal(err)
	}
	if err := ls.RecordClick(ctx, &links.LinkClick{LinkID: l2.ID, TenantID: &t1, IPHash: strings.Repeat("2", 64), CreatedAt: day2}); err != nil {
		t.Fatal(err)
	}

	tv, uv, qr, bots, tc, err := store.SummaryMetrics(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || tv != 2 || uv != 2 || qr != 1 || bots != 1 || tc != 2 {
		t.Fatalf("unexpected SQL SummaryMetrics: tv=%d uv=%d qr=%d bots=%d tc=%d err=%v", tv, uv, qr, bots, tc, err)
	}

	daily, err := store.ViewsPerDay(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || len(daily) != 2 || daily[0].Date != "2026-12-15" || daily[1].Date != "2026-12-16" {
		t.Fatalf("unexpected SQL ViewsPerDay: %+v err=%v", daily, err)
	}

	countries, err := store.ViewsByCountry(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || len(countries) != 2 || countries[0].CountryCode != "EG" || countries[1].CountryCode != "UNKNOWN" {
		t.Fatalf("unexpected SQL ViewsByCountry: %+v err=%v", countries, err)
	}

	devices, err := store.ViewsByDevice(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || len(devices) != 2 {
		t.Fatalf("unexpected SQL ViewsByDevice: %+v err=%v", devices, err)
	}

	refs, err := store.TopReferrers(ctx, page.ID, AnalyticsFilter{TenantID: &t1}, 10)
	if err != nil || len(refs) != 2 {
		t.Fatalf("unexpected SQL TopReferrers: %+v err=%v", refs, err)
	}

	breakdown, err := store.BlockClickBreakdown(ctx, page.ID, tv, AnalyticsFilter{TenantID: &t1})
	if err != nil || len(breakdown) != 2 || breakdown[0].TotalClicks != 1 || breakdown[0].CTRPercentage != 50.0 {
		t.Fatalf("unexpected SQL BlockClickBreakdown: %+v err=%v", breakdown, err)
	}

	matrix, err := store.CountryByBlockMatrix(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || len(matrix) != 2 {
		t.Fatalf("unexpected SQL CountryByBlockMatrix: %+v err=%v", matrix, err)
	}

	if err := store.RollbackAll(ctx); err != nil {
		t.Fatalf("RollbackAll failed: %v", err)
	}
}
