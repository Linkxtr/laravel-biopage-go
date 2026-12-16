package biopage

import (
	"fmt"
	"strings"

	links "github.com/Linkxtr/laravel-links-go"
)

// SQLDialect identifies one of the five Laravel-supported SQL database engines.
type SQLDialect = links.SQLDialect

const (
	// DialectSQLite targets SQLite 3 (including pure-Go modernc.org/sqlite).
	DialectSQLite SQLDialect = links.DialectSQLite
	// DialectMySQL targets MySQL 8+.
	DialectMySQL SQLDialect = links.DialectMySQL
	// DialectMariaDB targets MariaDB 10.6+.
	DialectMariaDB SQLDialect = links.DialectMariaDB
	// DialectPostgres targets PostgreSQL 14+.
	DialectPostgres SQLDialect = links.DialectPostgres
	// DialectSQLServer targets Microsoft SQL Server 2019+.
	DialectSQLServer SQLDialect = links.DialectSQLServer
)

// ParseSQLDialect parses a SQL dialect or driver name case-insensitively.
var ParseSQLDialect = links.ParseSQLDialect

// BioPageStatus represents the lifecycle visibility state of a bio page.
type BioPageStatus string

const (
	// BioPageStatusPublished indicates the bio page is publicly accessible (HTTP 200).
	BioPageStatusPublished BioPageStatus = "published"
	// BioPageStatusDraft indicates the bio page is hidden from public visitors (HTTP 404).
	BioPageStatusDraft BioPageStatus = "draft"
	// BioPageStatusArchived indicates the bio page was retired (HTTP 410 Gone).
	BioPageStatusArchived BioPageStatus = "archived"
)

// ParseBioPageStatus parses a status string case-insensitively.
func ParseBioPageStatus(raw string) (BioPageStatus, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(BioPageStatusPublished):
		return BioPageStatusPublished, nil
	case string(BioPageStatusDraft):
		return BioPageStatusDraft, nil
	case string(BioPageStatusArchived):
		return BioPageStatusArchived, nil
	default:
		return "", fmt.Errorf("%w: invalid bio page status %q", ErrInvalidBioPage, raw)
	}
}

// IsValid reports whether s is a valid BioPageStatus.
func (s BioPageStatus) IsValid() bool {
	return s == BioPageStatusPublished || s == BioPageStatusDraft || s == BioPageStatusArchived
}

// String returns the canonical string value.
func (s BioPageStatus) String() string { return string(s) }

// BlockType identifies one of the seven supported bio block types.
type BlockType string

const (
	BlockTypeLink    BlockType = "link"
	BlockTypeSocial  BlockType = "social"
	BlockTypeContact BlockType = "contact"
	BlockTypeHeading BlockType = "heading"
	BlockTypeText    BlockType = "text"
	BlockTypeDivider BlockType = "divider"
	BlockTypeQRCard  BlockType = "qr_card"
)

// ParseBlockType parses a block type string case-insensitively.
func ParseBlockType(raw string) (BlockType, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(BlockTypeLink):
		return BlockTypeLink, nil
	case string(BlockTypeSocial):
		return BlockTypeSocial, nil
	case string(BlockTypeContact):
		return BlockTypeContact, nil
	case string(BlockTypeHeading):
		return BlockTypeHeading, nil
	case string(BlockTypeText):
		return BlockTypeText, nil
	case string(BlockTypeDivider):
		return BlockTypeDivider, nil
	case string(BlockTypeQRCard):
		return BlockTypeQRCard, nil
	default:
		return "", fmt.Errorf("%w: invalid block type %q", ErrInvalidBlock, raw)
	}
}

// IsValid reports whether t is a supported BlockType.
func (t BlockType) IsValid() bool {
	_, err := ParseBlockType(string(t))
	return err == nil
}

// String returns the canonical string value.
func (t BlockType) String() string { return string(t) }

// ThemeMode identifies the color scheme mode for a bio page.
type ThemeMode string

const (
	ThemeModeLight  ThemeMode = "light"
	ThemeModeDark   ThemeMode = "dark"
	ThemeModeSystem ThemeMode = "system"
)

// ParseThemeMode parses a theme mode case-insensitively.
func ParseThemeMode(raw string) (ThemeMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(ThemeModeLight):
		return ThemeModeLight, nil
	case string(ThemeModeDark):
		return ThemeModeDark, nil
	case string(ThemeModeSystem):
		return ThemeModeSystem, nil
	default:
		return "", fmt.Errorf("%w: mode must be light, dark, or system; got %q", ErrInvalidTheme, raw)
	}
}

// IsValid reports whether m is a supported ThemeMode.
func (m ThemeMode) IsValid() bool {
	return m == ThemeModeLight || m == ThemeModeDark || m == ThemeModeSystem
}

// String returns the canonical string value.
func (m ThemeMode) String() string { return string(m) }

// SocialPlatform identifies one of the 13 supported social and contact platforms.
type SocialPlatform string

const (
	SocialInstagram SocialPlatform = "instagram"
	SocialTikTok    SocialPlatform = "tiktok"
	SocialYouTube   SocialPlatform = "youtube"
	SocialX         SocialPlatform = "x"
	SocialLinkedIn  SocialPlatform = "linkedin"
	SocialGitHub    SocialPlatform = "github"
	SocialFacebook  SocialPlatform = "facebook"
	SocialSnapchat  SocialPlatform = "snapchat"
	SocialWhatsApp  SocialPlatform = "whatsapp"
	SocialTelegram  SocialPlatform = "telegram"
	SocialWebsite   SocialPlatform = "website"
	SocialEmail     SocialPlatform = "email"
	SocialPhone     SocialPlatform = "phone"
)

var socialPlatformLabels = map[SocialPlatform]string{
	SocialInstagram: "Instagram",
	SocialTikTok:    "TikTok",
	SocialYouTube:   "YouTube",
	SocialX:         "X",
	SocialLinkedIn:  "LinkedIn",
	SocialGitHub:    "GitHub",
	SocialFacebook:  "Facebook",
	SocialSnapchat:  "Snapchat",
	SocialWhatsApp:  "WhatsApp",
	SocialTelegram:  "Telegram",
	SocialWebsite:   "Website",
	SocialEmail:     "Email",
	SocialPhone:     "Phone",
}

// AllSocialPlatforms returns all 13 supported SocialPlatform values in specification order.
func AllSocialPlatforms() []SocialPlatform {
	return []SocialPlatform{
		SocialInstagram,
		SocialTikTok,
		SocialYouTube,
		SocialX,
		SocialLinkedIn,
		SocialGitHub,
		SocialFacebook,
		SocialSnapchat,
		SocialWhatsApp,
		SocialTelegram,
		SocialWebsite,
		SocialEmail,
		SocialPhone,
	}
}

// ParseSocialPlatform parses a social platform name case-insensitively.
func ParseSocialPlatform(raw string) (SocialPlatform, error) {
	p := SocialPlatform(strings.ToLower(strings.TrimSpace(raw)))
	if _, ok := socialPlatformLabels[p]; !ok {
		return "", fmt.Errorf("%w: unsupported social platform %q", ErrInvalidBlock, raw)
	}
	return p, nil
}

// IsValid reports whether p is a supported SocialPlatform.
func (p SocialPlatform) IsValid() bool {
	_, ok := socialPlatformLabels[p]
	return ok
}

// String returns the canonical string value.
func (p SocialPlatform) String() string { return string(p) }

// Label returns the human-readable display name for the platform.
func (p SocialPlatform) Label() string {
	if label, ok := socialPlatformLabels[p]; ok {
		return label
	}
	return string(p)
}
