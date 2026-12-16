package biopage

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"strings"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// ContactItem represents a single rendered entry inside a contact block.
type ContactItem struct {
	Kind     string
	Label    string
	Display  string
	Href     string
	HrefAttr template.HTMLAttr
	HasHref  bool
	IconSVG  template.HTML
}

// RenderedBlock holds the sanitized view data for a single active bio block.
type RenderedBlock struct {
	Type     string
	Label    string
	HasLabel bool
	Href     string
	HrefAttr template.HTMLAttr
	Subtitle string
	IconSVG  template.HTML
	Items    []ContactItem
	BodyHTML template.HTML
	QRSVG    template.HTML
	Caption  string
}

// ViewModel holds the complete sanitized data passed to the HTML bio page template.
type ViewModel struct {
	Handle         string
	DisplayName    string
	Bio            string
	AvatarURL      string
	AvatarAttr     template.HTMLAttr
	HasAvatar      bool
	Initials       string
	PrimaryColor   template.CSS
	ThemeMode      string
	SEOTitle       string
	SEODescription string
	CanonicalURL   string
	PixelsHTML     template.HTML
	Blocks         []RenderedBlock
}

// BuildViewModel prepares sanitized, theme-resolved template data for page at optional now.
func BuildViewModel(page CachedBioPage, cfg Config, appRootURL string, now ...time.Time) (ViewModel, error) {
	norm := cfg.WithDefaults()
	theme := ResolveDefaultTheme(page.Theme)

	pixelRenderer := links.PixelScriptRenderer{AllowCustomScripts: norm.AllowCustomScripts}
	pixelsRaw, err := pixelRenderer.RenderAll(page.Pixels)
	if err != nil {
		return ViewModel{}, err
	}

	active := page.ActiveBlocks(now...)
	blocks := make([]RenderedBlock, 0, len(active))
	for _, b := range active {
		rb, err := presentBlock(page, b, norm, appRootURL)
		if err != nil {
			return ViewModel{}, err
		}
		blocks = append(blocks, rb)
	}

	seoTitle := fmt.Sprintf("%s (@%s)", page.DisplayName, page.Handle)
	if page.SEOTitle != nil && *page.SEOTitle != "" {
		seoTitle = *page.SEOTitle
	}
	seoDesc := derefString(page.Bio)
	if page.SEODescription != nil {
		seoDesc = *page.SEODescription
	}

	avatarURL := derefString(page.AvatarURL)

	return ViewModel{
		Handle:         page.Handle,
		DisplayName:    page.DisplayName,
		Bio:            derefString(page.Bio),
		AvatarURL:      avatarURL,
		AvatarAttr:     safeAttr("src", avatarURL),
		HasAvatar:      avatarURL != "",
		Initials:       buildInitials(page.DisplayName, page.Handle),
		PrimaryColor:   template.CSS(theme.PrimaryColor),
		ThemeMode:      theme.Mode.String(),
		SEOTitle:       seoTitle,
		SEODescription: seoDesc,
		CanonicalURL:   PublicURL(norm, page.Handle, false, appRootURL),
		PixelsHTML:     template.HTML(pixelsRaw),
		Blocks:         blocks,
	}, nil
}

