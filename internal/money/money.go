// Package money converts between human-readable amounts and integer minor
// units. Amounts are always written in major units ("12.30" GBP, "1230"
// JPY); the number of decimal places may not exceed the currency's
// ISO 4217 exponent and missing places are padded with zeros.
package money

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
)

var (
	currencyRe = regexp.MustCompile(`^[A-Z]{3}$`)
	amountRe   = regexp.MustCompile(`^(-)?(\d+)(?:\.(\d+))?$`)
)

// exponents lists ISO 4217 currencies whose minor unit is not 2 places.
var exponents = map[string]int{
	"BIF": 0, "CLP": 0, "DJF": 0, "GNF": 0, "ISK": 0, "JPY": 0, "KMF": 0,
	"KRW": 0, "PYG": 0, "RWF": 0, "UGX": 0, "UYI": 0, "VND": 0, "VUV": 0,
	"XAF": 0, "XOF": 0, "XPF": 0,
	"BHD": 3, "IQD": 3, "JOD": 3, "KWD": 3, "LYD": 3, "OMR": 3, "TND": 3,
	"CLF": 4, "UYW": 4,
}

// NormalizeCurrency trims and upper-cases a currency code and checks
// that it is three letters.
func NormalizeCurrency(s string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(s))
	if !currencyRe.MatchString(c) {
		return "", apperr.Invalidf("currency must be a three-letter ISO 4217 code, got %q", s)
	}
	return c, nil
}

// Decimals returns the number of minor-unit digits for a currency.
func Decimals(currency string) int {
	if d, ok := exponents[currency]; ok {
		return d
	}
	return 2
}

// Parse converts a major-unit amount string to minor units.
func Parse(currency, s string) (int64, error) {
	m := amountRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, apperr.Invalidf("amount %q is not a plain decimal number (no symbols, commas or exponents)", s)
	}
	dec := Decimals(currency)
	frac := m[3]
	if len(frac) > dec {
		if dec == 0 {
			return 0, apperr.Invalidf("%s has no minor unit; use a whole number, got %q", currency, s)
		}
		return 0, apperr.Invalidf("%s allows at most %d decimal places, got %q", currency, dec, s)
	}
	frac += strings.Repeat("0", dec-len(frac))
	n, err := strconv.ParseInt(m[2]+frac, 10, 64)
	if err != nil {
		return 0, apperr.Invalidf("amount %q is out of range", s)
	}
	if m[1] == "-" {
		n = -n
	}
	return n, nil
}

// Format converts minor units to a major-unit string.
func Format(currency string, minor int64) string {
	dec := Decimals(currency)
	neg := minor < 0
	abs := uint64(minor)
	if neg {
		abs = uint64(-(minor + 1)) + 1 // safe for math.MinInt64
	}
	s := strconv.FormatUint(abs, 10)
	if dec > 0 {
		if len(s) <= dec {
			s = strings.Repeat("0", dec-len(s)+1) + s
		}
		s = s[:len(s)-dec] + "." + s[len(s)-dec:]
	}
	if neg {
		s = "-" + s
	}
	return s
}
