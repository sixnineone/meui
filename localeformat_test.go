package meui

import (
	"testing"
	"time"
)

func TestLocaleNumberFormats(t *testing.T) {
	cases := []struct {
		loc  Locale
		v    float64
		frac int
		want string
	}{
		{LocaleEnUS, 1234567.89, 2, "1,234,567.89"},
		{LocaleEnUS, -42.5, 2, "-42.50"},
		{LocaleEnUS, 1000, 0, "1,000"},
		{LocaleDeDE, 1234567.89, 2, "1.234.567,89"},
		{LocaleFrFR, 1234.5, 2, "1 234,50"},
		{LocaleEnZA, 1234.5, 2, "1 234,50"},
		{LocaleEnIN, 12345678, 0, "1,23,45,678"},
		{LocaleJaJP, 1234567, 0, "1,234,567"},
	}
	for _, c := range cases {
		if got := c.loc.FormatNumber(c.v, c.frac); got != c.want {
			t.Errorf("%s.FormatNumber(%v,%d)=%q, want %q", c.loc.Name, c.v, c.frac, got, c.want)
		}
	}
}

func TestLocaleCurrencyAndPercent(t *testing.T) {
	if got := LocaleEnUS.FormatCurrency(1234.56); got != "$1,234.56" {
		t.Errorf("en-US currency=%q", got)
	}
	if got := LocaleDeDE.FormatCurrency(1234.56); got != "1.234,56 €" {
		t.Errorf("de-DE currency=%q", got)
	}
	if got := LocaleEnZA.FormatCurrency(99.9); got != "R 99,90" {
		t.Errorf("en-ZA currency=%q", got)
	}
	if got := LocaleEnUS.FormatPercent(0.25); got != "25%" {
		t.Errorf("percent=%q", got)
	}
	if got := (Locale{PercentSuffix: false}).FormatPercent(0.5); got != "%50" {
		t.Errorf("prefix percent=%q", got)
	}
}

func TestLocaleParseRoundTrip(t *testing.T) {
	for _, loc := range []Locale{LocaleEnUS, LocaleDeDE, LocaleFrFR, LocaleEnIN, LocaleEnZA} {
		s := loc.FormatNumber(1234567.89, 2)
		v, err := loc.ParseNumber(s)
		if err != nil {
			t.Errorf("%s parse %q: %v", loc.Name, s, err)
			continue
		}
		if v != 1234567.89 {
			t.Errorf("%s round trip %q -> %v", loc.Name, s, v)
		}
	}
	// Lenient user input.
	if v, err := LocaleEnUS.ParseNumber("$1,234.5"); err != nil || v != 1234.5 {
		t.Errorf("lenient parse: %v %v", v, err)
	}
	if v, err := LocaleDeDE.ParseNumber("1.234,56"); err != nil || v != 1234.56 {
		t.Errorf("de parse: %v %v", v, err)
	}
}

func TestLookupLocale(t *testing.T) {
	if got := LookupLocale("de-DE"); got.DecimalPoint != ',' {
		t.Errorf("de-DE decimal=%q", got.DecimalPoint)
	}
	if got := LookupLocale("EN_gb"); got.CurrencyCode != "GBP" {
		t.Errorf("EN_gb=%q", got.CurrencyCode)
	}
	if got := LookupLocale("xx-YY"); got.Name != "root" {
		t.Errorf("unknown locale=%q, want root", got.Name)
	}
	if got := LookupLocale(""); got.Name != "root" {
		t.Errorf("empty locale=%q, want root", got.Name)
	}
}

func TestLocaleDate(t *testing.T) {
	d := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	if got := LocaleEnUS.FormatDate(d); got != "12/14/2026" {
		t.Errorf("en-US date=%q", got)
	}
	if got := LocaleDeDE.FormatDate(d); got != "14.12.2026" {
		t.Errorf("de-DE date=%q", got)
	}
}
