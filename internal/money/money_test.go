package money

import (
	"math"
	"testing"

	"github.com/Twinkle661/AgentBackpack/internal/apperr"
)

func TestParse(t *testing.T) {
	tests := []struct {
		cur, in string
		want    int64
		wantErr bool
	}{
		{"GBP", "12.30", 1230, false},
		{"GBP", "12.3", 1230, false},
		{"GBP", "5", 500, false},
		{"GBP", "-0.50", -50, false},
		{"GBP", "007.01", 701, false},
		{"GBP", " 1.00 ", 100, false},
		{"GBP", "1.001", 0, true},
		{"JPY", "1230", 1230, false},
		{"JPY", "12.5", 0, true},
		{"KWD", "1.5", 1500, false},
		{"KWD", "1.2345", 0, true},
		{"GBP", "", 0, true},
		{"GBP", "£5", 0, true},
		{"GBP", "1,000.00", 0, true},
		{"GBP", "1e3", 0, true},
		{"GBP", ".5", 0, true},
		{"GBP", "5.", 0, true},
		{"GBP", "+5", 0, true},
		{"JPY", "9223372036854775807", math.MaxInt64, false},
		{"JPY", "9223372036854775808", 0, true},
		{"GBP", "92233720368547758.08", 0, true},
	}
	for _, tt := range tests {
		got, err := Parse(tt.cur, tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("Parse(%q, %q) = %d, want error", tt.cur, tt.in, got)
			} else if apperr.KindOf(err) != apperr.Invalid {
				t.Errorf("Parse(%q, %q) error kind = %v, want invalid", tt.cur, tt.in, apperr.KindOf(err))
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("Parse(%q, %q) = %d, %v; want %d", tt.cur, tt.in, got, err, tt.want)
		}
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		cur   string
		minor int64
		want  string
	}{
		{"GBP", 1230, "12.30"},
		{"GBP", 5, "0.05"},
		{"GBP", 0, "0.00"},
		{"GBP", -50, "-0.50"},
		{"GBP", -1230, "-12.30"},
		{"JPY", 1230, "1230"},
		{"JPY", -7, "-7"},
		{"KWD", 1, "0.001"},
		{"KWD", 1500, "1.500"},
		{"JPY", math.MinInt64, "-9223372036854775808"},
	}
	for _, tt := range tests {
		if got := Format(tt.cur, tt.minor); got != tt.want {
			t.Errorf("Format(%q, %d) = %q, want %q", tt.cur, tt.minor, got, tt.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for _, cur := range []string{"GBP", "JPY", "KWD", "CLF"} {
		for _, n := range []int64{0, 1, -1, 99, 100, 12345, -98765} {
			got, err := Parse(cur, Format(cur, n))
			if err != nil || got != n {
				t.Errorf("%s round trip %d: got %d, %v", cur, n, got, err)
			}
		}
	}
}

func TestNormalizeCurrency(t *testing.T) {
	for in, want := range map[string]string{"gbp": "GBP", " JPY ": "JPY", "KwD": "KWD"} {
		if got, err := NormalizeCurrency(in); err != nil || got != want {
			t.Errorf("NormalizeCurrency(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "GB", "GBPX", "G1P", "£££"} {
		if _, err := NormalizeCurrency(in); err == nil {
			t.Errorf("NormalizeCurrency(%q) should fail", in)
		}
	}
}
