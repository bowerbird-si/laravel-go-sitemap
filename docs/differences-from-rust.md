# Differences from the Rust package

`laravel-go-sitemap` mirrors [`laravel-rust-sitemap`](https://github.com/bowerbird-si/laravel-rust-sitemap) v0.1.0 with idiomatic Go naming, error sentinels, and package layout. Three committed golden fixtures match the Rust twin byte-for-byte; intentional Go differences and shared validator limits are listed below.

## Package layout instead of Cargo features

In Rust, `laravel-rust-sitemap` gates HTTP response helpers behind the default `laravel` Cargo feature. In Go, the module splits into two packages:

- `github.com/bowerbird-si/laravel-go-sitemap` (`package sitemap`): framework-free core with zero external dependencies, tested on 32-bit `GOARCH=386`.
- `github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap` (`package laravelsitemap`): Laravel for Go v0.3.0 `*web.Response` helpers (`Response`, `ResponseWithCacheControl`, `IndexResponse`, `IndexResponseWithCacheControl`), targeting 64-bit platforms because `go.laravel.com` v0.3.0's `pagination` package overflows 32-bit `int`.

## Go type names and `float64` priority

To avoid package-name stutter in Go (`sitemap.URL` rather than `sitemap.SitemapUrl`):

| Rust (`laravel_rust_sitemap`) | Go (`sitemap`) |
| --- | --- |
| `SitemapUrl` | `URL` (`NewURL`) |
| `SitemapIndex` | `Index` (`NewIndex`) |
| `SitemapIndexEntry` | `IndexEntry` (`NewIndexEntry`) |
| `SITEMAP_XML_CONTENT_TYPE` | `XMLContentType` |
| `MAX_ENTRIES`, `MAX_BYTES`, `MAX_URL_LENGTH` | `MaxEntries`, `MaxBytes`, `MaxURLLength` |
| `priority: Option<f32>` | `Priority *float64` |

`Priority` uses `float64` (standard for Go numeric literals and `math` helpers) and formats finite values in `0.0..1.0` to one decimal place with `-0.0` normalized to `0.0`. Near half-way decimal boundaries, `float64` and Rust's `f32` can round differently for the same decimal literal: for example, `0.45` renders as `0.5` in Go (`float64`) and `0.4` in Rust (`f32`).

## Sentinel errors and open `ChangeFreq`

Rust uses a closed `SitemapError` enum and `ChangeFreq` enum. Go exposes `errors.Is` sentinel variables (`sitemap.ErrInvalidURL`, `sitemap.ErrEmptyDocument`, and so on) plus `sitemap.ErrInvalidChangeFreq` for unrecognized non-empty `ChangeFreq` strings.

HTTP `Cache-Control` syntax validation lives in the adapter as `laravelsitemap.ErrInvalidCacheControl`. It checks for a non-blank ASCII HTTP field value (allowing horizontal tabs and visible ASCII `0x20..0x7E`, rejecting CR/LF and control bytes); callers supply valid directive semantics.

## Standard `time.Time` conversion and zero `LastMod`

In addition to `LastModFromYMD`, `LastModFromYMDHMSUTC`, `LastModFromUnix`, and `ParseLastMod`, Go provides `sitemap.LastModFromTime(time.Time)` (converting to UTC via 64-bit Unix seconds at second precision within years `0001..9999`, safe on 32-bit `GOARCH=386`).

The zero value `sitemap.LastMod{}` reports `IsZero() == true` and is rejected with `sitemap.ErrInvalidLastMod` if attached to an entry.

## Pointer builder, ownership, and `Clone`

`sitemap.New` and `sitemap.NewIndex` return `*Sitemap` and `*Index` whose `Add` methods mutate the receiver and return it for chaining, combining Rust's `add` and `push`. Mutating `Add` calls require a non-nil receiver; `RenderXML`, `Len`, `IsEmpty`, `URLs`, and `Entries` handle a `nil` receiver safely (`RenderXML` returns `ErrEmptyDocument`).

`Add` copies the `URL` or `IndexEntry` struct while sharing nested `Alternates` slices and `*LastMod`/`*float64` pointers unless cloned. `URLs()` and `Entries()` copy only the outer slice while sharing nested values. Use `Clone()` when deriving independent deep copies.

## Invalid UTF-8 bytes, schema notes, and shared validator scope

Go strings can contain arbitrary bytes, so `laravel-go-sitemap` rejects invalid UTF-8 in URLs, `LastMod`, and `Hreflang` tags.

Both twins share the following validation scope:

- **URLs and IRIs:** absolute `http://` or `https://` IRIs where explicit ports must be non-empty ASCII digits fitting in `uint16`, bracketed IP literals must be unscoped IPv6 addresses, and raw Unicode whitespace is rejected. `<loc>` requires at least 12 Unicode scalar values (the Sitemaps 0.9 XSD `tLoc` `minLength`) and strictly fewer than 2,048 (`<= 2,047`, following the Sitemaps 0.9 protocol prose; the XSD `maxLength` facet itself is 2,048). Callers enforce Sitemaps 0.9 same-host and serving-directory rules.
- **Language tags (`hreflang`):** checks RFC 5646 syntax (including grandfathered tags, duplicate variant/singleton checks, and `"x-default"`) without consulting the IANA subtag registry.
- **XHTML alternates and XSD validation:** base `<urlset>` and `<sitemapindex>` documents validate against the official Sitemaps 0.9 XSD. Documents with `AlternateLink` emit Google's `<xhtml:link rel="alternate" .../>` extension, so strict XSD validation requires supplying an XHTML element declaration alongside `sitemap.xsd`.

Golden tests in [`testdata/golden/`](../testdata/golden) verify that the three `<urlset>` and `<sitemapindex>` fixtures match `laravel-rust-sitemap` v0.1.0 byte-for-byte.
