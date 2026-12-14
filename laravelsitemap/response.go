package laravelsitemap

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-sitemap"
)

// DefaultCacheControl is the Cache-Control header applied by [Response] and
// [IndexResponse].
const DefaultCacheControl = "public, max-age=300"

// ErrInvalidCacheControl indicates the supplied Cache-Control header value is
// blank or contains bytes invalid in an HTTP header value.
var ErrInvalidCacheControl = errors.New("invalid Cache-Control header value")

// Response renders s as a 200 OK XML [*web.Response] with [DefaultCacheControl],
// Content-Type application/xml; charset=utf-8, and X-Content-Type-Options: nosniff.
func Response(s *sitemap.Sitemap) (*web.Response, error) {
	return ResponseWithCacheControl(s, DefaultCacheControl)
}

// ResponseWithCacheControl renders s as a 200 OK XML [*web.Response] with a
// custom Cache-Control header, Content-Type application/xml; charset=utf-8, and
// X-Content-Type-Options: nosniff.
//
// CacheControl is checked for non-blank ASCII HTTP field-value syntax (allowing
// horizontal tabs and visible ASCII 0x20..0x7E, rejecting CR, LF, control
// bytes, and non-ASCII bytes); the caller supplies valid directive semantics.
func ResponseWithCacheControl(s *sitemap.Sitemap, cacheControl string) (*web.Response, error) {
	return xmlResponse(cacheControl, s.RenderXML)
}

// IndexResponse renders idx as a 200 OK XML [*web.Response] with
// [DefaultCacheControl], Content-Type application/xml; charset=utf-8, and
// X-Content-Type-Options: nosniff.
func IndexResponse(idx *sitemap.Index) (*web.Response, error) {
	return IndexResponseWithCacheControl(idx, DefaultCacheControl)
}

// IndexResponseWithCacheControl renders idx as a 200 OK XML [*web.Response]
// with a custom Cache-Control header, Content-Type application/xml; charset=utf-8,
// and X-Content-Type-Options: nosniff.
//
// CacheControl is checked for non-blank ASCII HTTP field-value syntax (allowing
// horizontal tabs and visible ASCII 0x20..0x7E, rejecting CR, LF, control
// bytes, and non-ASCII bytes); the caller supplies valid directive semantics.
func IndexResponseWithCacheControl(idx *sitemap.Index, cacheControl string) (*web.Response, error) {
	return xmlResponse(cacheControl, idx.RenderXML)
}

func xmlResponse(cacheControl string, render func() (string, error)) (*web.Response, error) {
	if !validHeaderValue(cacheControl) {
		return nil, ErrInvalidCacheControl
	}
	body, err := render()
	if err != nil {
		return nil, err
	}
	header := http.Header{}
	header.Set("Content-Type", sitemap.XMLContentType)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", cacheControl)
	return &web.Response{
		Status: http.StatusOK,
		Header: header,
		Body:   []byte(body),
	}, nil
}

func validHeaderValue(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		b := value[i]
		if b != '\t' && (b < 0x20 || b > 0x7E) {
			return false
		}
	}
	return true
}
