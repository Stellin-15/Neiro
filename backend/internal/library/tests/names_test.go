package tests

import (
	"slices"
	"testing"

	"github.com/Stellin-15/Neiro/backend/internal/library"
)

func TestNameKey(t *testing.T) {
	for in, want := range map[string]string{
		"Beyoncé": "beyonce", "  The   Weeknd ": "the weeknd", "SIGUR RÓS": "sigur ros", "米津玄師": "米津玄師",
	} {
		if got := library.NameKey(in); got != want {
			t.Errorf("%q: got %q", in, got)
		}
	}
}

func TestSplitArtists(t *testing.T) {
	tests := []struct {
		in, main string
		featured []string
	}{
		{"Adele", "Adele", nil},
		{"Simon & Garfunkel", "Simon & Garfunkel", nil},
		{"A feat. B", "A", []string{"B"}},
		{"A (ft. B, C)", "A", []string{"B", "C"}},
		{"A Featuring B", "A", []string{"B"}},
		{"Daft Punk", "Daft Punk", nil},
	}
	for _, tc := range tests {
		main, featured := library.SplitArtists(tc.in)
		if main != tc.main || !slices.Equal(featured, tc.featured) {
			t.Errorf("%q: got %q %q", tc.in, main, featured)
		}
	}
}
