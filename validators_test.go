package biopage

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestHandleValidator(t *testing.T) {
	t.Parallel()

	reserved := DefaultReservedHandles()

	got, err := ValidateHandle("  Khaled_Sadek-1.0  ", reserved)
	if err != nil || got != "khaled_sadek-1.0" {
		t.Fatalf("ValidateHandle failed: got=%q err=%v", got, err)
	}
	if got, err := ValidateHandle("x", reserved); err != nil || got != "x" {
		t.Fatalf("single char handle failed: got=%q err=%v", got, err)
	}
	if got, err := ValidateHandle(strings.Repeat("a", 64), reserved); err != nil || len(got) != 64 {
		t.Fatalf("64-char handle failed: len=%d err=%v", len(got), err)
	}

	invalid := []string{
		"",
		"   ",
		"bad..dots",
		".leadingdot",
		"trailingdot.",
		"has space",
		strings.Repeat("a", 65),
		"AdMiN",
		"Favicon.ICO",
	}
	for _, h := range invalid {
		if _, err := ValidateHandle(h, reserved); !errors.Is(err, ErrInvalidHandle) {
			t.Fatalf("expected ErrInvalidHandle for %q, got %v", h, err)
		}
	}

	if got, err := ValidateHandle("admin", nil); err != nil || got != "admin" {
		t.Fatalf("expected admin allowed when reserved is nil, got %q err=%v", got, err)
	}
}

func TestSafeURLValidator(t *testing.T) {
	t.Parallel()

	valid := []struct {
		url     string
		schemes []string
	}{
		{"  https://example.com/path?a=1  ", nil},
		{"http://example.com", nil},
		{"mailto:hi@example.com?subject=Hey", []string{"mailto"}},
		{"tel:+1 (555) 123-4567", []string{"tel"}},
		{"sms:+15551234567?body=hi", []string{"sms"}},
	}
	for _, tc := range valid {
		if !IsSafeURL(tc.url, tc.schemes...) {
			t.Fatalf("expected IsSafeURL(%q, %v) to be true", tc.url, tc.schemes)
		}
	}

	invalid := []struct {
		url     string
		schemes []string
	}{
		{"", nil},
		{"   ", nil},
		{"https://example.com\n", nil},
		{"//evil.example.com", nil},
		{"/relative/path", nil},
		{"javascript:alert(1)", nil},
		{"data:text/html,<script>alert(1)</script>", nil},
		{"vbscript:msgbox(1)", nil},
		{"file:///etc/passwd", nil},
		{"ftp://example.com/file", []string{"ftp"}},
		{"https://bad host.com", nil},
		{"http:///no-host", nil},
		{"mailto:not-an-email", []string{"mailto"}},
		{"tel:1234", []string{"tel"}},
		{"tel:abcde", []string{"tel"}},
		{"tel:" + strings.Repeat("1", 21), []string{"tel"}},
	}
	for _, tc := range invalid {
		if IsSafeURL(tc.url, tc.schemes...) {
			t.Fatalf("expected IsSafeURL(%q, %v) to be false", tc.url, tc.schemes)
		}
	}
}

func TestThemeValidator(t *testing.T) {
	t.Parallel()

	defaults := ThemeConfig{PrimaryColor: "#ff5600", Mode: ThemeModeSystem}
	got, err := ValidateTheme(map[string]any{"primary_color": " #10B981 ", "mode": "  DARK  "}, defaults)
	if err != nil {
		t.Fatalf("ValidateTheme failed: %v", err)
	}
	if got.PrimaryColor != "#10b981" || got.Mode != ThemeModeDark {
		t.Fatalf("unexpected theme: %+v", got)
	}

	emptyGot, err := ValidateTheme(map[string]any{}, defaults)
	if err != nil || emptyGot != defaults {
		t.Fatalf("expected defaults on empty map, got %+v err=%v", emptyGot, err)
	}

	invalidInputs := []map[string]any{
		{"extra": "bad"},
		{"primary_color": "#fff"},
		{"primary_color": 123},
		{"mode": "neon"},
		{"mode": 123},
	}
	for _, in := range invalidInputs {
		if _, err := ValidateTheme(in, defaults); !errors.Is(err, ErrInvalidTheme) {
			t.Fatalf("expected ErrInvalidTheme for %v, got %v", in, err)
		}
	}
}

