package httpx

import (
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientAddress(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
	tests := []struct {
		name, remote, forwarded, want string
	}{
		{"direct", "203.0.113.5:1000", "", "203.0.113.5"},
		{"header from a stranger is ignored", "203.0.113.5:1000", "1.2.3.4", "203.0.113.5"},
		{"through our proxy", "10.0.0.2:1000", "203.0.113.5", "203.0.113.5"},
		{"client added a fake entry", "10.0.0.2:1000", "1.2.3.4, 203.0.113.5", "203.0.113.5"},
		{"two of our proxies", "10.0.0.2:1000", "203.0.113.5, 10.0.0.3", "203.0.113.5"},
		{"rubbish in the header", "10.0.0.2:1000", "not an address", "10.0.0.2"},
		{"IPv6", "[2001:db8::1]:1000", "", "2001:db8::1"},
	}
	for _, tc := range tests {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = tc.remote
		if tc.forwarded != "" {
			r.Header.Set("X-Forwarded-For", tc.forwarded)
		}
		if got := ClientAddress(r, trusted); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}
