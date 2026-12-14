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
