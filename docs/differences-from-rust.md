# Differences from the Rust package

`laravel-go-sitemap` mirrors [`laravel-rust-sitemap`](https://github.com/bowerbird-si/laravel-rust-sitemap) v0.1.0 with idiomatic Go naming, error sentinels, and package layout. Three committed golden fixtures match the Rust twin byte-for-byte; intentional Go differences and shared validator limits are listed below.

## Package layout instead of Cargo features

In Rust, `laravel-rust-sitemap` gates HTTP response helpers behind the default `laravel` Cargo feature. In Go, the module splits into two packages:

- `github.com/bowerbird-si/laravel-go-sitemap` (`package sitemap`): framework-free core with zero external dependencies, compatible with `GOARCH=386`.
- `github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap` (`package laravelsitemap`): Laravel for Go v0.3.0 `*web.Response` helpers (`Response`, `ResponseWithCacheControl`, `IndexResponse`, `IndexResponseWithCacheControl`).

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

`Priority` uses `float64` (standard for Go numeric literals and `math` helpers) and formats finite values in `0.0..1.0` to one decimal place with `-0.0` normalized to `0.0`.

## Sentinel errors and open `ChangeFreq`

Rust uses a closed `SitemapError` enum and `ChangeFreq` enum. Go exposes `errors.Is` sentinel variables (`sitemap.ErrInvalidURL`, `sitemap.ErrEmptyDocument`, and so on) plus `sitemap.ErrInvalidChangeFreq` for unrecognized non-empty `ChangeFreq` strings.

HTTP `Cache-Control` syntax validation lives in the adapter as `laravelsitemap.ErrInvalidCacheControl`. It checks for a non-blank ASCII HTTP field value (allowing horizontal tabs and visible ASCII `0x20..0x7E`, rejecting CR/LF and control bytes); callers supply valid directive semantics.

## Standard `time.Time` conversion and zero `LastMod`

In addition to `LastModFromYMD`, `LastModFromYMDHMSUTC`, `LastModFromUnix`, and `ParseLastMod`, Go provides `sitemap.LastModFromTime(time.Time)` (converting to UTC at second precision within years `0001..9999`).

The zero value `sitemap.LastMod{}` reports `IsZero() == true` and is rejected with `sitemap.ErrInvalidLastMod` if attached to an entry.

## Pointer builder, ownership, and `Clone`

`sitemap.New` and `sitemap.NewIndex` return `*Sitemap` and `*Index` whose `Add` methods mutate the receiver and return it for chaining, combining Rust's `add` and `push`. Mutating `Add` calls require a non-nil receiver; `RenderXML`, `Len`, `IsEmpty`, `URLs`, and `Entries` handle a `nil` receiver safely (`RenderXML` returns `ErrEmptyDocument`).

`Add` copies the `URL` or `IndexEntry` struct while sharing nested `Alternates` slices and `*LastMod`/`*float64` pointers unless cloned. Use `Clone()` when deriving independent copies.

## Invalid UTF-8 bytes and shared validator scope

Go strings can contain arbitrary bytes, so `laravel-go-sitemap` rejects invalid UTF-8 in URLs, `LastMod`, and `Hreflang` tags.

Both twins validate RFC 5646 `hreflang` syntax (including grandfathered tags, duplicate variant/singleton checks, and `"x-default"`) without consulting the IANA subtag registry, and leave Sitemaps 0.9 same-host and serving-directory checks to the caller.

Golden tests in [`testdata/golden/`](../testdata/golden) verify that the three `<urlset>` and `<sitemapindex>` fixtures match `laravel-rust-sitemap` v0.1.0 byte-for-byte.
