package biopage

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	links "github.com/Linkxtr/laravel-links-go"
)

func TestManagerLifecycleAndShortLinkSync(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store := NewMemoryStore()
	linkCache := links.NewMemoryLinkCache()
	engine := NewEngine(store, WithLinkCache(linkCache))
	defer engine.Close()

	mgr := engine.Manager()
	ls := store.LinkStore()

	t1 := "t1"
	t2 := "t2"
	c1 := &links.LinkCampaign{Name: "C1", Slug: "c1", TenantID: &t1, IsActive: true}
	c2 := &links.LinkCampaign{Name: "C2", Slug: "c2", TenantID: &t2, IsActive: true}
	if err := ls.CreateCampaign(ctx, c1); err != nil {
		t.Fatal(err)
	}
	if err := ls.CreateCampaign(ctx, c2); err != nil {
		t.Fatal(err)
	}

	px1 := &links.LinkPixel{Name: "Meta", Provider: links.PixelProviderMeta, PixelID: "111", IsActive: true}
	px2 := &links.LinkPixel{Name: "GA4", Provider: links.PixelProviderGA4, PixelID: "G-222", IsActive: true}
	if err := ls.CreatePixel(ctx, px1); err != nil {
		t.Fatal(err)
	}
	if err := ls.CreatePixel(ctx, px2); err != nil {
		t.Fatal(err)
	}

	page := &BioPage{
		Handle:      "Khaled",
		DisplayName: "Khaled Sadek",
		TenantID:    &t1,
		CampaignID:  &c1.ID,
		Theme:       &ThemeConfig{PrimaryColor: "#FF5600", Mode: ThemeModeDark},
		QROptions:   map[string]any{"size": 220},
	}
	if err := mgr.CreatePage(ctx, page, []int64{px1.ID}); err != nil {
		t.Fatalf("CreatePage failed: %v", err)
	}

	lbl := "Website"
	u := "https://example.com/site"
	blk := &BioBlock{Type: BlockTypeLink, Label: &lbl, URL: &u, IsActive: true}
	if err := mgr.AddBlock(ctx, page.ID, blk); err != nil {
		t.Fatalf("AddBlock failed: %v", err)
	}
	if blk.LinkID == nil || blk.LinkSlug == nil || !strings.HasPrefix(*blk.LinkSlug, "bp-") {
		t.Fatalf("expected auto-created bp- short link, got LinkID=%v LinkSlug=%v", blk.LinkID, blk.LinkSlug)
	}

	linked, err := ls.FindLinkByID(ctx, *blk.LinkID, &t1)
	if err != nil {
		t.Fatalf("FindLinkByID failed: %v", err)
	}
	if linked.CampaignID == nil || *linked.CampaignID != c1.ID || len(linked.Pixels) != 1 || linked.Pixels[0].ID != px1.ID {
		t.Fatalf("expected inherited campaign and pixel on auto link: %+v", linked)
	}

	// Prime caches, then rename handle + change campaign + sync pixels
	if _, err := engine.ResolvePublishedByHandle(ctx, "khaled", &t1); err != nil {
		t.Fatal(err)
	}
	_ = linkCache.Put(ctx, links.BuildCacheKey("laravel-links:slug:", linked.Slug, &t1), linked.ToCachedLink(), engine.Config().CacheTTL)

	page.Handle = "khaled.v2"
	page.CampaignID = &c2.ID
	page.TenantID = &t2
	newPixels := []int64{px2.ID}
	if err := mgr.UpdatePage(ctx, page, &newPixels); err != nil {
		t.Fatalf("UpdatePage failed: %v", err)
	}

	if _, ok, _ := engine.Cache().Get(ctx, BuildCacheKey(engine.Config().CachePrefix, "khaled", &t1)); ok {
		t.Fatal("expected old handle cache to be invalidated")
	}
	if _, ok, _ := linkCache.Get(ctx, links.BuildCacheKey("laravel-links:slug:", linked.Slug, &t1)); ok {
		t.Fatal("expected linked short-link cache to be invalidated")
	}

	reloadedLink, err := ls.FindLinkByID(ctx, *blk.LinkID, &t2)
	if err != nil || reloadedLink.CampaignID == nil || *reloadedLink.CampaignID != c2.ID || len(reloadedLink.Pixels) != 1 || reloadedLink.Pixels[0].ID != px2.ID {
		t.Fatalf("expected propagated campaign/tenant/pixel on link: %+v err=%v", reloadedLink, err)
	}

	qrSvg, err := mgr.QRCodeSVG(page, "http://localhost")
	if err != nil || !strings.Contains(qrSvg, "<svg") || !strings.Contains(qrSvg, `width="220"`) {
		t.Fatalf("unexpected QRCodeSVG: err=%v", err)
	}
}

