# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-14

### Added

- Framework-free `sitemap` package (`github.com/bowerbird-si/laravel-go-sitemap`) building and rendering Sitemaps 0.9 `<urlset>` and `<sitemapindex>` XML documents (`Sitemap`, `URL`, `Index`, `IndexEntry`, `LastMod`, `ChangeFreq`, `AlternateLink`).
- Validation for Sitemaps 0.9 XSD non-empty documents, 50,000-entry limit, 50 MiB uncompressed UTF-8 XML byte limit, 12-to-2,047 character `<loc>` IRIs, XSD-compatible W3C Datetime `<lastmod>` (`0001..9999`), finite `0.0..1.0` priorities, RFC 5646 `hreflang` syntax (including grandfathered tags and `x-default`), and XML entity escaping.
- Three golden fixtures matching `bowerbird-si/laravel-rust-sitemap` v0.1.0 byte-for-byte.
- `laravelsitemap` subpackage (`github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap`) for Laravel for Go v0.3.0 `*web.Response` helpers (`Response`, `ResponseWithCacheControl`, `IndexResponse`, `IndexResponseWithCacheControl`).
- Package documentation (`docs/index.md`, `getting-started.md`, `cookbook.md`, `troubleshooting.md`, `differences-from-rust.md`, `home.toml`).
