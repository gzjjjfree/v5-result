//go:build go1.23
// +build go1.23

package tls

import "testing"

func TestWithDefaultPort(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"1.2.3.4", "1.2.3.4:443"},
		{"1.2.3.4:443", "1.2.3.4:443"},
		{"[2001:db8::1]", "[2001:db8::1]:443"},
		{"[2001:db8::1]:443", "[2001:db8::1]:443"},
		{"2001:db8::1", "[2001:db8::1]:443"},
		{"example.com", "example.com:443"},
		{"example.com:443", "example.com:443"},
	}
	for _, c := range cases {
		if got := withDefaultPort(c.in); got != c.want {
			t.Errorf("withDefaultPort(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
