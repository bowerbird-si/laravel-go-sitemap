package sitemap_test

import (
	"encoding/xml"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-sitemap"
)

const (
	sitemapNS = "http://www.sitemaps.org/schemas/sitemap/0.9"
	xhtmlNS   = "http://www.w3.org/1999/xhtml"
	homeURL   = "https://example.com/"
)

type xmlNode struct {
	name  xml.Name
	attrs []xml.Attr
	text  string
	nodes []*xmlNode
}

func parseXML(t *testing.T, input string) *xmlNode {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(input))
	var stack []*xmlNode
	var root *xmlNode
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("xml decode failed: %v\ninput:\n%s", err, input)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			node := &xmlNode{name: v.Name, attrs: v.Attr}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.nodes = append(parent.nodes, node)
			} else {
				root = node
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(v)
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil {
		t.Fatalf("empty XML document")
	}
	return root
}

func (n *xmlNode) attr(space, local string) (string, bool) {
	for _, a := range n.attrs {
		if a.Name.Space == space && a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

func (n *xmlNode) childText(space, local string) (string, bool) {
	for _, c := range n.nodes {
		if c.name.Space == space && c.name.Local == local {
			return c.text, true
		}
	}
	return "", false
}

func renderLoc(loc string) (string, error) {
	return sitemap.New().Add(sitemap.NewURL(loc)).RenderXML()
}

func TestGoldenMatchesRustTwin(t *testing.T) {
	t.Run("full.urlset.xml", func(t *testing.T) {
		firstLoc := "https://example.com/café?tag=one&tag=two's"
		altLoc := "https://example.test/fr?tag=one&tag=two's"
		lm, err := sitemap.ParseLastMod("2024-02-29T05:30:45.123+01:00")
		if err != nil {
			t.Fatal(err)
		}
		got, err := sitemap.New().
			Add(
				sitemap.NewURL(firstLoc).
					WithLastMod(lm).
					WithChangeFreq(sitemap.ChangeFreqWeekly).
					WithPriority(0.5).
					WithAlternate(sitemap.NewAlternateLink("fr-FR", altLoc)).
					WithAlternate(sitemap.NewAlternateLink("x-default", homeURL)),
			).
			Add(sitemap.NewURL(homeURL)).
			RenderXML()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "full.urlset.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("full.urlset.xml mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})

	t.Run("simple.urlset.xml", func(t *testing.T) {
		got, err := sitemap.New().Add(sitemap.NewURL(homeURL)).RenderXML()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "simple.urlset.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("simple.urlset.xml mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})

	t.Run("index.sitemapindex.xml", func(t *testing.T) {
		lm, err := sitemap.LastModFromYMD(2026, 12, 14)
		if err != nil {
			t.Fatal(err)
		}
		got, err := sitemap.NewIndex().
			Add(sitemap.NewIndexEntry("https://example.com/sitemap-posts.xml?lang=en&order=asc").WithLastMod(lm)).
			Add(sitemap.NewIndexEntry("https://example.com/sitemap-pages.xml")).
			RenderXML()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "index.sitemapindex.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("index.sitemapindex.xml mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})
}

func TestSitemapXMLOrderedNamespacedEntriesAndEscapedValues(t *testing.T) {
	firstLoc := "https://example.com/café?tag=one&tag=two's"
	altLoc := "https://example.test/fr?tag=one&tag=two's"
	lm, err := sitemap.ParseLastMod("2024-02-29T05:30:45.123+01:00")
	if err != nil {
		t.Fatal(err)
	}
	first := sitemap.NewURL(firstLoc).
		WithLastMod(lm).
		WithChangeFreq(sitemap.ChangeFreqWeekly).
		WithPriority(0.5).
		WithAlternate(sitemap.NewAlternateLink("fr-FR", altLoc)).
		WithAlternate(sitemap.NewAlternateLink("x-default", homeURL))
	second := sitemap.NewURL(homeURL)
	s := sitemap.New().Add(first).Add(second)
	if s.Len() != 2 || s.IsEmpty() || len(s.URLs()) != 2 {
		t.Fatalf("unexpected len/urls")
	}

	out, err := s.RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"") {
		t.Fatalf("unexpected XML header")
	}
	if !strings.Contains(out, "tag=one&amp;tag=two&apos;s") {
		t.Fatalf("expected XML-escaped query string")
	}

	root := parseXML(t, out)
	if root.name.Space != sitemapNS || root.name.Local != "urlset" {
		t.Fatalf("root = %+v", root.name)
	}
	if ns, _ := root.attr("xmlns", "xhtml"); ns != xhtmlNS {
		t.Fatalf("xmlns:xhtml = %q", ns)
	}
	if len(root.nodes) != 2 {
		t.Fatalf("urls = %d, want 2", len(root.nodes))
	}
	u0 := root.nodes[0]
	if loc, _ := u0.childText(sitemapNS, "loc"); loc != firstLoc {
		t.Fatalf("loc = %q", loc)
	}
	if mod, _ := u0.childText(sitemapNS, "lastmod"); mod != "2024-02-29T05:30:45.123+01:00" {
		t.Fatalf("lastmod = %q", mod)
	}
	if cf, _ := u0.childText(sitemapNS, "changefreq"); cf != "weekly" {
		t.Fatalf("changefreq = %q", cf)
	}
	if p, _ := u0.childText(sitemapNS, "priority"); p != "0.5" {
		t.Fatalf("priority = %q", p)
	}
	var alts []*xmlNode
	for _, n := range u0.nodes {
		if n.name.Space == xhtmlNS && n.name.Local == "link" {
			alts = append(alts, n)
		}
	}
	if len(alts) != 2 {
		t.Fatalf("alternates = %d, want 2", len(alts))
	}
	if v, _ := alts[0].attr("", "hreflang"); v != "fr-FR" {
		t.Fatalf("alts[0].hreflang = %q", v)
	}
	if v, _ := alts[0].attr("", "href"); v != altLoc {
		t.Fatalf("alts[0].href = %q", v)
	}
	if v, _ := alts[1].attr("", "hreflang"); v != "x-default" {
		t.Fatalf("alts[1].hreflang = %q", v)
	}
}

func TestEmptyDocumentsRejectedAndNoAlternatesOmitsXHTML(t *testing.T) {
	if _, err := sitemap.New().RenderXML(); !errors.Is(err, sitemap.ErrEmptyDocument) {
		t.Fatalf("got %v, want ErrEmptyDocument", err)
	}
	if _, err := sitemap.NewIndex().RenderXML(); !errors.Is(err, sitemap.ErrEmptyDocument) {
		t.Fatalf("got %v, want ErrEmptyDocument", err)
	}
	var nilSitemap *sitemap.Sitemap
	if _, err := nilSitemap.RenderXML(); !errors.Is(err, sitemap.ErrEmptyDocument) {
		t.Fatalf("nil sitemap: got %v, want ErrEmptyDocument", err)
	}
	var nilIndex *sitemap.Index
	if _, err := nilIndex.RenderXML(); !errors.Is(err, sitemap.ErrEmptyDocument) {
		t.Fatalf("nil index: got %v, want ErrEmptyDocument", err)
	}

	out, err := sitemap.New().Add(sitemap.NewURL(homeURL)).RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "xmlns:xhtml") {
		t.Fatalf("unexpected xmlns:xhtml in %s", out)
	}
	root := parseXML(t, out)
	if root.name.Space != sitemapNS || root.name.Local != "urlset" || len(root.nodes) != 1 {
		t.Fatalf("unexpected simple urlset")
	}
}

