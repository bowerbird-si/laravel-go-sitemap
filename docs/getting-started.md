# Getting started

Install the module, build a validated Sitemaps 0.9 `<urlset>` or `<sitemapindex>`, and serve XML responses from Laravel for Go routes.

## Install

Use Go 1.27 or later with Laravel for Go v0.3.0.

```shellscript
go get github.com/bowerbird-si/laravel-go-sitemap
```

The root `sitemap` package uses only the Go standard library. Import `github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap` when you want `*web.Response` helpers for Laravel for Go routes.

## Build a sitemap and sitemap index

The [quick-start example](../example_test.go) creates a `Sitemap` with `LastMod`, `ChangeFreq`, `Priority`, and `AlternateLink`, builds an `Index`, and renders both XML documents. Both documents require at least one entry to satisfy the Sitemaps 0.9 schemas. Base `<urlset>` and `<sitemapindex>` output validates directly against the official Sitemaps 0.9 XSD; sitemaps with `AlternateLink` (`xhtml:link`) follow Google's localized-versions extension and require an XHTML element declaration alongside the base Sitemaps 0.9 XSD for strict XSD validation.

Per the [Sitemaps 0.9 protocol](https://www.sitemaps.org/protocol.html), all `<loc>` URLs in a sitemap must share the host and scheme where the sitemap is served (and stay within the directory path of the sitemap file), and a sitemap index must list sitemaps on the same host. `RenderXML` validates URL syntax and length; callers enforce host and path-scope rules for their serving location.

| Sitemaps 0.9 limit | Constant | Rule |
| --- | --- | --- |
| Maximum entries per document | `sitemap.MaxEntries` (`50_000`) | Inclusive |
| Maximum uncompressed XML size | `sitemap.MaxBytes` (`52_428_800`) | Inclusive (50 MiB) |
| Maximum URL length | `sitemap.MaxURLLength` (`2_048`) | Exclusive (up to 2,047 Unicode scalar values before escaping) |
| Minimum `<loc>` length | — | 12 Unicode scalar values (Sitemaps 0.9 XSD `tLoc`) |
| Default Laravel `Cache-Control` | `laravelsitemap.DefaultCacheControl` | `public, max-age=300` |

## Serve sitemaps in Laravel for Go

See the [Laravel route example](../laravelsitemap/example_test.go) for mounting `/sitemap.xml` and `/sitemap-posts.xml`. Call `laravelsitemap.Response`, `ResponseWithCacheControl`, `IndexResponse`, or `IndexResponseWithCacheControl` to return `200 OK`, `Content-Type: application/xml; charset=utf-8`, `X-Content-Type-Options: nosniff`, and `Cache-Control`.

Read the [cookbook](cookbook.md) for localized `hreflang` alternates, sharding across multiple sitemaps, and framework-free usage.