func TestBlockValidatorAllSevenTypes(t *testing.T) {
	t.Parallel()

	strPtr := func(s string) *string { return &s }

	// 1. Link
	linkBlock := &BioBlock{
		Type:    "  LINK ",
		Label:   strPtr("  My Store  "),
		URL:     strPtr("  https://shop.example.com  "),
		Payload: map[string]any{"subtitle": "  New drop  "},
	}
	if err := ValidateBlock(linkBlock); err != nil {
		t.Fatalf("valid link block failed: %v", err)
	}
	if linkBlock.Type != BlockTypeLink || *linkBlock.Label != "My Store" || *linkBlock.URL != "https://shop.example.com" || linkBlock.Payload["subtitle"] != "New drop" {
		t.Fatalf("unexpected normalized link block: %+v", linkBlock)
	}

	// 2. Social (auto label fallback)
	socialBlock := &BioBlock{
		Type:    BlockTypeSocial,
		URL:     strPtr("https://github.com/khaled-sadek"),
		Payload: map[string]any{"platform": "  GITHUB  "},
	}
	if err := ValidateBlock(socialBlock); err != nil {
		t.Fatalf("valid social block failed: %v", err)
	}
	if socialBlock.Label == nil || *socialBlock.Label != "GitHub" || socialBlock.Payload["platform"] != "github" {
		t.Fatalf("unexpected normalized social block: %+v", socialBlock)
	}

	// 3. Contact
	contactBlock := &BioBlock{
		Type:  BlockTypeContact,
		Label: strPtr("Reach Out"),
		Payload: map[string]any{
			"email":    "  team@example.com  ",
			"phone":    "+1 555 234 5678",
			"whatsapp": "https://wa.me/15552345678",
			"website":  "http://example.com",
			"location": "Cairo",
		},
	}
	if err := ValidateBlock(contactBlock); err != nil {
		t.Fatalf("valid contact block failed: %v", err)
	}
	if contactBlock.Payload["email"] != "team@example.com" {
		t.Fatalf("expected trimmed email, got %+v", contactBlock.Payload)
	}

	// 4. Heading
	headingBlock := &BioBlock{
		Type:    BlockTypeHeading,
		Label:   strPtr("About"),
		URL:     strPtr(""),
		Payload: map[string]any{},
	}
	if err := ValidateBlock(headingBlock); err != nil || headingBlock.URL != nil || headingBlock.Payload != nil {
		t.Fatalf("heading block validation unexpected: block=%+v err=%v", headingBlock, err)
	}

	// 5. Text
	textBlock := &BioBlock{
		Type:    BlockTypeText,
		Payload: map[string]any{"body": "  Hello world  "},
	}
	if err := ValidateBlock(textBlock); err != nil || textBlock.Payload["body"] != "Hello world" {
		t.Fatalf("text block validation failed: block=%+v err=%v", textBlock, err)
	}

	// 6. Divider
	dividerBlock := &BioBlock{
		Type:    BlockTypeDivider,
		Label:   strPtr("ignored"),
		Payload: map[string]any{},
	}
	if err := ValidateBlock(dividerBlock); err != nil || dividerBlock.Label != nil || dividerBlock.Payload != nil {
		t.Fatalf("divider block validation failed: block=%+v err=%v", dividerBlock, err)
	}

	// 7. QR Card
	qrBlock := &BioBlock{
		Type:    BlockTypeQRCard,
		Payload: map[string]any{"caption": "  Scan me  ", "size": float64(200)},
	}
	if err := ValidateBlock(qrBlock); err != nil || qrBlock.Payload["caption"] != "Scan me" || qrBlock.Payload["size"] != 200 {
		t.Fatalf("qr_card block validation failed: block=%+v err=%v", qrBlock, err)
	}

	// Invalid cases
	now := time.Now().UTC()
	earlier := now.Add(-time.Minute)
	invalidBlocks := []*BioBlock{
		{Type: "unknown"},
		{Type: BlockTypeLink, URL: strPtr("https://example.com")},
		{Type: BlockTypeLink, Label: strPtr("   "), URL: strPtr("https://example.com")},
		{Type: BlockTypeLink, Label: strPtr("XSS"), URL: strPtr("javascript:alert(1)")},
		{Type: BlockTypeLink, Label: strPtr("BadKey"), URL: strPtr("https://example.com"), Payload: map[string]any{"bad": 1}},
		{Type: BlockTypeSocial, URL: strPtr("sms:+15551234567"), Payload: map[string]any{"platform": "x"}},
		{Type: BlockTypeContact, Payload: map[string]any{}},
		{Type: BlockTypeContact, Payload: map[string]any{"email": "bad-email"}},
		{Type: BlockTypeHeading, Label: strPtr("H"), URL: strPtr("https://not-allowed.com")},
		{Type: BlockTypeText, Payload: map[string]any{"body": "  "}},
		{Type: BlockTypeDivider, Payload: map[string]any{"x": 1}},
		{Type: BlockTypeQRCard, Payload: map[string]any{"size": 100}},
		{Type: BlockTypeQRCard, Payload: map[string]any{"size": 200.5}},
		{Type: BlockTypeDivider, StartsAt: &now, EndsAt: &earlier},
	}
	for i, b := range invalidBlocks {
		if err := ValidateBlock(b); !errors.Is(err, ErrInvalidBlock) {
			t.Fatalf("case %d: expected ErrInvalidBlock for %+v, got %v", i, b, err)
		}
	}
}