func TestValidAbsoluteIRIsAndMalformedLocations(t *testing.T) {
	for _, loc := range []string{
		"https://[2001:db8::1]:8443/café?q=%F0%9F%8C%8D#first",
		"http://[::ffff:192.0.2.1]",
		"HTTPS://example.test:443/café/🌍",
		"https://é.example.test/?a=/b?c#d/e?f",
		"https://example.test/%5Bescaped%5D?q=%23first#second",
		"https://example.test/?q=\ue000",
	} {
		out, err := renderLoc(loc)
		if err != nil {
			t.Fatalf("rejected valid IRI %q: %v", loc, err)
		}
		root := parseXML(t, out)
		if got, _ := root.nodes[0].childText(sitemapNS, "loc"); got != loc {
			t.Fatalf("loc roundtrip mismatch: got %q, want %q", got, loc)
		}
	}

	badLocs := []string{
		"",
		"/relative",
		"ftp://example.com/page",
		"http\u017f://example.com/page",
		"https:///page",
		"https://:443/page",
		"https://example.test:/",
		"https://example.test:65536/",
		"https://example.test:+80/",
		"https://example.test:port/",
		"https://[2001:db8:::1]/",
		"https://[2001:db8::1]extra/",
		"https://2001:db8::1/",
		"https://[example.test]/",
		"https://example.test/a[b",
		"https://example.test/a]b",
		"https://example.test/?a[]=1",
		"https://example.test/#a#b",
		"https://example.test/%",
		"https://example.test/%zz",
		"https://example.test/a%2",
		"https://example.test/a b",
		"https://example.test/a\tb",
		"https://example.test/a\x7f",
		"https://example.test/a\u0085",
		"https://example.test/a\u00a0",
		"https://example.test/a\ufdd0",
		"https://example.test/a\U0001ffff",
		"https://example.test/\ue000",
		`https://example.test/a\b`,
		"https://example.test/a<b",
		`https://example.test/a"b`,
		"https://first@second@example.test/",
		"https://example.test/\xff",
	}
	for _, loc := range badLocs {
		if _, err := renderLoc(loc); !errors.Is(err, sitemap.ErrInvalidURL) {
			t.Fatalf("sitemap accepted bad URL %q: %v", loc, err)
		}
		if _, err := sitemap.NewIndex().Add(sitemap.NewIndexEntry(loc)).RenderXML(); !errors.Is(err, sitemap.ErrInvalidURL) {
			t.Fatalf("index accepted bad URL %q: %v", loc, err)
		}
		page := sitemap.NewURL(homeURL).WithAlternate(sitemap.NewAlternateLink("fr", loc))
		if _, err := sitemap.New().Add(page).RenderXML(); !errors.Is(err, sitemap.ErrInvalidURL) {
			t.Fatalf("alternate accepted bad URL %q: %v", loc, err)
		}
	}
}

