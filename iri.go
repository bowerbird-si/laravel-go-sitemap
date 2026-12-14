package sitemap

import (
	"net/netip"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const minLocLength = 12

func validateLoc(value string) error {
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) < minLocLength {
		return ErrInvalidURL
	}
	return validateIRI(value)
}

func validateIRI(value string) error {
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) >= MaxURLLength || !isValidIRI(value) {
		return ErrInvalidURL
	}
	return nil
}

func isValidIRI(value string) bool {
	scheme, rest, ok := strings.Cut(value, "://")
	if !ok {
		return false
	}
	if !equalFoldASCII(scheme, "https") && !equalFoldASCII(scheme, "http") {
		return false
	}

	splitAt := strings.IndexAny(rest, "/?#")
	var authority, tail string
	if splitAt < 0 {
		authority = rest
	} else {
		authority = rest[:splitAt]
		tail = rest[splitAt:]
	}
	if !validAuthority(authority) {
		return false
	}

	pathQuery, fragment := splitComponent(tail, '#')
	path, query := splitComponent(pathQuery, '?')
	return validIRIChars(path, ":@/", false) &&
		validIRIChars(query, ":@/?", true) &&
		validIRIChars(fragment, ":@/?", false)
}

func splitComponent(value string, delim byte) (string, string) {
	if before, after, ok := strings.Cut(value, string(delim)); ok {
		return before, after
	}
	return value, ""
}

func validAuthority(authority string) bool {
	hostPort := authority
	if userInfo, afterAt, hasAt := strings.Cut(authority, "@"); hasAt {
		if !validIRIChars(userInfo, ":", false) {
			return false
		}
		hostPort = afterAt
	}

	if ipLiteral, isBracketed := strings.CutPrefix(hostPort, "["); isBracketed {
		addr, portPart, ok := strings.Cut(ipLiteral, "]")
		if !ok {
			return false
		}
		ip, err := netip.ParseAddr(addr)
		if err != nil || !ip.Is6() || ip.Zone() != "" {
			return false
		}
		if portPart == "" {
			return true
		}
		port, hasColon := strings.CutPrefix(portPart, ":")
		return hasColon && validPort(port)
	}

	host, port, hasColon := strings.Cut(hostPort, ":")
	if host == "" || !validIRIChars(host, "", false) {
		return false
	}
	if hasColon {
		return validPort(port)
	}
	return true
}

func validPort(port string) bool {
	if port == "" {
		return false
	}
	for i := 0; i < len(port); i++ {
		if !isASCIIDigit(port[i]) {
			return false
		}
	}
	_, err := strconv.ParseUint(port, 10, 16)
	return err == nil
}

func validIRIChars(value, delimiters string, allowPrivateUse bool) bool {
	for i := 0; i < len(value); {
		if value[i] == '%' {
			if i+2 >= len(value) || !isASCIIHex(value[i+1]) || !isASCIIHex(value[i+2]) {
				return false
			}
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(value[i:])
		if r == utf8.RuneError && size == 1 {
			return false
		}
		i += size
		if r < 0x80 {
			b := byte(r)
			if isASCIIAlnum(b) || strings.IndexByte("-._~!$&'()*+,;=", b) >= 0 || strings.IndexByte(delimiters, b) >= 0 {
				continue
			}
			return false
		}
		if universalChar(r) || (allowPrivateUse && privateUseChar(r)) {
			continue
		}
		return false
	}
	return true
}

func universalChar(r rune) bool {
	if r < 0x80 || unicode.IsSpace(r) {
		return false
	}
	if (r >= 0xA0 && r <= 0xD7FF) ||
		(r >= 0xF900 && r <= 0xFDCF) ||
		(r >= 0xFDF0 && r <= 0xFFEF) ||
		(r >= 0xE1000 && r <= 0xEFFFD) {
		return true
	}
	return r >= 0x10000 && r <= 0xDFFFD && (r&0xFFFF) <= 0xFFFD
}

func privateUseChar(r rune) bool {
	return (r >= 0xE000 && r <= 0xF8FF) ||
		(r >= 0xF0000 && r <= 0xFFFFD) ||
		(r >= 0x100000 && r <= 0x10FFFD)
}
