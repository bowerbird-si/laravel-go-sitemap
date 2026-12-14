package sitemap

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	firstUnixSecond int64 = -62_135_596_800
	lastUnixSecond  int64 = 253_402_300_799
	secondsPerDay   int64 = 86_400
	daysPerCycle    int64 = 146_097
)

// LastMod is a validated Sitemaps 0.9 XSD-compatible W3C Datetime value with a
// Gregorian year from 0001 through 9999.
//
// Construct values with [LastModFromYMD], [LastModFromYMDHMSUTC],
// [LastModFromUnix], [LastModFromTime], or [ParseLastMod]. The zero value
// reports IsZero() == true and is rejected if attached to an entry.
type LastMod struct {
	value string
}

// LastModFromYMD creates a calendar date (YYYY-MM-DD), validating month, day,
// and Gregorian leap years across years 0001..9999.
func LastModFromYMD(year, month, day int) (LastMod, error) {
	if !validDate(year, month, day) {
		return LastMod{}, ErrInvalidLastMod
	}
	return LastMod{value: fmt.Sprintf("%04d-%02d-%02d", year, month, day)}, nil
}

// LastModFromYMDHMSUTC creates a UTC date and time with second precision
// (YYYY-MM-DDThh:mm:ssZ). Hours range 0..23, minutes and seconds 0..59.
func LastModFromYMDHMSUTC(year, month, day, hour, minute, second int) (LastMod, error) {
	if !validDate(year, month, day) ||
		hour < 0 || hour > 23 ||
		minute < 0 || minute > 59 ||
		second < 0 || second > 59 {
		return LastMod{}, ErrInvalidLastMod
	}
	return LastMod{
		value: fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02dZ", year, month, day, hour, minute, second),
	}, nil
}

// LastModFromUnix converts Unix seconds into a UTC timestamp across years
// 0001..9999, including dates before 1970.
func LastModFromUnix(secs int64) (LastMod, error) {
	if secs < firstUnixSecond || secs > lastUnixSecond {
		return LastMod{}, ErrInvalidLastMod
	}

	elapsed := secs - firstUnixSecond
	days := elapsed / secondsPerDay
	year := 1 + int(days/daysPerCycle)*400
	dayOfYear := days % daysPerCycle
	for {
		var daysInYear int64 = 365
		if isLeapYear(year) {
			daysInYear = 366
		}
		if dayOfYear < daysInYear {
			break
		}
		dayOfYear -= daysInYear
		year++
	}

	month := 1
	for {
		monthDays := int64(daysInMonth(year, month))
		if dayOfYear < monthDays {
			break
		}
		dayOfYear -= monthDays
		month++
	}

	rem := elapsed % secondsPerDay
	return LastModFromYMDHMSUTC(
		year,
		month,
		int(dayOfYear)+1,
		int(rem/3600),
		int((rem%3600)/60),
		int(rem%60),
	)
}

// LastModFromTime converts a [time.Time] into a UTC [LastMod] at second
// precision, truncating sub-second components. Times outside years 0001..9999
// UTC return [ErrInvalidLastMod].
func LastModFromTime(t time.Time) (LastMod, error) {
	u := t.UTC()
	return LastModFromYMDHMSUTC(u.Year(), int(u.Month()), u.Day(), u.Hour(), u.Minute(), u.Second())
}

// ParseLastMod validates and preserves a Sitemaps 0.9 XSD-compatible W3C
// Datetime value: complete calendar dates (YYYY-MM-DD with optional Z or signed
// hh:mm offset within +/-14:00) and complete date-times with seconds
// (YYYY-MM-DDThh:mm:ss, optional .fraction, and required Z or +/-hh:mm offset
// within +/-14:00).
func ParseLastMod(value string) (LastMod, error) {
	if !utf8.ValidString(value) {
		return LastMod{}, ErrInvalidLastMod
	}
	var valid bool
	if datePart, timePart, hasT := strings.Cut(value, "T"); hasT {
		valid = parseCompleteDate(datePart) && validTimePart(timePart)
	} else {
		valid = validDateWithOptionalTZ(value)
	}
	if !valid {
		return LastMod{}, ErrInvalidLastMod
	}
	return LastMod{value: value}, nil
}

// String returns the exact serialized W3C Datetime string.
func (l LastMod) String() string {
	return l.value
}

// IsZero reports whether l is the uninitialized zero value.
func (l LastMod) IsZero() bool {
	return l.value == ""
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

func daysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(year) {
			return 29
		}
		return 28
	default:
		return 0
	}
}

func validDate(year, month, day int) bool {
	return year >= 1 && year <= 9999 && day >= 1 && day <= daysInMonth(year, month)
}

func parseCompleteDate(date string) bool {
	if len(date) != 10 || date[4] != '-' || date[7] != '-' {
		return false
	}
	year, okY := parseFixedUint(date[0:4], 4)
	month, okM := parseFixedUint(date[5:7], 2)
	day, okD := parseFixedUint(date[8:10], 2)
	return okY && okM && okD && validDate(year, month, day)
}

func validDateWithOptionalTZ(value string) bool {
	if len(value) < 10 {
		return false
	}
	if !parseCompleteDate(value[:10]) {
		return false
	}
	tz := value[10:]
	if tz == "" {
		return true
	}
	return validTimezone(tz)
}

func parseFixedUint(s string, width int) (int, bool) {
	if len(s) != width {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if !isASCIIDigit(s[i]) {
			return 0, false
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return v, true
}

func validTimePart(timePart string) bool {
	var clock, tz string
	if beforeZ, hasZ := strings.CutSuffix(timePart, "Z"); hasZ {
		clock = beforeZ
		tz = "Z"
	} else if pos := strings.LastIndexAny(timePart, "+-"); pos >= 0 {
		clock = timePart[:pos]
		tz = timePart[pos:]
	} else {
		return false
	}
	if !validTimezone(tz) || len(clock) < 8 || clock[2] != ':' || clock[5] != ':' {
		return false
	}
	hour, okH := parseFixedUint(clock[0:2], 2)
	minute, okM := parseFixedUint(clock[3:5], 2)
	if !okH || !okM || hour > 23 || minute > 59 {
		return false
	}

	seconds := clock[6:]
	whole, frac, hasDot := strings.Cut(seconds, ".")
	sec, okS := parseFixedUint(whole, 2)
	if !okS || sec > 59 {
		return false
	}
	if hasDot {
		if frac == "" {
			return false
		}
		for i := 0; i < len(frac); i++ {
			if !isASCIIDigit(frac[i]) {
				return false
			}
		}
	}
	return true
}

func validTimezone(tz string) bool {
	if tz == "Z" {
		return true
	}
	if len(tz) != 6 || (tz[0] != '+' && tz[0] != '-') || tz[3] != ':' {
		return false
	}
	h, okH := parseFixedUint(tz[1:3], 2)
	m, okM := parseFixedUint(tz[4:6], 2)
	if !okH || !okM {
		return false
	}
	return (h < 14 && m <= 59) || (h == 14 && m == 0)
}