func TestURLLengthBoundaryCountsUnicodeScalars(t *testing.T) {
	for _, short := range []string{"http://a/", "http://a.co"} {
		if _, err := renderLoc(short); !errors.Is(err, sitemap.ErrInvalidURL) {
			t.Fatalf("accepted short loc %q", short)
		}
		if _, err := sitemap.NewIndex().Add(sitemap.NewIndexEntry(short)).RenderXML(); !errors.Is(err, sitemap.ErrInvalidURL) {
			t.Fatalf("index accepted short loc %q", short)
		}
	}

	minLoc := "http://a.co/"
	if utf8.RuneCountInString(minLoc) != 12 {
		t.Fatalf("minLoc rune count = %d", utf8.RuneCountInString(minLoc))
	}
	if _, err := renderLoc(minLoc); err != nil {
		t.Fatalf("rejected 12-char loc: %v", err)
	}
	if _, err := sitemap.NewIndex().Add(sitemap.NewIndexEntry(minLoc)).RenderXML(); err != nil {
		t.Fatalf("index rejected 12-char loc: %v", err)
	}

	for _, part := range []string{"a", "é", "&"} {
		loc := homeURL + strings.Repeat(part, sitemap.MaxURLLength-len(homeURL)-1)
		if utf8.RuneCountInString(loc) != 2047 {
			t.Fatalf("expected 2047 runes, got %d", utf8.RuneCountInString(loc))
		}
		if _, err := renderLoc(loc); err != nil {
			t.Fatalf("rejected 2047-char URL with %q: %v", part, err)
		}
		loc += part
		if utf8.RuneCountInString(loc) != 2048 {
			t.Fatalf("expected 2048 runes")
		}
		if _, err := renderLoc(loc); !errors.Is(err, sitemap.ErrInvalidURL) {
			t.Fatalf("accepted 2048-char URL with %q", part)
		}
	}
}

