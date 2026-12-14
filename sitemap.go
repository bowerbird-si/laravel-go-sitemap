package sitemap

import "slices"

// Version is the version of this module.
const Version = "0.1.0"

// XMLContentType is the HTTP media type for UTF-8 sitemap XML.
const XMLContentType = "application/xml; charset=utf-8"

// MaxEntries is the maximum number of entries per sitemap or sitemap index,
// inclusive (Sitemaps 0.9 protocol limit).
const MaxEntries = 50_000

// MaxBytes is the maximum uncompressed UTF-8 XML size in bytes, inclusive
// (50 MiB, Sitemaps 0.9 protocol limit).
const MaxBytes = 52_428_800

// MaxURLLength is the exclusive URL length bound in Unicode scalar values
// before XML escaping (at most 2,047 characters).
const MaxURLLength = 2_048

// ChangeFreq represents the expected update frequency of a page.
type ChangeFreq string

const (
	// ChangeFreqAlways indicates a page that changes on every access.
	ChangeFreqAlways ChangeFreq = "always"
	// ChangeFreqHourly indicates a page that changes approximately once an hour.
	ChangeFreqHourly ChangeFreq = "hourly"
	// ChangeFreqDaily indicates a page that changes approximately once a day.
	ChangeFreqDaily ChangeFreq = "daily"
	// ChangeFreqWeekly indicates a page that changes approximately once a week.
	ChangeFreqWeekly ChangeFreq = "weekly"
	// ChangeFreqMonthly indicates a page that changes approximately once a month.
	ChangeFreqMonthly ChangeFreq = "monthly"
	// ChangeFreqYearly indicates a page that changes approximately once a year.
	ChangeFreqYearly ChangeFreq = "yearly"
	// ChangeFreqNever indicates an archived page expected to stay fixed.
	ChangeFreqNever ChangeFreq = "never"
)

// String returns the lowercase Sitemaps 0.9 keyword.
func (c ChangeFreq) String() string {
	return string(c)
}

// Valid reports whether c is one of the seven Sitemaps 0.9 changefreq keywords.
func (c ChangeFreq) Valid() bool {
	switch c {
	case ChangeFreqAlways, ChangeFreqHourly, ChangeFreqDaily,
		ChangeFreqWeekly, ChangeFreqMonthly, ChangeFreqYearly, ChangeFreqNever:
		return true
	default:
		return false
	}
}

// AlternateLink represents a localized or fallback page attached to a sitemap [URL].
type AlternateLink struct {
	// Hreflang is the RFC 5646 language tag or "x-default".
	Hreflang string
	// Href is the absolute HTTP or HTTPS target URL.
	Href string
}

// NewAlternateLink creates an [AlternateLink] with its language tag and target URL.
// Rendering validates RFC 5646 syntax (including grandfathered tags and
// "x-default") and the target URL.
func NewAlternateLink(hreflang, href string) AlternateLink {
	return AlternateLink{
		Hreflang: hreflang,
		Href:     href,
	}
}

// URL represents one page entry in a [Sitemap].
type URL struct {
	// Loc is the required absolute HTTP or HTTPS page URL.
	Loc string
	// LastMod is the optional last modification date.
	LastMod *LastMod
	// ChangeFreq is the optional update frequency. Leave empty to omit.
	ChangeFreq ChangeFreq
	// Priority is the optional relative priority in 0.0..1.0.
	Priority *float64
	// Alternates holds localized alternate links in insertion order.
	Alternates []AlternateLink
}

// NewURL creates a [URL] with Loc set and all optional fields unset.
// Rendering validates the URL.
func NewURL(loc string) URL {
	return URL{Loc: loc}
}

// WithLastMod returns a copy of the URL with LastMod set.
func (u URL) WithLastMod(lastmod LastMod) URL {
	v := lastmod
	u.LastMod = &v
	return u
}

// WithChangeFreq returns a copy of the URL with ChangeFreq set.
func (u URL) WithChangeFreq(changefreq ChangeFreq) URL {
	u.ChangeFreq = changefreq
	return u
}

// WithPriority returns a copy of the URL with Priority set.
// Rendering validates that the value is finite and in 0.0..1.0, and formats it
// to one decimal place.
func (u URL) WithPriority(priority float64) URL {
	v := priority
	u.Priority = &v
	return u
}

// WithAlternate returns a copy of the URL with alternate appended.
func (u URL) WithAlternate(alternate AlternateLink) URL {
	u.Alternates = append(slices.Clip(u.Alternates), alternate)
	return u
}

