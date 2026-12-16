package biopage

import (
	"strings"
	"testing"

	links "github.com/Linkxtr/laravel-links-go"
)

func TestURLBuilderAndPrefixModes(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	if got := RouteURI(cfg.Prefix); got != "@{handle}" {
		t.Fatalf("expected @{handle}, got %q", got)
	}
	if got := PublicPath(cfg.Prefix, "  Khaled  "); got != "@khaled" {
		t.Fatalf("expected @khaled, got %q", got)
	}
	if got := PublicURL(cfg, "Khaled", false, "http://localhost"); got != "http://localhost/@khaled" {
		t.Fatalf("unexpected public URL: %q", got)
	}
	if got := PublicURL(cfg, "Khaled", true, "http://localhost"); got != "http://localhost/@khaled?src=qr" {
		t.Fatalf("unexpected QR URL: %q", got)
	}

	rootCfg := DefaultConfig()
	rootCfg.Prefix = ""
	rootCfg.Domain = "  bio.example.com/  "
	if got := RouteURI(rootCfg.Prefix); got != "{handle}" {
		t.Fatalf("expected {handle}, got %q", got)
	}
	if got := PublicURL(rootCfg, "khaled", false); got != "https://bio.example.com/khaled" {
		t.Fatalf("unexpected domain URL: %q", got)
	}

	customCfg := DefaultConfig()
	customCfg.Prefix = "/bio/"
	customCfg.BaseURL = "  https://links.custom.io/pages/  "
	customCfg.QRQueryParam = "via"
	customCfg.QRQueryValue = "card"
	if got := RouteURI(customCfg.Prefix); got != "bio/{handle}" {
		t.Fatalf("expected bio/{handle}, got %q", got)
	}
	if got := PublicURL(customCfg, "khaled", true); got != "https://links.custom.io/pages/bio/khaled?via=card" {
		t.Fatalf("unexpected custom base URL: %q", got)
	}
}

func TestQRGeneratorAndSocialIcons(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig().QR
	qrURL := "https://bio.example.com/@khaled?src=qr"

	svg, err := GenerateQRSvg(qrURL, cfg, nil, nil)
	if err != nil {
		t.Fatalf("GenerateQRSvg failed: %v", err)
	}
	if !strings.Contains(svg, "<svg") || strings.Contains(svg, "<?xml") || !strings.Contains(svg, `width="280"`) {
		t.Fatalf("unexpected default QR svg: %s", svg[:min(len(svg), 200)])
	}

	size := 180
	styledSvg, err := GenerateQRSvg(qrURL, cfg, map[string]any{
		"style":            "dot",
		"eye_style":        "circle",
		"error_correction": "H",
		"color":            "#ff5600",
		"background_color": "#112233",
	}, &size)
	if err != nil {
		t.Fatalf("styled GenerateQRSvg failed: %v", err)
	}
	if !strings.Contains(styledSvg, `width="180"`) || !strings.Contains(styledSvg, "#ff5600") {
		t.Fatalf("expected styled QR svg with width=180 and #ff5600")
	}

	dataURI, err := GenerateQRDataURI(qrURL, cfg, nil, nil)
	if err != nil || !strings.HasPrefix(dataURI, "data:image/svg+xml;base64,") {
		t.Fatalf("unexpected QR data URI: err=%v prefix=%q", err, dataURI[:min(len(dataURI), 40)])
	}

	for _, platform := range AllSocialPlatforms() {
		icon := RenderSocialIcon(platform)
		if !strings.HasPrefix(icon, "<svg ") || !strings.HasSuffix(icon, "</svg>") {
			t.Fatalf("invalid SVG icon for %q: %q", platform, icon)
		}
	}
	if pin := RenderLocationPinIcon(); !strings.Contains(pin, "M12 21s-6-5.3") {
		t.Fatalf("unexpected location pin svg: %q", pin)
	}
}

