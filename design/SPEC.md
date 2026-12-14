# XML Sitemaps (Sitemaps 0.9)

This original Go package builds and validates Sitemaps 0.9 `<urlset>` and `<sitemapindex>` XML documents and serves HTTP responses in Laravel for Go v0.3.0. It mirrors `bowerbird-si/laravel-rust-sitemap` v0.1.0 in idiomatic Go.

## Model and validation contract

- Root package `sitemap` (`github.com/bowerbird-si/laravel-go-sitemap`) uses only the Go standard library and builds on 32-bit targets (`GOARCH=386`).
- `Sitemap` builds a `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` document from `URL` entries (`Loc`, optional `LastMod`, `ChangeFreq`, `Priority`, and `AlternateLink` hreflang alternates).
- `Index` builds a `<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` document from `IndexEntry` items (`Loc`, optional `LastMod`).
- `xmlns:xhtml="http://www.w3.org/1999/xhtml"` is added to `<urlset>` only when at least one URL includes an `AlternateLink`.
- `LastMod` validates Sitemaps 0.9 XSD-compatible W3C Datetime values (`YYYY-MM-DD` with optional `Z`/`±hh:mm` and `YYYY-MM-DDThh:mm:ss[.fraction](Z|±hh:mm)` with `|offset| <= 14:00`) across Gregorian years `0001..9999`.
- `RenderXML` enforces Sitemaps 0.9 schema and protocol constraints:
  - At least 1 entry (`ErrEmptyDocument` on empty or `nil` builders) and at most `MaxEntries` (`50_000`, inclusive) entries per document (`ErrTooManyEntries`).
  - At most `MaxBytes` (`52_428_800`, inclusive) uncompressed UTF-8 XML bytes (`ErrTooLarge`).
  - At least 12 Unicode scalar values for `<loc>` and strictly fewer than `MaxURLLength` (`2_048`, exclusive — at most 2,047 Unicode scalar values before XML escaping) for every `http://` or `https://` URL (`ErrInvalidURL`). Callers enforce same-host and serving-directory scope for `<loc>` entries.
  - Finite `Priority` within `0.0..1.0` (`ErrInvalidPriority`), rendered with one decimal place (`-0.0` normalized to `0.0`).
  - Valid Sitemaps 0.9 `ChangeFreq` keywords (`ErrInvalidChangeFreq` for non-empty unknown strings).
  - RFC 5646 syntax validation (including grandfathered tags, duplicate variant/singleton checks, and `"x-default"`, without IANA registry lookup) for `AlternateLink.Hreflang` (`ErrInvalidHreflang`).
  - XML entity escaping for `&`, `<`, `>`, `"`, and `'`.

## Laravel integration

Subpackage `laravelsitemap` (`github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap`) integrates with `go.laravel.com` v0.3.0:

- `Response`, `ResponseWithCacheControl`, `IndexResponse`, and `IndexResponseWithCacheControl` return `(*web.Response, error)` with `200 OK`, `Content-Type: application/xml; charset=utf-8`, `X-Content-Type-Options: nosniff`, and `Cache-Control: public, max-age=300` (`DefaultCacheControl`) by default.

## Scope

The package generates Sitemaps 0.9 XML documents and HTTP responses in memory. Crawling routes, sharding large sites across multiple sitemaps, gzip compression, and `robots.txt` registration belong in the application layer.
