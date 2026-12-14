package meui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Locale-aware number/currency/date formatting (TEXT-4).
//
// Pure data + functions: a Locale describes separators, grouping and
// currency placement; Format* render values through it; ParseNumber
// reads them back leniently (either separator, grouping ignored).
// Presets cover the common locales; apps construct their own for the
// rest. Nothing here depends on the OS locale database — the host
// passes platform.DeviceInfo.Locale (or its own choice) in.
// ---------------------------------------------------------------------------

// Locale describes number/currency/date conventions.
type Locale struct {
	Name          string // BCP47-ish tag ("en-US"); informational
	DecimalPoint  byte
	GroupSep      byte
	GroupSizes    []int // grouping from the right; last repeats (IN: 3,2)
	NegativeSign  string
	CurrencyCode  string // ISO code for FormatCurrency lookups
	CurrencySym   string
	CurrBefore    bool // symbol before the number ("$1,234.56" vs "1 234,56 €")
	CurrSpace     bool // space between symbol and number
	DateLayout    string
	PercentSuffix bool // "%" after (most) vs before (tr-TR style)
}

// Locale presets. Grouping follows CLDR for these locales.
var (
	LocaleRoot = Locale{
		Name: "root", DecimalPoint: '.', GroupSep: ',',
		GroupSizes: []int{3}, NegativeSign: "-",
		DateLayout: "2006-01-02",
	}
	LocaleEnUS = Locale{
		Name: "en-US", DecimalPoint: '.', GroupSep: ',',
		GroupSizes: []int{3}, NegativeSign: "-",
		CurrencyCode: "USD", CurrencySym: "$", CurrBefore: true,
		DateLayout: "01/02/2006", PercentSuffix: true,
	}
	LocaleEnGB = Locale{
		Name: "en-GB", DecimalPoint: '.', GroupSep: ',',
		GroupSizes: []int{3}, NegativeSign: "-",
		CurrencyCode: "GBP", CurrencySym: "£", CurrBefore: true,
		DateLayout: "02/01/2006", PercentSuffix: true,
	}
	LocaleEnZA = Locale{
		Name: "en-ZA", DecimalPoint: ',', GroupSep: ' ',
		GroupSizes: []int{3}, NegativeSign: "-",
		CurrencyCode: "ZAR", CurrencySym: "R", CurrBefore: true, CurrSpace: true,
		DateLayout: "2006/01/02", PercentSuffix: true,
	}
	LocaleDeDE = Locale{
		Name: "de-DE", DecimalPoint: ',', GroupSep: '.',
		GroupSizes: []int{3}, NegativeSign: "-",
		CurrencyCode: "EUR", CurrencySym: "€", CurrBefore: false, CurrSpace: true,
		DateLayout: "02.01.2006", PercentSuffix: true,
	}
	LocaleFrFR = Locale{
		Name: "fr-FR", DecimalPoint: ',', GroupSep: ' ',
		GroupSizes: []int{3}, NegativeSign: "-",
		CurrencyCode: "EUR", CurrencySym: "€", CurrBefore: false, CurrSpace: true,
		DateLayout: "02/01/2006", PercentSuffix: true,
	}
	LocaleJaJP = Locale{
		Name: "ja-JP", DecimalPoint: '.', GroupSep: ',',
		GroupSizes: []int{3}, NegativeSign: "-",
		CurrencyCode: "JPY", CurrencySym: "¥", CurrBefore: true,
		DateLayout: "2006/01/02", PercentSuffix: true,
	}
	LocaleEnIN = Locale{
		Name: "en-IN", DecimalPoint: '.', GroupSep: ',',
		GroupSizes: []int{3, 2}, NegativeSign: "-",
		CurrencyCode: "INR", CurrencySym: "₹", CurrBefore: true,
		DateLayout: "02/01/2006", PercentSuffix: true,
	}
)

// LookupLocale returns the preset for a BCP47 tag (exact, then
// language-only, then root). Case-insensitive; "_" becomes "-".
func LookupLocale(tag string) Locale {
	tag = strings.ReplaceAll(strings.TrimSpace(strings.ToLower(tag)), "_", "-")
	if tag == "" {
		return LocaleRoot
	}
	all := []Locale{LocaleEnUS, LocaleEnGB, LocaleEnZA, LocaleDeDE, LocaleFrFR, LocaleJaJP, LocaleEnIN}
	for _, l := range all {
		if strings.ToLower(l.Name) == tag {
			return l
		}
	}
	lang := strings.SplitN(tag, "-", 2)[0]
	for _, l := range all {
		if strings.HasPrefix(strings.ToLower(l.Name), lang+"-") {
			return l
		}
	}
	return LocaleRoot
}

func (l Locale) decimal() byte {
	if l.DecimalPoint == 0 {
		return '.'
	}
	return l.DecimalPoint
}

func (l Locale) groupSep() byte {
	if l.GroupSep == 0 {
		return ','
	}
	return l.GroupSep
}