func TestHTTPHandlersAndFunnelIntegration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store := NewMemoryStore()
	cfg := DefaultConfig()
	cfg.AllowCustomScripts = false
	cfg.IPHashSalt = "test-salt"

	engine := NewEngine(store, WithConfig(cfg))
	defer engine.Close()
	linkEngine := links.NewRedirectionEngine(store.LinkStore(), links.WithConfig(links.DefaultConfig()))
	defer linkEngine.Close()

	mgr := engine.Manager()
	ls := store.LinkStore()

	metaPx := &links.LinkPixel{Name: "Meta", Provider: links.PixelProviderMeta, PixelID: "555666", IsActive: true}
	customScript := "<script>window.__blockedCustom=1;</script>"
	customPx := &links.LinkPixel{Name: "Custom", Provider: links.PixelProviderCustom, PixelID: "custom", CustomScript: &customScript, IsActive: true}
	_ = ls.CreatePixel(ctx, metaPx)
	_ = ls.CreatePixel(ctx, customPx)

	// Draft and archived pages
	_ = mgr.CreatePage(ctx, &BioPage{Handle: "draft-user", DisplayName: "Draft", Status: BioPageStatusDraft}, nil)
	_ = mgr.CreatePage(ctx, &BioPage{Handle: "archived-user", DisplayName: "Archived", Status: BioPageStatusArchived}, nil)

	bioText := "Building Linkxtr."
	avatar := "https://cdn.example.com/khaled.jpg"
	page := &BioPage{
		Handle:      "khaled",
		DisplayName: "Khaled Sadek",
		Bio:         &bioText,
		AvatarURL:   &avatar,
		Theme:       &ThemeConfig{PrimaryColor: "#10b981", Mode: ThemeModeDark},
		Status:      BioPageStatusPublished,
	}
	if err := mgr.CreatePage(ctx, page, []int64{metaPx.ID, customPx.ID}); err != nil {
		t.Fatal(err)
	}
	strPtr := func(s string) *string { return &s }
	linkBlk := &BioBlock{Type: BlockTypeLink, Label: strPtr("Launch Offer"), URL: strPtr("https://example.com/offer"), Payload: map[string]any{"subtitle": "Limited drop"}, IsActive: true}
	if err := mgr.AddBlock(ctx, page.ID, linkBlk); err != nil {
		t.Fatal(err)
	}
	_ = mgr.AddBlock(ctx, page.ID, &BioBlock{Type: BlockTypeSocial, URL: strPtr("https://github.com/khaled-sadek"), Payload: map[string]any{"platform": "github"}, IsActive: true})
	_ = mgr.AddBlock(ctx, page.ID, &BioBlock{Type: BlockTypeDivider, IsActive: true})
	_ = mgr.AddBlock(ctx, page.ID, &BioBlock{Type: BlockTypeQRCard, Label: strPtr("Share"), Payload: map[string]any{"caption": "Scan QR", "size": 180}, IsActive: true})

	bioMux := NewServeMux(engine)
	linksMux := links.NewServeMux(linkEngine)

	// Missing, draft -> 404; archived -> 410
	for _, tc := range []struct {
		path string
		code int
	}{
		{"/@missing-user", http.StatusNotFound},
		{"/@draft-user", http.StatusNotFound},
		{"/@archived-user", http.StatusGone},
		{"/khaled", http.StatusNotFound}, // missing @ prefix
	} {
		rec := httptest.NewRecorder()
		bioMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.code {
			t.Fatalf("GET %s: expected %d, got %d", tc.path, tc.code, rec.Code)
		}
	}

	// Published bio page with QR query + Geo/UA/Referer headers
	req := httptest.NewRequest(http.MethodGet, "https://bio.example.com/@Khaled?src=qr", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/120.0.0.0")
	req.Header.Set("Referer", "https://x.com/khaled")
	req.Header.Set("CF-IPCountry", "EG")
	req.Header.Set("CF-IPCity", "Cairo")
	rec := httptest.NewRecorder()
	bioMux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`data-theme="dark"`, `--bp-primary: #10b981;`, `Khaled Sadek`, `/l/` + *linkBlk.LinkSlug, `fbq('init', "555666")`} {
		if !strings.Contains(body, want) {
			t.Fatalf("HTTP response missing %q", want)
		}
	}
	if strings.Contains(body, "window.__blockedCustom") {
		t.Fatal("blocked custom script leaked into HTML response")
	}

	// Click through tracked short link
	clickReq := httptest.NewRequest(http.MethodGet, "https://bio.example.com/l/"+*linkBlk.LinkSlug, nil)
	clickReq.Header.Set("CF-IPCountry", "EG")
	clickRec := httptest.NewRecorder()
	linksMux.ServeHTTP(clickRec, clickReq)
	if clickRec.Code != http.StatusOK && clickRec.Code != http.StatusFound {
		t.Fatalf("expected 200 or 302 from short link, got %d", clickRec.Code)
	}

	if err := engine.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if err := linkEngine.Flush(ctx); err != nil {
		t.Fatal(err)
	}

	summary, err := engine.Analytics().Summary(ctx, page, AnalyticsFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalViews != 1 || summary.QRScans != 1 || summary.TotalBlockClicks != 1 || summary.ClickThroughRate != 100.0 {
		t.Fatalf("unexpected funnel summary: %+v", summary)
	}
}

func TestHTTPPrefixModes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	for _, tc := range []struct {
		prefix string
		path   string
	}{
		{"@", "/@alex"},
		{"", "/alex"},
		{"bio", "/bio/alex"},
	} {
		store := NewMemoryStore()
		cfg := DefaultConfig()
		cfg.Prefix = tc.prefix
		engine := NewEngine(store, WithConfig(cfg))
		if err := engine.Manager().CreatePage(ctx, &BioPage{Handle: "alex", DisplayName: "Alex"}, nil); err != nil {
			t.Fatal(err)
		}
		mux := NewServeMux(engine)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		engine.Close()
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Alex") {
			t.Fatalf("prefix %q path %q failed: code=%d", tc.prefix, tc.path, rec.Code)
		}
	}

	// Verify ErrBioPageArchived
	if errors.Is(ErrBioPageArchived, ErrBioPageNotFound) {
		t.Fatal("archived and not-found sentinel errors must be distinct")
	}
}
