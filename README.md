# laravel-go-sitemap

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-sitemap/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-sitemap/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-sitemap) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-sitemap/) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

XML Sitemap and Sitemap Index (Sitemaps 0.9) builder and HTTP responses for Laravel for Go. Build Sitemaps 0.9 `<urlset>` and `<sitemapindex>` XML documents with XSD-compatible `<lastmod>`, optional `hreflang` alternates (`xmlns:xhtml`, added only when alternates are present; strict XSD validation of extended output requires an XHTML element declaration alongside the base Sitemaps 0.9 XSD), and protocol limit checks. Callers are responsible for ensuring `<loc>` URLs belong to the sitemap's serving host and path scope as required by the Sitemaps 0.9 protocol.

The root `sitemap` package uses only the Go standard library and builds on 32-bit `GOARCH=386`. The `laravelsitemap` subpackage returns Laravel for Go v0.4.0 `*web.Response` values.

## Quick start

```shellscript
go get github.com/bowerbird-si/laravel-go-sitemap
```

```go
package sitemap_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-sitemap"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	lastmod, err := sitemap.LastModFromYMD(2026, 12, 14)
	if err != nil {
		panic(err)
	}
	doc := sitemap.New().Add(
		sitemap.NewURL("https://example.com/posts").
			WithLastMod(lastmod).
			WithChangeFreq(sitemap.ChangeFreqWeekly).
			WithPriority(0.5).
			WithAlternate(sitemap.NewAlternateLink("fr", "https://example.com/fr/posts")),
	)
	index := sitemap.NewIndex().Add(
		sitemap.NewIndexEntry("https://example.com/sitemap-posts.xml").WithLastMod(lastmod),
	)

	sitemapXML, err := doc.RenderXML()
	if err != nil {
		panic(err)
	}
	indexXML, err := index.RenderXML()
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(sitemapXML, "<urlset"), strings.Contains(indexXML, "<sitemapindex"))
	// Output:
	// true true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it. See [`laravelsitemap/example_test.go`](laravelsitemap/example_test.go) for mounting `/sitemap.xml` and `/sitemap-posts.xml` routes in Laravel for Go.

## Installation and configuration

Import `github.com/bowerbird-si/laravel-go-sitemap` for standalone XML rendering, or add `github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap` for `Response`, `ResponseWithCacheControl`, `IndexResponse`, and `IndexResponseWithCacheControl`.

Read [Getting started](docs/getting-started.md), the [cookbook](docs/cookbook.md), [troubleshooting](docs/troubleshooting.md), and [differences from the Rust package](docs/differences-from-rust.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-sitemap` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

The root `sitemap` package builds and passes tests on 32-bit `GOARCH=386`. The `laravelsitemap` adapter targets 64-bit platforms because `go.laravel.com` v0.4.0's `pagination` package overflows 32-bit `int`.

<!-- kit:counts -->
19 tests (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-sitemap`](https://github.com/bowerbird-si/laravel-rust-sitemap): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Implements the [Sitemaps 0.9 XML protocol](https://www.sitemaps.org/protocol.html) and [W3C Datetime](https://www.w3.org/TR/NOTE-datetime) formatting for [Laravel for Go](https://github.com/laravel/go-framework).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