// groupInt inserts grouping separators into a digit string.
func (l Locale) groupInt(digits string) string {
	sizes := l.GroupSizes
	if len(sizes) == 0 {
		sizes = []int{3}
	}
	if l.GroupSep == 0 || len(digits) <= sizes[0] {
		return digits
	}
	sep := string(l.groupSep())
	// Split from the right into chunks per sizes (last size repeats),
	// then join left-to-right.
	var chunks []string
	rest := digits
	si := 0
	for len(rest) > 0 {
		size := sizes[len(sizes)-1]
		if si < len(sizes) {
			size = sizes[si]
		}
		if size <= 0 {
			size = 3
		}
		if len(rest) <= size {
			chunks = append([]string{rest}, chunks...)
			break
		}
		cut := len(rest) - size
		chunks = append([]string{rest[cut:]}, chunks...)
		rest = rest[:cut]
		si++
	}
	return strings.Join(chunks, sep)
}

// formatFixed renders v with exactly frac digits after the decimal
// point, grouped, locale separators. frac<0 means 2 (currency-ish).
func (l Locale) formatFixed(v float64, frac int) string {
	if frac < 0 {
		frac = 2
	}
	neg := v < 0
	if neg {
		v = -v
	}
	// Round half away from zero at the displayed precision.
	pow := math.Pow(10, float64(frac))
	v = math.Round(v*pow) / pow
	s := strconv.FormatFloat(v, 'f', frac, 64)
	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i+1:]
	}
	out := l.groupInt(intPart)
	if frac > 0 {
		out += string(l.decimal()) + fracPart
	}
	if neg {
		sign := l.NegativeSign
		if sign == "" {
			sign = "-"
		}
		out = sign + out
	}
	return out
}

// FormatNumber renders v grouped with frac fraction digits
// (frac<0 defaults to 2; frac==0 rounds to integer).
func (l Locale) FormatNumber(v float64, frac int) string {
	return l.formatFixed(v, frac)
}

// FormatPercent renders a fraction (0.25) as a percentage value
// ("25%" en-US; "%25" when PercentSuffix is false).
func (l Locale) FormatPercent(fracOfOne float64) string {
	body := l.formatFixed(fracOfOne*100, 0)
	if l.PercentSuffix {
		return body + "%"
	}
	return "%" + body
}

// FormatCurrency renders v in the locale's currency with 2 fraction
// digits (JPY-style 0-frac locales still show .00 via frac<0 default;
// pass frac>=0 via FormatCurrencyFrac for those).
func (l Locale) FormatCurrency(v float64) string {
	return l.FormatCurrencyFrac(v, 2)
}

// FormatCurrencyFrac is FormatCurrency with explicit fraction digits.
func (l Locale) FormatCurrencyFrac(v float64, frac int) string {
	body := l.formatFixed(v, frac)
	sym := l.CurrencySym
	if sym == "" {
		sym = l.CurrencyCode
	}
	if sym == "" {
		return body
	}
	neg := strings.HasPrefix(body, "-")
	if neg {
		body = body[1:]
	}
	var out string
	if l.CurrBefore {
		out = sym
		if l.CurrSpace {
			out += " "
		}
		out += body
	} else {
		out = body
		if l.CurrSpace {
			out += " "
		}
		out += sym
	}
	if neg {
		sign := l.NegativeSign
		if sign == "" {
			sign = "-"
		}
		out = sign + out
	}
	return out
}

// FormatDate renders t with the locale's date layout.
func (l Locale) FormatDate(t time.Time) string {
	layout := l.DateLayout
	if layout == "" {
		layout = "2006-01-02"
	}
	return t.Format(layout)
}

// ParseNumber reads a locale-formatted (or plain) number back. It is
// lenient on purpose — user-typed input: grouping separators are
// dropped, either '.' or the locale decimal point is accepted, a
// trailing/leading currency symbol or % is tolerated.
func (l Locale) ParseNumber(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty number")
	}
	// Strip currency symbols/codes and %.
	s = strings.TrimSuffix(s, "%")
	s = strings.TrimPrefix(s, "%")
	if l.CurrencySym != "" {
		s = strings.ReplaceAll(s, l.CurrencySym, "")
	}
	if l.CurrencyCode != "" {
		s = strings.ReplaceAll(s, l.CurrencyCode, "")
	}
	s = strings.TrimSpace(s)
	// Drop grouping separators (locale group sep; space grouping too).
	sep := l.groupSep()
	s = strings.Map(func(r rune) rune {
		if r == rune(sep) || r == ' ' || r == '\u00a0' || r == '\'' {
			return -1
		}
		return r
	}, s)
	// Normalise decimal separator to '.'.
	if d := l.decimal(); d != '.' {
		s = strings.ReplaceAll(s, string(d), ".")
	}
	// If a '.' remains but the locale decimal is ',', the dot was a
	// grouping separator in de-DE style input ("1.234,56" -> after
	// replacement "1.234.56"): keep only the last dot as decimal.
	if l.decimal() == ',' {
		if i := strings.LastIndexByte(s, '.'); i >= 0 {
			head := strings.ReplaceAll(s[:i], ".", "")
			s = head + s[i:]
		}
	}
	return strconv.ParseFloat(s, 64)
}
