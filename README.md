# laravel-biopage-go

[![Go Reference](https://pkg.go.dev/badge/github.com/Linkxtr/laravel-biopage-go.svg)](https://pkg.go.dev/github.com/Linkxtr/laravel-biopage-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/Linkxtr/laravel-biopage-go)](https://goreportcard.com/report/github.com/Linkxtr/laravel-biopage-go)
[![GitHub Release](https://img.shields.io/github/v/release/Linkxtr/laravel-biopage-go)](https://github.com/Linkxtr/laravel-biopage-go/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/Linkxtr/laravel-biopage-go/1.x)](go.mod)
[![License](https://img.shields.io/github/license/Linkxtr/laravel-biopage-go)](LICENSE)
[![CI](https://github.com/Linkxtr/laravel-biopage-go/actions/workflows/ci.yml/badge.svg?branch=1.x)](https://github.com/Linkxtr/laravel-biopage-go/actions/workflows/ci.yml)

A clean, modern, pure-Go branded Link-in-Bio engine with short links, scannable QR codes, retargeting pixels, and funnel analytics for **Go** and **Laravel for Go** (`go.laravel.com`), engineered with full behavioral parity to [`linkxtr/laravel-biopage`](https://github.com/Linkxtr/laravel-biopage) and [`SPEC.md`](https://github.com/Linkxtr/laravel-biopage/blob/1.x/SPEC.md).

- **100% Pure Go (`CGO_ENABLED=0`)**: Zero CGo, tested with `modernc.org/sqlite` and standard `database/sql` drivers.
- **Composed Linkxtr Stack**: Integrates [`github.com/Linkxtr/laravel-links-go`](https://github.com/Linkxtr/laravel-links-go) (`v0.1.0`) for tracked short links (`bp-*`), XSS-hardened pixels, GeoIP, UA/bot detection, and [`github.com/Linkxtr/laravel-qrcode-go`](https://github.com/Linkxtr/laravel-qrcode-go) (`v0.1.0`) for styled SVG & Data URI QR codes.
- **All 5 Laravel SQL Backends (`SQLDialect` + `SQLSchema` + `SQLStore`)**: Dialect-accurate 4-table DDL migrations (`bio_pages`, `bio_blocks`, `bio_page_pixel`, `bio_page_views`), parameter rebinding (`?`, `$1`, `@p1`), date truncation, composite indexes, optional `tenant_id` scoping, and polymorphic owner columns across **SQLite**, **MySQL**, **MariaDB**, **PostgreSQL**, and **SQL Server**.
- **Thread-Safe In-Memory Backend (`MemoryStore` + `MemoryBioPageCache`)**: Zero-dependency `sync.RWMutex` store and TTL cache for standalone apps and unit tests.
- **All 7 Block Types & Safe URL Validation**: `link`, `social` (13 inline SVG icons), `contact`, `heading`, `text`, `divider`, and `qr_card`, strict `#RRGGBB` `PrimaryColor` + `ThemeMode` (`light`, `dark`, `system`), neutral grayscale CSS custom properties, OpenGraph metadata, schedule windows (`starts_at`/`ends_at`), and XSS-safe URL/pixel rendering.
- **Configurable Prefix & Canonical URLs**: `@` (`/@{handle}`, default), `""` root (`/{handle}`), or custom prefix (`/bio/{handle}`), plus `Domain`, `BaseURL`, `ReservedHandles`, and `?src=qr` attribution.
- **Portable Funnel Analytics (`Analytics`)**: `Summary`, `ViewsPerDay`, `ViewsByCountry`, `ViewsByDevice`, `TopReferrers`, `BlockClickBreakdown`, and `CountryByBlockMatrix`.
- **Standard `net/http` & First-Class `go.laravel.com` (`laravelbiopage`)**: Plug-and-play `biopage.NewServeMux` or `laravelbiopage.Package()` with `LARAVEL_BIOPAGE_*` env config, `go.laravel.com/cache`, template helpers (`biopage_url`, `biopage_path`), and auto-registered `laravel-biopage.show` route.

---

## Installation

```bash
go get github.com/Linkxtr/laravel-biopage-go@v1.0.0
```

---

## Quick Start (Standalone Pure Go)

```go
package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"

	_ "modernc.org/sqlite"

	biopage "github.com/Linkxtr/laravel-biopage-go"
	links "github.com/Linkxtr/laravel-links-go"
)

func main() {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:biopage.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store, err := biopage.NewSQLStore(db, biopage.DialectSQLite)
	if err != nil {
		log.Fatal(err)
	}
	if err := store.MigrateAll(ctx); err != nil {
		log.Fatal(err)
	}

	engine := biopage.NewEngine(store)
	defer engine.Close()

	linkEngine := links.NewRedirectionEngine(store.LinkStore())
	defer linkEngine.Close()

	mgr := engine.Manager()
	page := &biopage.BioPage{
		Handle:      "khaled",
		DisplayName: "Khaled Sadek",
		Theme:       &biopage.ThemeConfig{PrimaryColor: "#10b981", Mode: biopage.ThemeModeDark},
	}
	_ = mgr.CreatePage(ctx, page, nil)

	lbl := "GitHub"
	url := "https://github.com/Linkxtr"
	_ = mgr.AddBlock(ctx, page.ID, &biopage.BioBlock{
		Type:     biopage.BlockTypeLink,
		Label:    &lbl,
		URL:      &url,
		IsActive: true,
	})

	mux := http.NewServeMux()
	mux.Handle("/", biopage.NewServeMux(engine))
	mux.Handle("/l/", links.NewServeMux(linkEngine))

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

---

## Laravel for Go Integration (`laravelbiopage`)

```go
package main

import (
	laravel "go.laravel.com"

	"github.com/Linkxtr/laravel-biopage-go/laravelbiopage"
	"github.com/Linkxtr/laravel-links-go/laravellinks"
)

func main() {
	laravel.Run(laravel.Options{
		Packages: []laravel.Package{
			laravellinks.Package(),
			laravelbiopage.Package(),
		},
	})
}
```

### Environment Variables

| Variable | Default | Description |
| :--- | :--- | :--- |
| `LARAVEL_BIOPAGE_ROUTES_ENABLED` | `true` | Auto-registers `laravel-biopage.show` public route. |
| `LARAVEL_BIOPAGE_PREFIX` | `@` | `@` (`/@{handle}`), `/` root (`/{handle}`), or path prefix (`bio` -> `/bio/{handle}`). |
| `LARAVEL_BIOPAGE_DOMAIN` | `""` | Optional dedicated domain/subdomain for bio page routes. |
| `LARAVEL_BIOPAGE_BASE_URL` | `""` | Optional external base URL for canonical URLs and QR codes. |
| `LARAVEL_BIOPAGE_RESERVED_HANDLES` | 16 defaults | Comma-separated reserved handles rejected case-insensitively. |
| `LARAVEL_BIOPAGE_AUTO_CREATE_SHORT_LINKS` | `true` | Auto-creates `bp-*` tracked short links for `http`/`https` link blocks. |
| `LARAVEL_BIOPAGE_TENANCY_COLUMN` | `tenant_id` | Tenant scoping column name. |
| `LARAVEL_BIOPAGE_OWNER_ENABLED` | `false` | Enables polymorphic owner metadata workflows. |
| `LARAVEL_BIOPAGE_GEO_DRIVER` | `cloudflare` | GeoIP driver (`cloudflare`, `maxmind`, `null`). |
| `LARAVEL_BIOPAGE_MAXMIND_DATABASE_PATH` | `""` | Path to MaxMind `.mmdb` City database when using `maxmind`. |
| `LARAVEL_BIOPAGE_PRIMARY_COLOR` | `#ff5600` | Default `#RRGGBB` accent color. |
| `LARAVEL_BIOPAGE_MODE` | `system` | Default theme mode (`light`, `dark`, `system`). |
| `LARAVEL_BIOPAGE_QR_SIZE` | `280` | Default QR code pixel width/height. |
| `LARAVEL_BIOPAGE_QR_MARGIN` | `2` | Default QR code quiet-zone margin in modules. |
| `LARAVEL_BIOPAGE_QR_ERROR_CORRECTION` | `M` | QR error correction level (`L`, `M`, `Q`, `H`). |
| `LARAVEL_BIOPAGE_QR_STYLE` | `square` | QR module style (`square`, `dot`, `round`). |
| `LARAVEL_BIOPAGE_QR_EYE_STYLE` | `square` | QR finder eye style (`square`, `circle`, `rounded`). |
| `LARAVEL_BIOPAGE_QR_COLOR` | `""` | Optional QR foreground hex/RGB color. |
| `LARAVEL_BIOPAGE_QR_BACKGROUND_COLOR` | `#ffffff` | Default QR background color. |
| `LARAVEL_BIOPAGE_ALLOW_CUSTOM_SCRIPTS` | `false` | Opt-in gate required to render `PixelProviderCustom` scripts. |
| `LARAVEL_BIOPAGE_CACHE_ENABLED` | `true` | Enables cache-first handle resolution. |
| `LARAVEL_BIOPAGE_CACHE_STORE` | `""` | Named Laravel cache store (defaults to app default store). |
| `LARAVEL_BIOPAGE_CACHE_PREFIX` | `laravel-biopage:handle:` | Cache key prefix prepended to handles. |
| `LARAVEL_BIOPAGE_CACHE_TTL` | `86400` | Cache TTL in seconds or Go duration. |
| `LARAVEL_BIOPAGE_IP_HASH_SALT` | `APP_KEY` / default | Base HMAC salt for monthly rotating IP hashes. |
| `LARAVEL_BIOPAGE_QR_QUERY_PARAM` | `src` | Query parameter name checked for QR scan attribution. |
| `LARAVEL_BIOPAGE_QR_QUERY_VALUE` | `qr` | Query parameter value marking `is_qr_scan = true`. |

### Template Helpers

`laravelbiopage.TemplateFuncs(cfg)` (automatically registered by `laravelbiopage.Package()`) exposes `biopage_url` and `biopage_path`:

```html
<a href="{{ biopage_url "khaled" true }}">My Bio QR Link</a>
<a href="{{ biopage_path "khaled" }}">Relative Bio Path</a>
```

---

## Verification

```bash
gofmt -l .
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go test -race -v ./...
```

---

## License

MIT License — see [LICENSE](LICENSE).