// RenderBioPageHTML renders vm into the clean, responsive HTML bio page document.
func RenderBioPageHTML(vm ViewModel) (string, error) {
	var buf bytes.Buffer
	if err := bioPageHTMLTemplate.Execute(&buf, vm); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func presentBlock(page CachedBioPage, block CachedBioBlock, cfg Config, appRootURL string) (RenderedBlock, error) {
	switch block.Type {
	case BlockTypeLink:
		href := "#"
		if block.LinkSlug != nil && *block.LinkSlug != "" {
			href = ShortLinkURL(cfg, *block.LinkSlug)
		} else if block.URL != nil && *block.URL != "" {
			href = *block.URL
		}
		return RenderedBlock{
			Type:     block.Type.String(),
			Label:    derefString(block.Label),
			Href:     href,
			HrefAttr: safeAttr("href", href),
			Subtitle: payloadString(block.Payload, "subtitle"),
		}, nil

	case BlockTypeSocial:
		platform, err := ParseSocialPlatform(payloadString(block.Payload, "platform"))
		if err != nil {
			platform = SocialWebsite
		}
		label := platform.Label()
		if block.Label != nil && *block.Label != "" {
			label = *block.Label
		}
		href := "#"
		if block.URL != nil && *block.URL != "" {
			href = *block.URL
		}
		return RenderedBlock{
			Type:     block.Type.String(),
			Label:    label,
			Href:     href,
			HrefAttr: safeAttr("href", href),
			IconSVG:  template.HTML(RenderSocialIcon(platform)),
		}, nil

	case BlockTypeContact:
		label, hasLabel := optionalLabel(block.Label)
		return RenderedBlock{
			Type:     block.Type.String(),
			Label:    label,
			HasLabel: hasLabel,
			Items:    buildContactItems(block.Payload),
		}, nil

	case BlockTypeHeading:
		return RenderedBlock{
			Type:     block.Type.String(),
			Label:    derefString(block.Label),
			Subtitle: payloadString(block.Payload, "subtitle"),
		}, nil

	case BlockTypeText:
		label, hasLabel := optionalLabel(block.Label)
		body := payloadString(block.Payload, "body")
		return RenderedBlock{
			Type:     block.Type.String(),
			Label:    label,
			HasLabel: hasLabel,
			BodyHTML: template.HTML(nl2brEscaped(body)),
		}, nil

	case BlockTypeDivider:
		return RenderedBlock{Type: block.Type.String()}, nil

	case BlockTypeQRCard:
		return presentQRCardBlock(page, block, cfg, appRootURL)

	default:
		return RenderedBlock{}, fmt.Errorf("%w: unsupported block type %q", ErrInvalidBlock, block.Type)
	}
}

func presentQRCardBlock(page CachedBioPage, block CachedBioBlock, cfg Config, appRootURL string) (RenderedBlock, error) {
	var overrideSize *int
	if rawSize, ok := block.Payload["size"]; ok {
		if parsed, okInt := parseStrictInt(rawSize); okInt {
			overrideSize = &parsed
		}
	}
	qrURL := PublicURL(cfg, page.Handle, true, appRootURL)
	qrSvg, err := GenerateQRSvg(qrURL, cfg.QR, page.QROptions, overrideSize)
	if err != nil {
		return RenderedBlock{}, err
	}
	label := "Scan QR Code"
	if block.Label != nil && *block.Label != "" {
		label = *block.Label
	}
	return RenderedBlock{
		Type:     block.Type.String(),
		Label:    label,
		HasLabel: true,
		QRSVG:    template.HTML(qrSvg),
		Caption:  payloadString(block.Payload, "caption"),
	}, nil
}

func buildContactItems(payload map[string]any) []ContactItem {
	var items []ContactItem
	if email := payloadString(payload, "email"); email != "" {
		href := "mailto:" + email
		items = append(items, ContactItem{
			Kind: "email", Label: "Email", Display: email,
			Href: href, HrefAttr: safeAttr("href", href), HasHref: true,
			IconSVG: template.HTML(RenderSocialIcon(SocialEmail)),
		})
	}
	if phone := payloadString(payload, "phone"); phone != "" {
		clean := strings.ReplaceAll(strings.ReplaceAll(phone, " ", ""), "\t", "")
		href := "tel:" + clean
		items = append(items, ContactItem{
			Kind: "phone", Label: "Phone", Display: phone,
			Href: href, HrefAttr: safeAttr("href", href), HasHref: true,
			IconSVG: template.HTML(RenderSocialIcon(SocialPhone)),
		})
	}
	if wa := payloadString(payload, "whatsapp"); wa != "" {
		href := wa
		if !strings.HasPrefix(wa, "https://") {
			href = "https://wa.me/" + stripNonDigits(wa)
		}
		items = append(items, ContactItem{
			Kind: "whatsapp", Label: "WhatsApp", Display: wa,
			Href: href, HrefAttr: safeAttr("href", href), HasHref: true,
			IconSVG: template.HTML(RenderSocialIcon(SocialWhatsApp)),
		})
	}
	if site := payloadString(payload, "website"); site != "" {
		items = append(items, ContactItem{
			Kind: "website", Label: "Website", Display: site,
			Href: site, HrefAttr: safeAttr("href", site), HasHref: true,
			IconSVG: template.HTML(RenderSocialIcon(SocialWebsite)),
		})
	}
	if loc := payloadString(payload, "location"); loc != "" {
		items = append(items, ContactItem{
			Kind: "location", Label: "Location", Display: loc,
			HasHref: false,
			IconSVG: template.HTML(RenderLocationPinIcon()),
		})
	}
	return items
}

func buildInitials(displayName, handle string) string {
	source := strings.TrimSpace(displayName)
	if source == "" {
		source = handle
	}
	runes := []rune(source)
	if len(runes) > 2 {
		runes = runes[:2]
	}
	return strings.ToUpper(string(runes))
}

func nl2brEscaped(raw string) string {
	escaped := html.EscapeString(raw)
	escaped = strings.ReplaceAll(escaped, "\r\n", "<br>")
	return strings.ReplaceAll(escaped, "\n", "<br>")
}

func payloadString(payload map[string]any, key string) string {
	if payload == nil {
		return ""
	}
	if s, ok := payload[key].(string); ok {
		return s
	}
	return ""
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func optionalLabel(p *string) (string, bool) {
	if p == nil || *p == "" {
		return "", false
	}
	return *p, true
}

func safeAttr(name, val string) template.HTMLAttr {
	return template.HTMLAttr(fmt.Sprintf(`%s="%s"`, name, html.EscapeString(val)))
}
