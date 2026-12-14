package sitemap

import (
	"strings"
	"unicode/utf8"
)

var grandfatheredLanguageTags = []string{
	"art-lojban",
	"cel-gaulish",
	"en-gb-oed",
	"i-ami",
	"i-bnn",
	"i-default",
	"i-enochian",
	"i-hak",
	"i-klingon",
	"i-lux",
	"i-mingo",
	"i-navajo",
	"i-pwn",
	"i-tao",
	"i-tay",
	"i-tsu",
	"no-bok",
	"no-nyn",
	"sgn-be-fr",
	"sgn-be-nl",
	"sgn-ch-de",
	"zh-guoyu",
	"zh-hakka",
	"zh-min",
	"zh-min-nan",
	"zh-xiang",
}

func validHreflang(tag string) bool {
	if tag == "" || !utf8.ValidString(tag) {
		return false
	}
	for _, entry := range grandfatheredLanguageTags {
		if equalFoldASCII(entry, tag) {
			return true
		}
	}

	parts := strings.Split(tag, "-")
	for _, p := range parts {
		if p == "" {
			return false
		}
	}

	if equalFoldASCII(parts[0], "x") {
		return validPrivateUse(parts[1:])
	}
	lang := parts[0]
	if len(lang) < 2 || len(lang) > 8 || !allASCIIAlpha(lang) {
		return false
	}

	i := 1
	if len(lang) <= 3 {
		for ext := 0; ext < 3 && i < len(parts) && len(parts[i]) == 3 && allASCIIAlpha(parts[i]); ext++ {
			i++
		}
	}
	if i < len(parts) && len(parts[i]) == 4 && allASCIIAlpha(parts[i]) {
		i++
	}
	if i < len(parts) && ((len(parts[i]) == 2 && allASCIIAlpha(parts[i])) || (len(parts[i]) == 3 && allASCIIDigit(parts[i]))) {
		i++
	}

	var seenVariants map[string]struct{}
	for i < len(parts) && isVariantSubtag(parts[i]) {
		lower := toASCIILowerString(parts[i])
		if seenVariants == nil {
			seenVariants = make(map[string]struct{})
		}
		if _, dup := seenVariants[lower]; dup {
			return false
		}
		seenVariants[lower] = struct{}{}
		i++
	}

	var seenSingletons map[byte]struct{}
	for i < len(parts) && len(parts[i]) == 1 && isASCIIAlnum(parts[i][0]) {
		singleton := toASCIILower(parts[i][0])
		if singleton == 'x' {
			return validPrivateUse(parts[i+1:])
		}
		if seenSingletons == nil {
			seenSingletons = make(map[byte]struct{})
		}
		if _, dup := seenSingletons[singleton]; dup {
			return false
		}
		seenSingletons[singleton] = struct{}{}
		i++
		extCount := 0
		for i < len(parts) && len(parts[i]) >= 2 && len(parts[i]) <= 8 && allASCIIAlnum(parts[i]) {
			i++
			extCount++
		}
		if extCount == 0 {
			return false
		}
	}

	return i == len(parts)
}

func isVariantSubtag(part string) bool {
	if len(part) == 4 {
		return isASCIIDigit(part[0]) && allASCIIAlnum(part)
	}
	return len(part) >= 5 && len(part) <= 8 && allASCIIAlnum(part)
}

func validPrivateUse(parts []string) bool {
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		if len(p) < 1 || len(p) > 8 || !allASCIIAlnum(p) {
			return false
		}
	}
	return true
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isASCIIAlnum(b byte) bool {
	return isASCIIAlpha(b) || isASCIIDigit(b)
}

func isASCIIHex(b byte) bool {
	return isASCIIDigit(b) || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func allASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isASCIIAlpha(s[i]) {
			return false
		}
	}
	return true
}

func allASCIIDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isASCIIDigit(s[i]) {
			return false
		}
	}
	return true
}

func allASCIIAlnum(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isASCIIAlnum(s[i]) {
			return false
		}
	}
	return true
}

func toASCIILower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func toASCIILowerString(s string) string {
	b := []byte(s)
	for i, c := range b {
		b[i] = toASCIILower(c)
	}
	return string(b)
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if toASCIILower(a[i]) != toASCIILower(b[i]) {
			return false
		}
	}
	return true
}
