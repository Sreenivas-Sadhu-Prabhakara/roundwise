package domain

import (
	"errors"
	"testing"
)

func TestParseMicros_Accepts(t *testing.T) {
	tests := []struct {
		in   string
		want Micros
	}{
		{"0", 0},
		{"1", 1_000_000},
		{"1.5", 1_500_000},
		{"1.50", 1_500_000},
		{"0.01", 10_000},
		{"0.0001", 100},
		{"0.000001", 1},
		{"-0.01", -10_000},
		{"+2.25", 2_250_000},
		{"  3.5  ", 3_500_000},
		{".5", 500_000},
		{"5.", 5_000_000},
		{"0.0825", 82_500},
		{"19.99", 19_990_000},
		{"000012.340000", 12_340_000},
	}
	for _, tc := range tests {
		got, err := ParseMicros(tc.in)
		if err != nil {
			t.Errorf("ParseMicros(%q) = error %v, want %d", tc.in, err, tc.want)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseMicros(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestParseMicros_Rejects(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"spaces only", "   "},
		{"a sign with nothing after it", "-"},
		{"two points", "1.2.3"},
		{"a point with no digits", "."},
		{"a thousands separator", "1,000.00"},
		{"a currency symbol", "$1.00"},
		{"an exponent", "1e3"},
		{"a space inside the number", "1 000"},
		{"letters", "twelve"},
		{"a trailing letter", "1.00x"},
		{"too many digits", "1234567890123456"},
	}
	for _, tc := range tests {
		if got, err := ParseMicros(tc.in); err == nil {
			t.Errorf("%s: ParseMicros(%q) = %d, want an error", tc.name, tc.in, got)
		}
	}
}

// A figure with more places than a micro carries is refused with its own error,
// because the reader turns that into its own rule code. A program about rounding
// that quietly rounded its input would be answering a question about itself.
func TestParseMicros_TooManyPlacesIsItsOwnError(t *testing.T) {
	_, err := ParseMicros("1.2345678")
	if err == nil {
		t.Fatal("seven decimal places was accepted")
	}
	if !errors.Is(err, ErrTooManyPlaces) {
		t.Fatalf("error is %v, want it to wrap ErrTooManyPlaces", err)
	}
	if !isTooManyPlaces(err) {
		t.Fatal("the reader would not recognise this as a too-many-places error")
	}
	// Six places is the boundary and is accepted.
	if _, err := ParseMicros("1.234567"); err != nil {
		t.Fatalf("six decimal places was refused: %v", err)
	}
}

func TestMicrosFormat(t *testing.T) {
	tests := []struct {
		in     Micros
		str    string
		plain  string
		places int
	}{
		{0, "0.00", "0", 0},
		{1_000_000, "1.00", "1", 0},
		{1_500_000, "1.50", "1.5", 1},
		{10_000, "0.01", "0.01", 2},
		{100_000, "0.10", "0.1", 1},
		{100, "0.0001", "0.0001", 4},
		{1, "0.000001", "0.000001", 6},
		{-10_000, "-0.01", "-0.01", 2},
		{1_234_560, "1.23456", "1.23456", 5},
		{-1_500_000, "-1.50", "-1.5", 1},
	}
	for _, tc := range tests {
		if got := tc.in.String(); got != tc.str {
			t.Errorf("Micros(%d).String() = %q, want %q", tc.in, got, tc.str)
		}
		if got := tc.in.Plain(); got != tc.plain {
			t.Errorf("Micros(%d).Plain() = %q, want %q", tc.in, got, tc.plain)
		}
		if got := tc.in.Places(); got != tc.places {
			t.Errorf("Micros(%d).Places() = %d, want %d", tc.in, got, tc.places)
		}
	}
}

// Round-tripping matters because the quantum values in the catalogue are read as
// text and printed back as text, and the two have to agree or a report names a
// quantum the catalogue does not carry.
func TestMicrosRoundTrip(t *testing.T) {
	for _, s := range []string{"0.0001", "0.001", "0.01", "0.1", "1"} {
		m, err := ParseMicros(s)
		if err != nil {
			t.Fatalf("ParseMicros(%q): %v", s, err)
		}
		if got := m.Plain(); got != s {
			t.Errorf("%q parsed and printed back as %q", s, got)
		}
	}
}
