package laravelsitemap_test

import (
	"fmt"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-sitemap"
	"github.com/bowerbird-si/laravel-go-sitemap/laravelsitemap"
)

func ExampleResponse() {
	res, err := laravelsitemap.Response(
		sitemap.New().Add(sitemap.NewURL("https://example.com/posts")),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Status, res.Header.Get("Content-Type"), res.Header.Get("Cache-Control"))
	// Output:
	// 200 application/xml; charset=utf-8 public, max-age=300
}

// Compile-checked example showing how to mount /sitemap.xml and
// /sitemap-posts.xml in a Laravel for Go application.
func Example_routes() {
	_, _ = laravel.New(laravel.Options{
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Get("/sitemap.xml", func(*web.Request) *web.Response {
					res, err := laravelsitemap.IndexResponse(
						sitemap.NewIndex().Add(sitemap.NewIndexEntry("https://example.com/sitemap-posts.xml")),
					)
					if err != nil {
						return web.Text("sitemap error").WithStatus(http.StatusInternalServerError)
					}
					return res
				})
				route.Get("/sitemap-posts.xml", func(*web.Request) *web.Response {
					res, err := laravelsitemap.ResponseWithCacheControl(
						sitemap.New().Add(sitemap.NewURL("https://example.com/posts")),
						"public, max-age=60",
					)
					if err != nil {
						return web.Text("sitemap error").WithStatus(http.StatusInternalServerError)
					}
					return res
				})
			},
		},
	})
}
