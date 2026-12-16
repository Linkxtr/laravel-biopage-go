package biopage

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

func TestMemoryStoreCRUDAndBlocks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := NewMemoryStore()

	px := &links.LinkPixel{Name: "Meta", Provider: links.PixelProviderMeta, PixelID: "111", IsActive: true}
	if err := store.LinkStore().CreatePixel(ctx, px); err != nil {
		t.Fatal(err)
	}

	t1 := "t1"
	page := &BioPage{
		Handle:      "Khaled",
		DisplayName: "Khaled Sadek",
		TenantID:    &t1,
		Status:      BioPageStatusPublished,
	}
	if err := store.CreateBioPage(ctx, page, []int64{px.ID}); err != nil {
		t.Fatalf("CreateBioPage failed: %v", err)
	}
	if page.Handle != "khaled" || page.ID == 0 || page.UUID == "" {
		t.Fatalf("unexpected created page: %+v", page)
	}

	dup := &BioPage{Handle: "KHALED", DisplayName: "Dup", Status: BioPageStatusPublished}
	if err := store.CreateBioPage(ctx, dup, nil); !errors.Is(err, ErrDuplicateHandle) {
		t.Fatalf("expected ErrDuplicateHandle, got %v", err)
	}

	lbl1 := "First"
	lbl2 := "Second"
	url1 := "https://example.com/1"
	url2 := "https://example.com/2"
	b1 := &BioBlock{BioPageID: page.ID, Type: BlockTypeLink, Label: &lbl1, URL: &url1, SortOrder: 0, IsActive: true}
	b2 := &BioBlock{BioPageID: page.ID, Type: BlockTypeLink, Label: &lbl2, URL: &url2, SortOrder: 1, IsActive: true}
	if err := store.CreateBioBlock(ctx, b1); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateBioBlock(ctx, b2); err != nil {
		t.Fatal(err)
	}

	if err := store.ReorderBioBlocks(ctx, page.ID, []int64{b2.ID, b1.ID}); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.FindBioPageByHandle(ctx, "KHALED", &t1)
	if err != nil {
		t.Fatalf("FindBioPageByHandle failed: %v", err)
	}
	if len(loaded.Blocks) != 2 || loaded.Blocks[0].ID != b2.ID || loaded.Blocks[1].ID != b1.ID {
		t.Fatalf("unexpected block order: %+v", loaded.Blocks)
	}
	if len(loaded.Pixels) != 1 || loaded.Pixels[0].ID != px.ID {
		t.Fatalf("expected 1 attached pixel, got %+v", loaded.Pixels)
	}

	t2 := "t2"
	if _, err := store.FindBioPageByHandle(ctx, "khaled", &t2); !errors.Is(err, ErrBioPageNotFound) {
		t.Fatalf("expected ErrBioPageNotFound for wrong tenant, got %v", err)
	}

	if err := store.DeleteBioPage(ctx, page.ID, &t1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.FindBioPageByID(ctx, page.ID, &t1); !errors.Is(err, ErrBioPageNotFound) {
		t.Fatalf("expected ErrBioPageNotFound after soft delete, got %v", err)
	}
}