func TestLastModXSDSubsetUnixSecondsAndTime(t *testing.T) {
	for _, date := range []string{
		"0001-01-01",
		"2000-02-29",
		"2024-02-29Z",
		"2024-02-29+14:00",
		"2024-02-29-14:00",
		"2024-02-29T00:00:00Z",
		"2024-02-29T23:59:59+14:00",
		"2024-02-29T23:59:59-14:00",
		"2024-02-29T23:59:59.0000123Z",
		"9999-12-31T23:59:59.9+00:00",
	} {
		lm, err := sitemap.ParseLastMod(date)
		if err != nil {
			t.Fatalf("rejected valid LastMod %q: %v", date, err)
		}
		if lm.String() != date || lm.IsZero() {
			t.Fatalf("LastMod roundtrip = %q, want %q", lm.String(), date)
		}
	}

	badDates := []string{
		"",
		"0001",
		"2026",
		"2024-02",
		"2024-02-29T00:00Z",
		"2024-02-29T09:30-05:00",
		"2024-02-29T23:59:59+23:59",
		"2024-02-29T23:59:59-14:01",
		"2024-02-29+14:01",
		"0000",
		"10000",
		"2024-00",
		"2024-13",
		"2024-2",
		"2024-01-00",
		"2024-04-31",
		"1900-02-29",
		"2023-02-29",
		"2024-02-29 ",
		"2024-02-29T",
		"2024T00:00Z",
		"2024-02T00:00Z",
		"2024-02-29t00:00Z",
		"2024-02-29T00:00z",
		"2024-02-29T00:00",
		"2024-02-29T24:00Z",
		"2024-02-29T00:60Z",
		"2024-02-29T00:00:60Z",
		"2024-02-29T00:00.1Z",
		"2024-02-29T00:00:01.Z",
		"2024-02-29T00:00:01.éZ",
		"2024-02-29T00:00:01+2400",
		"2024-02-29T00:00:01+24:00",
		"2024-02-29T00:00:01-00:60",
		"2024-02-29T00:00:01+00:00Z",
		"2024-02-29T00:00:01-01:00+00:00",
		"2024-02-29\xff",
	}
	for _, date := range badDates {
		if _, err := sitemap.ParseLastMod(date); !errors.Is(err, sitemap.ErrInvalidLastMod) {
			t.Fatalf("accepted bad LastMod %q: %v", date, err)
		}
	}

	if _, err := sitemap.LastModFromYMD(1900, 2, 29); !errors.Is(err, sitemap.ErrInvalidLastMod) {
		t.Fatalf("accepted 1900-02-29")
	}
	if _, err := sitemap.LastModFromYMDHMSUTC(2024, 2, 29, 0, 0, 60); !errors.Is(err, sitemap.ErrInvalidLastMod) {
		t.Fatalf("accepted leap second 60")
	}

	for _, tc := range []struct {
		secs int64
		want string
	}{
		{-62_135_596_800, "0001-01-01T00:00:00Z"},
		{-1, "1969-12-31T23:59:59Z"},
		{0, "1970-01-01T00:00:00Z"},
		{951_782_400, "2000-02-29T00:00:00Z"},
		{951_868_799, "2000-02-29T23:59:59Z"},
		{253_402_300_799, "9999-12-31T23:59:59Z"},
	} {
		lm, err := sitemap.LastModFromUnix(tc.secs)
		if err != nil {
			t.Fatalf("LastModFromUnix(%d): %v", tc.secs, err)
		}
		if lm.String() != tc.want {
			t.Fatalf("LastModFromUnix(%d) = %q, want %q", tc.secs, lm.String(), tc.want)
		}
		fromTime, err := sitemap.LastModFromTime(time.Unix(tc.secs, 500_000_000).UTC())
		if err != nil || fromTime.String() != tc.want {
			t.Fatalf("LastModFromTime(%d) = %q, %v", tc.secs, fromTime.String(), err)
		}
	}
	for _, secs := range []int64{math.MinInt64, -62_135_596_801, 253_402_300_800, 135_536_077_748_188_800, math.MaxInt64} {
		if _, err := sitemap.LastModFromUnix(secs); !errors.Is(err, sitemap.ErrInvalidLastMod) {
			t.Fatalf("accepted out-of-range Unix secs %d", secs)
		}
		if _, err := sitemap.LastModFromTime(time.Unix(secs, 0).UTC()); !errors.Is(err, sitemap.ErrInvalidLastMod) {
			t.Fatalf("LastModFromTime accepted out-of-range Unix secs %d", secs)
		}
	}

	// Zero LastMod attached to an entry fails validation.
	zero := sitemap.LastMod{}
	if _, err := sitemap.New().Add(sitemap.NewURL(homeURL).WithLastMod(zero)).RenderXML(); !errors.Is(err, sitemap.ErrInvalidLastMod) {
		t.Fatalf("expected ErrInvalidLastMod for zero LastMod on URL, got %v", err)
	}
	if _, err := sitemap.NewIndex().Add(sitemap.NewIndexEntry(homeURL).WithLastMod(zero)).RenderXML(); !errors.Is(err, sitemap.ErrInvalidLastMod) {
		t.Fatalf("expected ErrInvalidLastMod for zero LastMod on IndexEntry, got %v", err)
	}
}

