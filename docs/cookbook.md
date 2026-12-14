# Cookbook

Add localized `xhtml:link` alternates, split large URL sets across an `Index`, parse W3C Datetime strings for `<lastmod>`, and render sitemaps without Laravel.

## Add localized `hreflang` alternates

Attach `sitemap.AlternateLink` entries to any `sitemap.URL`. The renderer adds `xmlns:xhtml="http://www.w3.org/1999/xhtml"` automatically only when at least one alternate is present, and checks every `Hreflang` against RFC 5646 syntax (including grandfathered tags, duplicate variant/singleton checks, and `"x-default"`). Because the base Sitemaps 0.9 XSD uses a strict wildcard (`processContents="strict"`), strict XSD validation of sitemaps containing `xhtml:link` requires providing an XHTML element declaration alongside `sitemap.xsd`.

```go
package sitemap_test

import "github.com/bowerbird-si/laravel-go-sitemap"

func localizedSitemap() (string, error) {
	return sitemap.New().
		Add(
			sitemap.NewURL("https://example.com/en/docs").
				WithAlternate(sitemap.NewAlternateLink("en", "https://example.com/en/docs")).
				WithAlternate(sitemap.NewAlternateLink("nl-BE", "https://example.com/nl/docs")).
				WithAlternate(sitemap.NewAlternateLink("x-default", "https://example.com/en/docs")),
		).
		RenderXML()
}
```

## Shard large sites with `Index`

Because Sitemaps 0.9 caps each `<urlset>` at `sitemap.MaxEntries` (`50_000`) entries and `sitemap.MaxBytes` (`50 MiB`), split large collections into chunks and list them from a `sitemap.Index`:

```go
package sitemap_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-sitemap"
)

func buildIndex(shardCount int, updatedAt string) (string, error) {
	lm, err := sitemap.ParseLastMod(updatedAt)
	if err != nil {
		return "", err
	}
	idx := sitemap.NewIndex()
	for page := 1; page <= shardCount; page++ {
		idx.Add(
			sitemap.NewIndexEntry(fmt.Sprintf("https://example.com/sitemap-%d.xml", page)).
				WithLastMod(lm),
		)
	}
	return idx.RenderXML()
}
```

## Convert standard `time.Time` values

Convert an existing Go `time.Time` into a UTC `sitemap.LastMod` at second precision with `sitemap.LastModFromTime`. Sub-second precision is truncated and years outside `0001..9999` UTC return `sitemap.ErrInvalidLastMod`.

## Use without Laravel for Go

Import only `github.com/bowerbird-si/laravel-go-sitemap` for static-site generators or CLI jobs that write `sitemap.xml` directly to disk. The root package has no framework or third-party dependencies. Call `doc.RenderXML()` or `index.RenderXML()` to obtain the UTF-8 XML string.