// IndexEntry represents one sitemap location in a sitemap [Index].
type IndexEntry struct {
	// Loc is the required absolute HTTP or HTTPS sitemap URL.
	Loc string
	// LastMod is the optional modification date of the linked sitemap.
	LastMod *LastMod
}

// NewIndexEntry creates an [IndexEntry] with Loc set and LastMod unset.
// Rendering validates the URL.
func NewIndexEntry(loc string) IndexEntry {
	return IndexEntry{Loc: loc}
}

// WithLastMod returns a copy of the entry with LastMod set.
func (e IndexEntry) WithLastMod(lastmod LastMod) IndexEntry {
	v := lastmod
	e.LastMod = &v
	return e
}

// Sitemap is an ordered collection of pages rendered as a Sitemaps 0.9 <urlset>.
type Sitemap struct {
	urls []URL
}

// New creates an empty [*Sitemap].
func New() *Sitemap {
	return &Sitemap{}
}

// Add appends an entry to the sitemap and returns s for chaining.
func (s *Sitemap) Add(entry URL) *Sitemap {
	s.urls = append(s.urls, entry)
	return s
}

// URLs returns a shallow copy of the outer slice of page entries in insertion
// order; nested Alternates slices and LastMod/Priority pointers remain shared
// with s. Use [Sitemap.Clone] for independent deep copies.
func (s *Sitemap) URLs() []URL {
	if s == nil {
		return nil
	}
	return slices.Clone(s.urls)
}

// Len returns the number of pages in the sitemap, including duplicates.
func (s *Sitemap) Len() int {
	if s == nil {
		return 0
	}
	return len(s.urls)
}

// IsEmpty reports whether the sitemap contains no entries.
func (s *Sitemap) IsEmpty() bool {
	return s.Len() == 0
}

// Clone returns a deep copy of the sitemap.
func (s *Sitemap) Clone() *Sitemap {
	if s == nil {
		return nil
	}
	cp := &Sitemap{}
	if s.urls != nil {
		cp.urls = make([]URL, len(s.urls))
		for i, u := range s.urls {
			uCopy := u
			if u.LastMod != nil {
				lm := *u.LastMod
				uCopy.LastMod = &lm
			}
			if u.Priority != nil {
				p := *u.Priority
				uCopy.Priority = &p
			}
			uCopy.Alternates = slices.Clone(u.Alternates)
			cp.urls[i] = uCopy
		}
	}
	return cp
}

// RenderXML validates entries and Sitemaps 0.9 limits, then returns UTF-8 XML.
//
// Callers are responsible for ensuring <loc> URLs belong to the serving host
// and directory path scope required by the Sitemaps 0.9 protocol.
func (s *Sitemap) RenderXML() (string, error) {
	if s == nil {
		return "", ErrEmptyDocument
	}
	return renderSitemap(s.urls)
}

// Index is an ordered collection of sitemap entries rendered as a Sitemaps 0.9
// <sitemapindex>.
type Index struct {
	entries []IndexEntry
}

// NewIndex creates an empty [*Index].
func NewIndex() *Index {
	return &Index{}
}

// Add appends a sitemap entry to the index and returns idx for chaining.
func (idx *Index) Add(entry IndexEntry) *Index {
	idx.entries = append(idx.entries, entry)
	return idx
}

// Entries returns a shallow copy of the outer slice of sitemap entries in
// insertion order; nested LastMod pointers remain shared with idx. Use
// [Index.Clone] for independent deep copies.
func (idx *Index) Entries() []IndexEntry {
	if idx == nil {
		return nil
	}
	return slices.Clone(idx.entries)
}

// Len returns the number of entries in the index, including duplicates.
func (idx *Index) Len() int {
	if idx == nil {
		return 0
	}
	return len(idx.entries)
}

// IsEmpty reports whether the index contains no entries.
func (idx *Index) IsEmpty() bool {
	return idx.Len() == 0
}

// Clone returns a deep copy of the sitemap index.
func (idx *Index) Clone() *Index {
	if idx == nil {
		return nil
	}
	cp := &Index{}
	if idx.entries != nil {
		cp.entries = make([]IndexEntry, len(idx.entries))
		for i, e := range idx.entries {
			eCopy := e
			if e.LastMod != nil {
				lm := *e.LastMod
				eCopy.LastMod = &lm
			}
			cp.entries[i] = eCopy
		}
	}
	return cp
}

// RenderXML validates entries and Sitemaps 0.9 limits, then returns UTF-8 XML.
func (idx *Index) RenderXML() (string, error) {
	if idx == nil {
		return "", ErrEmptyDocument
	}
	return renderIndex(idx.entries)
}