func TestRenderBioPageHTMLAllBlocksAndXSSSafety(t *testing.T) {
	t.Parallel()

	strPtr := func(s string) *string { return &s }
	cfg := DefaultConfig()
	cfg.AllowCustomScripts = false

	page := CachedBioPage{
		ID:          1,
		UUID:        "u1",
		Handle:      "khaled",
		DisplayName: "Khaled Sadek",
		Bio:         strPtr("Building Linkxtr open source tools."),
		AvatarURL:   strPtr("https://cdn.example.com/khaled.jpg"),
		Theme:       ThemeConfig{PrimaryColor: "#10b981", Mode: ThemeModeDark},
		Blocks: []CachedBioBlock{
			{ID: 1, UUID: "b1", Type: BlockTypeLink, Label: strPtr("Launch Offer"), URL: strPtr("https://example.com/offer"), LinkSlug: strPtr("bp-abc"), Payload: map[string]any{"subtitle": "Limited drop"}, IsActive: true},
			{ID: 2, UUID: "b2", Type: BlockTypeLink, Label: strPtr("Call"), URL: strPtr("tel:+15551234567"), IsActive: true},
			{ID: 3, UUID: "b3", Type: BlockTypeLink, Label: strPtr("Text Me"), URL: strPtr("sms:+15551234567"), IsActive: true},
			{ID: 4, UUID: "b4", Type: BlockTypeSocial, Label: strPtr("GitHub"), URL: strPtr("https://github.com/khaled-sadek"), Payload: map[string]any{"platform": "github"}, IsActive: true},
			{ID: 5, UUID: "b5", Type: BlockTypeContact, Label: strPtr("Contact"), Payload: map[string]any{"email": "hi@example.com", "whatsapp": "+15551234567", "location": "Cairo"}, IsActive: true},
			{ID: 6, UUID: "b6", Type: BlockTypeHeading, Label: strPtr("About"), Payload: map[string]any{"subtitle": "More info"}, IsActive: true},
			{ID: 7, UUID: "b7", Type: BlockTypeText, Label: strPtr("Bio Note"), Payload: map[string]any{"body": "Line 1\n<script>alert(1)</script>"}, IsActive: true},
			{ID: 8, UUID: "b8", Type: BlockTypeDivider, IsActive: true},
			{ID: 9, UUID: "b9", Type: BlockTypeQRCard, Label: strPtr("Share"), Payload: map[string]any{"caption": "Scan QR", "size": 180}, IsActive: true},
		},
		Pixels: []links.PixelPayload{
			{Provider: links.PixelProviderMeta, PixelID: "555666"},
			{Provider: links.PixelProviderCustom, PixelID: "c", CustomScript: strPtr("<script>window.__blockedCustom=1;</script>")},
		},
	}

	vm, err := BuildViewModel(page, cfg, "https://bio.example.com")
	if err != nil {
		t.Fatalf("BuildViewModel failed: %v", err)
	}
	htmlOut, err := RenderBioPageHTML(vm)
	if err != nil {
		t.Fatalf("RenderBioPageHTML failed: %v", err)
	}

	requiredSnippets := []string{
		`data-theme="dark"`,
		`--bp-primary: #10b981;`,
		`Khaled Sadek`,
		`@khaled`,
		`https://cdn.example.com/khaled.jpg`,
		`/l/bp-abc`,
		`href="tel:+15551234567"`,
		`href="sms:+15551234567"`,
		`href="mailto:hi@example.com"`,
		`https://wa.me/15551234567`,
		`Cairo`,
		`Line 1<br>&lt;script&gt;alert(1)&lt;/script&gt;`,
		`<hr class="bp-divider">`,
		`Scan QR`,
		`fbq('init', "555666")`,
	}
	for _, want := range requiredSnippets {
		if !strings.Contains(htmlOut, want) {
			t.Fatalf("rendered HTML missing %q", want)
		}
	}
	if strings.Contains(htmlOut, "window.__blockedCustom") || strings.Contains(htmlOut, "ZgotmplZ") {
		t.Fatalf("rendered HTML leaked blocked custom script or ZgotmplZ")
	}
}