func TestMemoryStoreAnalytics(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := NewMemoryStore()
	ls := store.LinkStore()

	t1 := "t1"
	t2 := "t2"
	page := &BioPage{Handle: "creator", DisplayName: "Creator", TenantID: &t1, Status: BioPageStatusPublished}
	if err := store.CreateBioPage(ctx, page, nil); err != nil {
		t.Fatal(err)
	}

	l1 := &links.Link{Slug: "bp-1", DestinationURL: "https://shop.example.com", TenantID: &t1}
	l2 := &links.Link{Slug: "bp-2", DestinationURL: "https://docs.example.com", TenantID: &t1}
	if err := ls.CreateLink(ctx, l1, nil); err != nil {
		t.Fatal(err)
	}
	if err := ls.CreateLink(ctx, l2, nil); err != nil {
		t.Fatal(err)
	}

	lblShop := "Shop"
	lblDocs := "Docs"
	lblDirect := "Direct"
	uShop := "https://shop.example.com"
	uDocs := "https://docs.example.com"
	uDirect := "https://direct.example.com"
	b1 := &BioBlock{BioPageID: page.ID, LinkID: &l1.ID, Type: BlockTypeLink, Label: &lblShop, URL: &uShop, SortOrder: 0, IsActive: true}
	b2 := &BioBlock{BioPageID: page.ID, LinkID: &l2.ID, Type: BlockTypeLink, Label: &lblDocs, URL: &uDocs, SortOrder: 1, IsActive: true}
	b3 := &BioBlock{BioPageID: page.ID, Type: BlockTypeLink, Label: &lblDirect, URL: &uDirect, SortOrder: 2, IsActive: true}
	for _, b := range []*BioBlock{b1, b2, b3} {
		if err := store.CreateBioBlock(ctx, b); err != nil {
			t.Fatal(err)
		}
	}

	day0 := time.Date(2026, 12, 14, 23, 0, 0, 0, time.UTC)
	day1 := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 16, 14, 0, 0, 0, time.UTC)
	strPtr := func(s string) *string { return &s }

	views := []*BioPageView{
		{BioPageID: page.ID, TenantID: &t1, IPHash: strings.Repeat("1", 64), CountryCode: strPtr("US"), DeviceType: links.DeviceMobile, ReferrerDomain: strPtr("instagram.com"), CreatedAt: day0},
		{BioPageID: page.ID, TenantID: &t1, IPHash: strings.Repeat("1", 64), CountryCode: strPtr("US"), DeviceType: links.DeviceMobile, ReferrerDomain: strPtr("instagram.com"), IsQRScan: true, CreatedAt: day1},
		{BioPageID: page.ID, TenantID: &t1, IPHash: strings.Repeat("2", 64), CountryCode: strPtr("EG"), DeviceType: links.DeviceDesktop, IsQRScan: true, CreatedAt: day1.Add(time.Hour)},
		{BioPageID: page.ID, TenantID: &t1, IPHash: strings.Repeat("3", 64), DeviceType: links.DeviceBot, ReferrerDomain: strPtr(""), IsRobot: true, IsQRScan: true, CreatedAt: day2},
		{BioPageID: page.ID, TenantID: &t2, IPHash: strings.Repeat("9", 64), CountryCode: strPtr("DE"), DeviceType: links.DeviceTablet, CreatedAt: day1},
	}
	for _, v := range views {
		if err := store.RecordView(ctx, v); err != nil {
			t.Fatal(err)
		}
	}

	clicks := []*links.LinkClick{
		{LinkID: l1.ID, TenantID: &t1, IPHash: strings.Repeat("1", 64), CountryCode: strPtr("US"), IsQRScan: true, CreatedAt: day1},
		{LinkID: l1.ID, TenantID: &t1, IPHash: strings.Repeat("2", 64), CountryCode: strPtr("US"), CreatedAt: day1},
		{LinkID: l2.ID, TenantID: &t1, IPHash: strings.Repeat("3", 64), CreatedAt: day2},
		{LinkID: l2.ID, TenantID: &t2, IPHash: strings.Repeat("9", 64), CountryCode: strPtr("DE"), CreatedAt: day1},
	}
	for _, c := range clicks {
		if err := ls.RecordClick(ctx, c); err != nil {
			t.Fatal(err)
		}
	}

	tv, uv, qr, bots, tc, err := store.SummaryMetrics(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || tv != 4 || uv != 3 || qr != 3 || bots != 1 || tc != 3 {
		t.Fatalf("unexpected SummaryMetrics: tv=%d uv=%d qr=%d bots=%d tc=%d err=%v", tv, uv, qr, bots, tc, err)
	}

	countries, err := store.ViewsByCountry(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || len(countries) != 3 || countries[0].CountryCode != "US" || countries[0].TotalViews != 2 || countries[1].CountryCode != "EG" || countries[2].CountryCode != "UNKNOWN" {
		t.Fatalf("unexpected ViewsByCountry: %+v err=%v", countries, err)
	}

	refs, err := store.TopReferrers(ctx, page.ID, AnalyticsFilter{TenantID: &t1}, 2)
	if err != nil || len(refs) != 2 || refs[0].ReferrerDomain != "DIRECT" || refs[0].TotalViews != 2 || refs[1].ReferrerDomain != "instagram.com" {
		t.Fatalf("unexpected TopReferrers: %+v err=%v", refs, err)
	}

	day1Start := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	day1End := time.Date(2026, 12, 15, 23, 59, 59, 0, time.UTC)
	day0Start := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	day2End := time.Date(2026, 12, 16, 23, 59, 59, 0, time.UTC)

	daily, err := store.ViewsPerDay(ctx, page.ID, AnalyticsFilter{From: &day1Start, To: &day2End, TenantID: &t1})
	if err != nil || len(daily) != 2 || daily[0].Date != "2026-12-15" || daily[0].TotalViews != 2 || daily[1].Date != "2026-12-16" {
		t.Fatalf("unexpected ViewsPerDay: %+v err=%v", daily, err)
	}

	breakdown, err := store.BlockClickBreakdown(ctx, page.ID, 3, AnalyticsFilter{From: &day0Start, To: &day1End, TenantID: &t1})
	if err != nil || len(breakdown) != 3 || breakdown[0].TotalClicks != 2 || breakdown[0].CTRPercentage != 66.67 {
		t.Fatalf("unexpected BlockClickBreakdown: %+v err=%v", breakdown, err)
	}

	matrix, err := store.CountryByBlockMatrix(ctx, page.ID, AnalyticsFilter{TenantID: &t1})
	if err != nil || len(matrix) != 2 || matrix[0].CountryCode != "US" || matrix[0].TotalClicks != 2 || matrix[1].CountryCode != "UNKNOWN" {
		t.Fatalf("unexpected CountryByBlockMatrix: %+v err=%v", matrix, err)
	}
}
