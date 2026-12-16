package biopage

import (
	"testing"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

func TestEnumsAndParsing(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"published", " PUBLISHED ", "draft", "archived"} {
		st, err := ParseBioPageStatus(raw)
		if err != nil || !st.IsValid() || st.String() == "" {
			t.Fatalf("ParseBioPageStatus(%q) unexpected err=%v st=%q", raw, err, st)
		}
	}
	if _, err := ParseBioPageStatus("unknown"); err == nil {
		t.Fatal("expected error for invalid BioPageStatus")
	}

	blockTypes := []string{"link", "SOCIAL", "contact", "heading", "text", "divider", "qr_card"}
	for _, raw := range blockTypes {
		bt, err := ParseBlockType(raw)
		if err != nil || !bt.IsValid() || bt.String() == "" {
			t.Fatalf("ParseBlockType(%q) unexpected err=%v bt=%q", raw, err, bt)
		}
	}
	if _, err := ParseBlockType("video"); err == nil {
		t.Fatal("expected error for invalid BlockType")
	}

	for _, raw := range []string{"light", "DARK", " system "} {
		tm, err := ParseThemeMode(raw)
		if err != nil || !tm.IsValid() {
			t.Fatalf("ParseThemeMode(%q) failed: %v", raw, err)
		}
	}
	if _, err := ParseThemeMode("neon"); err == nil {
		t.Fatal("expected error for invalid ThemeMode")
	}

	platforms := AllSocialPlatforms()
	if len(platforms) != 13 {
		t.Fatalf("expected 13 social platforms, got %d", len(platforms))
	}
	for _, p := range platforms {
		parsed, err := ParseSocialPlatform("  " + p.String() + " ")
		if err != nil || parsed != p || !parsed.IsValid() || parsed.Label() == "" {
			t.Fatalf("platform %q check failed: parsed=%q err=%v label=%q", p, parsed, err, parsed.Label())
		}
	}
	if _, err := ParseSocialPlatform("myspace"); err == nil {
		t.Fatal("expected error for unsupported SocialPlatform")
	}
}

func TestConfigAndCachedDTO(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	if cfg.Prefix != "@" || cfg.Theme.PrimaryColor != "#ff5600" || cfg.Theme.Mode != ThemeModeSystem || len(cfg.ReservedHandles) != 16 {
		t.Fatalf("unexpected DefaultConfig: %+v", cfg)
	}

	rootCfg := DefaultConfig()
	rootCfg.Prefix = ""
	rootCfg.ReservedHandles = []string{}
	normalized := rootCfg.WithDefaults()
	if normalized.Prefix != "" {
		t.Fatalf("expected root prefix \"\" to be preserved, got %q", normalized.Prefix)
	}
	if len(normalized.ReservedHandles) != 0 {
		t.Fatalf("expected explicit empty ReservedHandles to be preserved, got %v", normalized.ReservedHandles)
	}

	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	lblActive := "Active"
	lblInactive := "Inactive"
	lblFuture := "Future"
	lblExpired := "Expired"
	customScript := "<script>x</script>"

	page := BioPage{
		ID:          1,
		UUID:        "u1",
		Handle:      "khaled",
		DisplayName: "Khaled",
		Status:      BioPageStatusPublished,
		Theme:       &ThemeConfig{PrimaryColor: "#10B981", Mode: ThemeModeDark},
		Blocks: []BioBlock{
			{ID: 1, UUID: "b1", Type: BlockTypeLink, Label: &lblActive, IsActive: true, StartsAt: &past, EndsAt: &future},
			{ID: 2, UUID: "b2", Type: BlockTypeLink, Label: &lblInactive, IsActive: false},
			{ID: 3, UUID: "b3", Type: BlockTypeLink, Label: &lblFuture, IsActive: true, StartsAt: &future},
			{ID: 4, UUID: "b4", Type: BlockTypeLink, Label: &lblExpired, IsActive: true, EndsAt: &past},
			{ID: 5, UUID: "b5", Type: BlockTypeDivider, IsActive: true, StartsAt: &now, EndsAt: &now},
		},
		Pixels: []links.LinkPixel{
			{ID: 1, Provider: links.PixelProviderMeta, PixelID: "123", IsActive: true},
			{ID: 2, Provider: links.PixelProviderCustom, PixelID: "c", CustomScript: &customScript, IsActive: false},
		},
	}

	cached := page.ToCachedBioPage()
	if !cached.IsPublished() || cached.IsArchived() || !cached.HasPixels() || len(cached.Pixels) != 1 {
		t.Fatalf("unexpected cached DTO state: %+v", cached)
	}
	if cached.Theme.PrimaryColor != "#10b981" || cached.Theme.Mode != ThemeModeDark {
		t.Fatalf("expected normalized theme, got %+v", cached.Theme)
	}
	active := cached.ActiveBlocks(now)
	if len(active) != 2 || active[0].ID != 1 || active[1].ID != 5 {
		t.Fatalf("expected inclusive active window blocks 1 and 5, got %+v", active)
	}
	cloned := cached.Clone()
	cloned.Blocks[0].Payload = map[string]any{"x": 1}
	if cached.Blocks[0].Payload != nil {
		t.Fatal("expected deep clone without aliasing")
	}
}
