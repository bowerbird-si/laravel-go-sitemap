# 0001. Strict Sitemaps 0.9 validation with stdlib core and Laravel adapter

Date: 2026-12-14

## Context

`laravel-go-sitemap` is the Go twin of `laravel-rust-sitemap` v0.1.0. Sitemaps 0.9 schemas enforce non-empty documents, 12-to-2047 character `<loc>` values, at most 50,000 entries and 50 MiB uncompressed UTF-8 XML, and XSD-compatible `<lastmod>` timestamps. Laravel for Go v0.3.0 imports `go.laravel.com/pagination`, which does not build on 32-bit `GOARCH=386`.

## Decision

- Keep the root package `sitemap` free of third-party and framework imports (Go standard library only), validating Sitemaps 0.9 schema limits, ASCII-only scheme/language case folding, and byte limits while writing XML.
- Provide Laravel for Go `*web.Response` helpers in the `laravelsitemap` subpackage.
- Verify the three committed `<urlset>` and `<sitemapindex>` golden fixtures against `laravel-rust-sitemap` v0.1.0 byte-for-byte.

## Consequences

- Standalone CLI tools and static generators import only `github.com/bowerbird-si/laravel-go-sitemap` with zero transitive dependencies and full 32-bit support.
- Malformed URLs, empty sitemaps, invalid dates, and limit overflows fail fast with `errors.Is` sentinel errors instead of producing XML that search engines reject.
