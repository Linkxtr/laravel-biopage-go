# Changelog

All notable changes to `github.com/Linkxtr/laravel-biopage-go` will be documented in this file.

## v0.1.0 - 2026-12-16

### Added
- Full `SPEC.md` v1.0.0 multi-runtime behavioral parity in pure Go (`CGO_ENABLED=0`).
- Composed `github.com/Linkxtr/laravel-links-go v0.1.0` and `github.com/Linkxtr/laravel-qrcode-go v0.1.0`.
- Enums (`BioPageStatus`, `BlockType`, `ThemeMode`, `SocialPlatform` 13 platforms), DTOs (`BioPage`, `BioBlock`, `BioPageView`, `CachedBioPage`, `CachedBioBlock`, and all 7 analytics DTOs), and sentinel errors.
- Handle normalization/format/reserved-handle validation, `#RRGGBB` + Light/Dark/System theme validation, XSS-safe URL validation (`http`, `https`, `mailto`, `tel`, `sms`), and strict payload validation across all 7 block types (`link`, `social`, `contact`, `heading`, `text`, `divider`, `qr_card`).
- `MemoryStore` and `MemoryBioPageCache` thread-safe in-memory backends.
- `SQLSchema` and `SQLStore` supporting SQLite (`modernc.org/sqlite`), MySQL, MariaDB, PostgreSQL, and SQL Server with dialect-accurate 4-table DDL migrations, placeholder rebinding (`?`, `$1`, `@p1`), date truncation, composite indexes, optional `tenant_id` scoping, and polymorphic owner columns.
- `html/template` HTML renderer matching neutral Light/Dark CSS custom properties, OpenGraph metadata, inline SVG icons for all 13 social platforms + location pin, QR card SVG rendering, and XSS-safe pixel injection.
- `Engine` (cache-first handle lookup, `404`/`410` lifecycle, async view tracking with monthly rotating HMAC-SHA256 `HashIP`, GeoIP/UA/QR attribution), `Manager` (auto short-link creation & sync + cache invalidation), and `Analytics` (all 7 funnel & breakdown aggregations).
- Standard `net/http` (`ShowHandler`, `NewServeMux`) supporting `@`, root `""`, and custom prefix modes, plus `laravelbiopage.Package()` for `go.laravel.com`.
