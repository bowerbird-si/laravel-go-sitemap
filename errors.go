package sitemap

import "errors"

var (
	// ErrInvalidURL indicates a location or alternate target is malformed,
	// shorter than the 12-character <loc> XSD minimum, or reaches MaxURLLength.
	ErrInvalidURL = errors.New("invalid sitemap URL")

	// ErrInvalidLastMod indicates a date or timestamp falls outside the
	// supported Sitemaps 0.9 XSD W3C Datetime formats or Gregorian year range.
	ErrInvalidLastMod = errors.New("invalid sitemap last modification date")

	// ErrInvalidHreflang indicates an alternate link's hreflang tag failed
	// RFC 5646 syntax validation.
	ErrInvalidHreflang = errors.New("invalid alternate hreflang")

	// ErrInvalidPriority indicates a priority is non-finite or outside the
	// inclusive range 0.0 through 1.0.
	ErrInvalidPriority = errors.New("sitemap priority must be finite and between 0.0 and 1.0")

	// ErrInvalidChangeFreq indicates a non-empty ChangeFreq value is not one of
	// the seven Sitemaps 0.9 keywords.
	ErrInvalidChangeFreq = errors.New("invalid sitemap changefreq")

	// ErrEmptyDocument indicates the sitemap or index contains no entries, which
	// the Sitemaps 0.9 XML schemas reject.
	ErrEmptyDocument = errors.New("sitemap must contain at least one entry")

	// ErrTooManyEntries indicates the sitemap or index exceeds MaxEntries (50,000).
	ErrTooManyEntries = errors.New("sitemap exceeds the entry limit")

	// ErrTooLarge indicates the serialized UTF-8 XML document exceeds MaxBytes
	// (52,428,800 bytes).
	ErrTooLarge = errors.New("sitemap XML exceeds the byte limit")
)
