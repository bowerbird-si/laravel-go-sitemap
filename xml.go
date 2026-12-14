package sitemap

import (
	"math"
	"strconv"
	"strings"
)

const (
	xmlDeclaration   = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
	sitemapNamespace = ` xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"`
	xhtmlNamespace   = ` xmlns:xhtml="http://www.w3.org/1999/xhtml"`
)

func renderSitemap(urls []URL) (string, error) {
	w, err := newBoundedXML(len(urls))
	if err != nil {
		return "", err
	}
	if err := w.write("<urlset"); err != nil {
		return "", err
	}
	if err := w.write(sitemapNamespace); err != nil {
		return "", err
	}
	hasAlternates := false
	for _, u := range urls {
		if len(u.Alternates) > 0 {
			hasAlternates = true
			break
		}
	}
	if hasAlternates {
		if err := w.write(xhtmlNamespace); err != nil {
			return "", err
		}
	}
	if err := w.write(">\n"); err != nil {
		return "", err
	}

	for _, u := range urls {
		if err := w.write("  <url>\n"); err != nil {
			return "", err
		}
		if err := validateLoc(u.Loc); err != nil {
			return "", err
		}
		if err := w.element("loc", u.Loc); err != nil {
			return "", err
		}
		if u.LastMod != nil {
			if u.LastMod.IsZero() {
				return "", ErrInvalidLastMod
			}
			if err := w.element("lastmod", u.LastMod.String()); err != nil {
				return "", err
			}
		}
		if u.ChangeFreq != "" {
			if !u.ChangeFreq.Valid() {
				return "", ErrInvalidChangeFreq
			}
			if err := w.element("changefreq", u.ChangeFreq.String()); err != nil {
				return "", err
			}
		}
		if u.Priority != nil {
			p := *u.Priority
			if math.IsNaN(p) || math.IsInf(p, 0) || p < 0.0 || p > 1.0 {
				return "", ErrInvalidPriority
			}
			if err := w.element("priority", strconv.FormatFloat(math.Abs(p), 'f', 1, 64)); err != nil {
				return "", err
			}
		}
		for _, alt := range u.Alternates {
			if !validHreflang(alt.Hreflang) {
				return "", ErrInvalidHreflang
			}
			if err := validateIRI(alt.Href); err != nil {
				return "", err
			}
			if err := w.write(`    <xhtml:link rel="alternate" hreflang="`); err != nil {
				return "", err
			}
			if err := w.escape(alt.Hreflang); err != nil {
				return "", err
			}
			if err := w.write(`" href="`); err != nil {
				return "", err
			}
			if err := w.escape(alt.Href); err != nil {
				return "", err
			}
			if err := w.write("\"/>\n"); err != nil {
				return "", err
			}
		}
		if err := w.write("  </url>\n"); err != nil {
			return "", err
		}
	}

	if err := w.write("</urlset>\n"); err != nil {
		return "", err
	}
	return w.b.String(), nil
}

func renderIndex(entries []IndexEntry) (string, error) {
	w, err := newBoundedXML(len(entries))
	if err != nil {
		return "", err
	}
	if err := w.write("<sitemapindex"); err != nil {
		return "", err
	}
	if err := w.write(sitemapNamespace); err != nil {
		return "", err
	}
	if err := w.write(">\n"); err != nil {
		return "", err
	}

	for _, entry := range entries {
		if err := w.write("  <sitemap>\n"); err != nil {
			return "", err
		}
		if err := validateLoc(entry.Loc); err != nil {
			return "", err
		}
		if err := w.element("loc", entry.Loc); err != nil {
			return "", err
		}
		if entry.LastMod != nil {
			if entry.LastMod.IsZero() {
				return "", ErrInvalidLastMod
			}
			if err := w.element("lastmod", entry.LastMod.String()); err != nil {
				return "", err
			}
		}
		if err := w.write("  </sitemap>\n"); err != nil {
			return "", err
		}
	}

	if err := w.write("</sitemapindex>\n"); err != nil {
		return "", err
	}
	return w.b.String(), nil
}

type boundedXML struct {
	b strings.Builder
}

func newBoundedXML(entries int) (*boundedXML, error) {
	if entries == 0 {
		return nil, ErrEmptyDocument
	}
	if entries > MaxEntries {
		return nil, ErrTooManyEntries
	}
	w := &boundedXML{}
	w.b.WriteString(xmlDeclaration)
	return w, nil
}

func (w *boundedXML) write(value string) error {
	if len(value) > MaxBytes-w.b.Len() {
		return ErrTooLarge
	}
	w.b.WriteString(value)
	return nil
}

func (w *boundedXML) element(name, value string) error {
	if err := w.write("    <"); err != nil {
		return err
	}
	if err := w.write(name); err != nil {
		return err
	}
	if err := w.write(">"); err != nil {
		return err
	}
	if err := w.escape(value); err != nil {
		return err
	}
	if err := w.write("</"); err != nil {
		return err
	}
	if err := w.write(name); err != nil {
		return err
	}
	return w.write(">\n")
}

func (w *boundedXML) escape(value string) error {
	start := 0
	for i := 0; i < len(value); i++ {
		var entity string
		switch value[i] {
		case '&':
			entity = "&amp;"
		case '<':
			entity = "&lt;"
		case '>':
			entity = "&gt;"
		case '"':
			entity = "&quot;"
		case '\'':
			entity = "&apos;"
		default:
			continue
		}
		if err := w.write(value[start:i]); err != nil {
			return err
		}
		if err := w.write(entity); err != nil {
			return err
		}
		start = i + 1
	}
	return w.write(value[start:])
}
