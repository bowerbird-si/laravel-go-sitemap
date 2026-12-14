# Troubleshooting

Diagnose Sitemaps 0.9 validation and protocol limit errors when building `<urlset>` and `<sitemapindex>` documents.

Match every error with `errors.Is` against the exported sentinel variables.

| Error | Cause | Fix |
| --- | --- | --- |
| `sitemap.ErrInvalidURL` | A `<loc>` or alternate `Href` was not a valid UTF-8 absolute `http://` or `https://` IRI, had fewer than 12 Unicode scalar values in `<loc>`, contained disallowed characters or invalid `%XX` escapes, or had 2,048 or more Unicode scalar values. | Supply valid absolute `http://` or `https://` URLs with 12 to 2,047 Unicode scalar values (for `<loc>`). |
| `sitemap.ErrInvalidLastMod` | `LastModFromYMD`, `LastModFromYMDHMSUTC`, `LastModFromUnix`, `LastModFromTime`, or `ParseLastMod` received a year outside `0001..9999`, an invalid date/time, or a format outside the Sitemaps 0.9 XSD subset (such as year-only, minute-only, or timezone offsets beyond `±14:00`), or a zero `LastMod{}` was attached to an entry. | Use complete dates (`2026-12-14`) or second-precision timestamps with timezone (`2026-12-14T12:00:00Z`). |
| `sitemap.ErrInvalidHreflang` | An `AlternateLink.Hreflang` failed RFC 5646 syntax validation (including grandfathered tags and `"x-default"`, for example `en_US` or `en-u`). | Use hyphen-separated RFC 5646 language tags such as `en`, `nl-BE`, or `"x-default"`. |
| `sitemap.ErrInvalidPriority` | `WithPriority` received a non-finite value (`NaN`/`±Inf`) or a value outside `0.0..1.0`. | Pass a finite `float64` between `0.0` and `1.0` inclusive. |
| `sitemap.ErrInvalidChangeFreq` | A `URL.ChangeFreq` contained a non-empty string outside the seven Sitemaps 0.9 keywords. | Use one of `ChangeFreqAlways` through `ChangeFreqNever`, or leave `ChangeFreq` empty to omit it. |
| `sitemap.ErrEmptyDocument` | `RenderXML` or a response helper was called on a `nil` or empty `Sitemap` or `Index`, which the Sitemaps 0.9 XML schemas reject. | Add at least one `URL` or `IndexEntry` before rendering. |
| `sitemap.ErrTooManyEntries` | A `Sitemap` or `Index` contained more than `sitemap.MaxEntries` (`50_000`) entries. | Split entries across multiple sitemaps and reference them from a `sitemap.Index`. |
| `sitemap.ErrTooLarge` | The rendered UTF-8 XML document exceeded `sitemap.MaxBytes` (`52_428_800` uncompressed bytes). | Reduce the number of URLs per sitemap shard so each file is at most 50 MiB. |
| `laravelsitemap.ErrInvalidCacheControl` | `ResponseWithCacheControl` or `IndexResponseWithCacheControl` received a blank string or bytes outside horizontal tab and visible ASCII `0x20..0x7E` (such as CR/LF). | Supply a non-blank ASCII directive such as `public, max-age=300`. |
