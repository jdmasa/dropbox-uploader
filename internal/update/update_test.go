package update

import "testing"

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"v1.2.3", "1.2.2", true},
		{"1.10.0", "1.9.9", true},
		{"v2.0.0", "1.99.99", true},
		{"1.2.3", "1.2.3", false},
		{"1.2.2", "1.2.3", false},
		{"v1.3.0-beta", "1.2.0", false}, // not a plain release
		{"1.2", "1.1.0", false},
		{"1.2.3", "dev", false},
		{"1.2.3", "0.0.0", false}, // unversioned build
		{"", "1.0.0", false},
	}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
