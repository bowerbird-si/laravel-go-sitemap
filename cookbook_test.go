package sitemap_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-sitemap"
)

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

func TestCookbookRecipes(t *testing.T) {
	out, err := localizedSitemap()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `xmlns:xhtml="http://www.w3.org/1999/xhtml"`) || !strings.Contains(out, `hreflang="nl-BE"`) {
		t.Fatalf("unexpected localized sitemap: %s", out)
	}

	idxOut, err := buildIndex(3, "2026-12-14")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(idxOut, "https://example.com/sitemap-3.xml") {
		t.Fatalf("unexpected index: %s", idxOut)
	}
}
