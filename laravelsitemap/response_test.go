package laravelsitemap_test

import (
	"encoding/xml"
	"errors"
	"net/http"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-sitemap"
	"github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap"
)

const (
	postsLocation = "https://example.com/sitemap-posts.xml"
	pageLocation  = "https://example.com/posts?topic=go&sort=new"
)

func TestLaravelRouterServesBothDocumentsWithXMLHeaders(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Get("/sitemap.xml", func(*web.Request) *web.Response {
					res, err := laravelsitemap.IndexResponse(
						sitemap.NewIndex().Add(sitemap.NewIndexEntry(postsLocation)),
					)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/sitemap-posts.xml", func(*web.Request) *web.Response {
					res, err := laravelsitemap.ResponseWithCacheControl(
						sitemap.New().Add(sitemap.NewURL(pageLocation)),
						"private, max-age=60",
					)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
			},
		},
	}, laraveltest.Env(map[string]string{
		"APP_ENV": "testing",
		"APP_URL": "https://example.com",
	}))

	cases := []struct {
		path  string
		root  string
		cache string
		loc   string
	}{
		{"/sitemap.xml", "<sitemapindex", "public, max-age=300", postsLocation},
		{"/sitemap-posts.xml", "<urlset", "private, max-age=60", "https://example.com/posts?topic=go&amp;sort=new"},
	}

	for _, tc := range cases {
		resp := client.Get(tc.path)
		resp.AssertOK()
		if vals := resp.Header.Values("Content-Type"); len(vals) != 1 || vals[0] != "application/xml; charset=utf-8" {
			t.Fatalf("%s: Content-Type = %v", tc.path, vals)
		}
		if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("%s: X-Content-Type-Options = %q", tc.path, got)
		}
		if got := resp.Header.Get("Cache-Control"); got != tc.cache {
			t.Fatalf("%s: Cache-Control = %q, want %q", tc.path, got, tc.cache)
		}
		if !strings.Contains(resp.Body, tc.root) || !strings.Contains(resp.Body, tc.loc) {
			t.Fatalf("%s: unexpected body:\n%s", tc.path, resp.Body)
		}
		var v any
		if err := xml.Unmarshal([]byte(resp.Body), &v); err != nil {
			t.Fatalf("%s: invalid XML: %v", tc.path, err)
		}
	}

	client.Get("/missing").AssertStatus(http.StatusNotFound)
}

func TestResponseMethodsCacheControlAndErrors(t *testing.T) {
	res, err := laravelsitemap.Response(sitemap.New().Add(sitemap.NewURL(pageLocation)))
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Header.Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q", got)
	}

	idxRes, err := laravelsitemap.IndexResponseWithCacheControl(
		sitemap.NewIndex().Add(sitemap.NewIndexEntry(postsLocation)),
		"no-store",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := idxRes.Header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}

	if _, err := laravelsitemap.Response(sitemap.New()); !errors.Is(err, sitemap.ErrEmptyDocument) {
		t.Fatalf("got %v, want ErrEmptyDocument", err)
	}
	if _, err := laravelsitemap.IndexResponse(sitemap.NewIndex()); !errors.Is(err, sitemap.ErrEmptyDocument) {
		t.Fatalf("got %v, want ErrEmptyDocument", err)
	}

	for _, invalid := range []string{
		"",
		" \t ",
		"no-store\r\nx-extra: value",
		"max-age=\x00",
		"max-age=\x7f",
		"max-age=\u00e9",
	} {
		if _, err := laravelsitemap.ResponseWithCacheControl(sitemap.New(), invalid); !errors.Is(err, laravelsitemap.ErrInvalidCacheControl) {
			t.Fatalf("sitemap accepted bad Cache-Control %q: %v", invalid, err)
		}
		if _, err := laravelsitemap.IndexResponseWithCacheControl(sitemap.NewIndex(), invalid); !errors.Is(err, laravelsitemap.ErrInvalidCacheControl) {
			t.Fatalf("index accepted bad Cache-Control %q: %v", invalid, err)
		}
	}

	if _, err := laravelsitemap.Response(sitemap.New().Add(sitemap.NewURL("/relative"))); !errors.Is(err, sitemap.ErrInvalidURL) {
		t.Fatalf("got %v, want ErrInvalidURL", err)
	}
	if _, err := laravelsitemap.IndexResponse(sitemap.NewIndex().Add(sitemap.NewIndexEntry("/relative"))); !errors.Is(err, sitemap.ErrInvalidURL) {
		t.Fatalf("got %v, want ErrInvalidURL", err)
	}
}