func TestPriorityChangeFreqAndHreflangValidation(t *testing.T) {
	negZero := math.Copysign(0, -1)
	for _, tc := range []struct {
		val  float64
		want string
	}{
		{0.0, "0.0"},
		{negZero, "0.0"},
		{0.46, "0.5"},
		{0.5, "0.5"},
		{1.0, "1.0"},
	} {
		out, err := sitemap.New().Add(sitemap.NewURL(homeURL).WithPriority(tc.val)).RenderXML()
		if err != nil {
			t.Fatalf("priority %v: %v", tc.val, err)
		}
		if got, _ := parseXML(t, out).nodes[0].childText(sitemapNS, "priority"); got != tc.want {
			t.Fatalf("priority %v = %q, want %q", tc.val, got, tc.want)
		}
	}
	for _, bad := range []float64{-0.1, 1.1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := sitemap.New().Add(sitemap.NewURL(homeURL).WithPriority(bad)).RenderXML(); !errors.Is(err, sitemap.ErrInvalidPriority) {
			t.Fatalf("accepted bad priority %v", bad)
		}
	}

	if _, err := sitemap.New().Add(sitemap.NewURL(homeURL).WithChangeFreq(sitemap.ChangeFreq("sometimes"))).RenderXML(); !errors.Is(err, sitemap.ErrInvalidChangeFreq) {
		t.Fatalf("accepted invalid changefreq: %v", err)
	}

	renderTag := func(tag string) error {
		_, err := sitemap.New().
			Add(sitemap.NewURL(homeURL).WithAlternate(sitemap.NewAlternateLink(tag, "https://example.com/fr"))).
			RenderXML()
		return err
	}
	for _, tag := range []string{
		"en-US",
		"x-default",
		"X-DEFAULT",
		"i-klingon",
		"I-KLINGON",
		"sgn-BE-FR",
		"zh-cmn-Hans-CN",
		"de-CH-1901",
		"es-419",
		"sl-rozaj-biske-1994",
		"en-u-ca-gregory-x-test",
		"x-private-use",
	} {
		if err := renderTag(tag); err != nil {
			t.Fatalf("rejected valid hreflang %q: %v", tag, err)
		}
	}
	for _, tag := range []string{
		"",
		"en_US",
		"en-u",
		"i-foo",
		"i-\u212alingon",
		"a",
		"en--US",
		"x",
		"en-ü",
		"en-US-US",
		"en-1234-1234",
		"en-abcde-ABCDE",
		"en-u-foo-U-bar",
		"en-x",
		"en-x-toolongggg",
		"en-\xff",
	} {
		if err := renderTag(tag); !errors.Is(err, sitemap.ErrInvalidHreflang) {
			t.Fatalf("accepted invalid hreflang %q: %v", tag, err)
		}
	}
}

func TestBothDocumentsEnforceEntryLimit(t *testing.T) {
	s := sitemap.New()
	idx := sitemap.NewIndex()
	u := sitemap.NewURL(homeURL)
	e := sitemap.NewIndexEntry(homeURL)
	for range sitemap.MaxEntries {
		s.Add(u)
		idx.Add(e)
	}
	if s.Len() != 50_000 || idx.Len() != 50_000 {
		t.Fatalf("unexpected lengths: %d, %d", s.Len(), idx.Len())
	}
	if _, err := s.RenderXML(); err != nil {
		t.Fatalf("50,000 URLs should pass: %v", err)
	}
	if _, err := idx.RenderXML(); err != nil {
		t.Fatalf("50,000 index entries should pass: %v", err)
	}
	s.Add(u)
	idx.Add(e)
	if _, err := s.RenderXML(); !errors.Is(err, sitemap.ErrTooManyEntries) {
		t.Fatalf("got %v, want ErrTooManyEntries", err)
	}
	if _, err := idx.RenderXML(); !errors.Is(err, sitemap.ErrTooManyEntries) {
		t.Fatalf("got %v, want ErrTooManyEntries", err)
	}
}

func TestBothDocumentsEnforceExactByteLimit(t *testing.T) {
	escapedURL := homeURL + strings.Repeat("&", sitemap.MaxURLLength-len(homeURL)-1)

	oneSitemap, err := renderLoc(escapedURL)
	if err != nil {
		t.Fatal(err)
	}
	twoSitemap, err := sitemap.New().Add(sitemap.NewURL(escapedURL)).Add(sitemap.NewURL(escapedURL)).RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	sitemapEntry := len(twoSitemap) - len(oneSitemap)
	sitemapEnvelope := len(oneSitemap) - sitemapEntry

	oneIndex, err := sitemap.NewIndex().Add(sitemap.NewIndexEntry(escapedURL)).RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	twoIndex, err := sitemap.NewIndex().Add(sitemap.NewIndexEntry(escapedURL)).Add(sitemap.NewIndexEntry(escapedURL)).RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	indexEntry := len(twoIndex) - len(oneIndex)
	indexEnvelope := len(oneIndex) - indexEntry

	homeSitemap, err := renderLoc(homeURL)
	if err != nil {
		t.Fatal(err)
	}
	sitemapTail := len(homeSitemap) - sitemapEnvelope

	homeIndex, err := sitemap.NewIndex().Add(sitemap.NewIndexEntry(homeURL)).RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	indexTail := len(homeIndex) - indexEnvelope

	fill := func(envelope, entry, minTail int) (int, string) {
		count := (sitemap.MaxBytes - envelope - minTail) / entry
		remaining := sitemap.MaxBytes - envelope - count*entry - minTail
		tail := homeURL + strings.Repeat("&", remaining/5) + strings.Repeat("a", remaining%5)
		return count, tail
	}

	pageCount, pageTail := fill(sitemapEnvelope, sitemapEntry, sitemapTail)
	s := sitemap.New()
	for range pageCount {
		s.Add(sitemap.NewURL(escapedURL))
	}
	exactSitemap, err := s.Clone().Add(sitemap.NewURL(pageTail)).RenderXML()
	if err != nil {
		t.Fatalf("exact 50 MiB sitemap failed: %v", err)
	}
	if len(exactSitemap) != sitemap.MaxBytes {
		t.Fatalf("exact sitemap length = %d, want %d", len(exactSitemap), sitemap.MaxBytes)
	}
	s.Add(sitemap.NewURL(pageTail + "a"))
	if _, err := s.RenderXML(); !errors.Is(err, sitemap.ErrTooLarge) {
		t.Fatalf("over-limit sitemap: got %v, want ErrTooLarge", err)
	}

	entryCount, entryTail := fill(indexEnvelope, indexEntry, indexTail)
	idx := sitemap.NewIndex()
	for range entryCount {
		idx.Add(sitemap.NewIndexEntry(escapedURL))
	}
	exactIndex, err := idx.Clone().Add(sitemap.NewIndexEntry(entryTail)).RenderXML()
	if err != nil {
		t.Fatalf("exact 50 MiB index failed: %v", err)
	}
	if len(exactIndex) != sitemap.MaxBytes {
		t.Fatalf("exact index length = %d, want %d", len(exactIndex), sitemap.MaxBytes)
	}
	idx.Add(sitemap.NewIndexEntry(entryTail + "a"))
	if _, err := idx.RenderXML(); !errors.Is(err, sitemap.ErrTooLarge) {
		t.Fatalf("over-limit index: got %v, want ErrTooLarge", err)
	}
}

func TestCloneIsolatesNestedFields(t *testing.T) {
	lm1, err := sitemap.LastModFromYMD(2026, 12, 14)
	if err != nil {
		t.Fatal(err)
	}
	lm2, err := sitemap.LastModFromYMD(2026, 12, 15)
	if err != nil {
		t.Fatal(err)
	}

	orig := sitemap.New().Add(
		sitemap.NewURL(homeURL).
			WithLastMod(lm1).
			WithPriority(0.5).
			WithAlternate(sitemap.NewAlternateLink("fr", "https://example.com/fr")),
	)
	cloned := orig.Clone()
	clonedURLs := cloned.URLs()
	*clonedURLs[0].LastMod = lm2
	*clonedURLs[0].Priority = 0.9
	clonedURLs[0].Alternates[0] = sitemap.NewAlternateLink("de", "https://example.com/de")

	origXML, err := orig.RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(origXML, "<lastmod>2026-12-14</lastmod>") ||
		!strings.Contains(origXML, "<priority>0.5</priority>") ||
		!strings.Contains(origXML, `hreflang="fr"`) {
		t.Fatalf("mutating clone affected original sitemap:\n%s", origXML)
	}

	origIdx := sitemap.NewIndex().Add(sitemap.NewIndexEntry(homeURL).WithLastMod(lm1))
	clonedIdx := origIdx.Clone()
	*clonedIdx.Entries()[0].LastMod = lm2
	origIdxXML, err := origIdx.RenderXML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(origIdxXML, "<lastmod>2026-12-14</lastmod>") {
		t.Fatalf("mutating clone affected original index:\n%s", origIdxXML)
	}
}
