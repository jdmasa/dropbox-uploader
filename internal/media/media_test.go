package media

import "testing"

func TestLimitRange(t *testing.T) {
	const mb = 1 << 20
	const big = 10 << 30 // a 10 GB video
	for _, c := range []struct {
		in   string
		size int64
		want string
		ok   bool
	}{
		{"", 5 * mb, "", false},                       // small file without Range: whole file
		{"", big, "bytes=0-8388607", true},            // big file without Range: first piece
		{"bytes=0-", big, "bytes=0-8388607", true},    // what <video> asks for
		{"bytes=0-", 3 * mb, "bytes=0-3145727", true}, // already small: same range
		{"bytes=100-199", big, "bytes=100-199", true}, // bounded range untouched
		{"bytes=9000000000-", big, "bytes=9000000000-9008388607", true},
		{"bytes=-500", big, "bytes=10737417740-10737418239", true}, // tail
		{"bytes=-99999999999", 3 * mb, "bytes=0-3145727", true},
		{"bytes=0-10,20-30", big, "bytes=0-10", true},
		{"bytes=" + "99999999999-", big, "", false}, // past the end: ServeContent answers 416
		{"items=0-", big, "", false},
	} {
		got, ok := limitRange(c.in, c.size)
		if got != c.want || ok != c.ok {
			t.Errorf("limitRange(%q, %d) = %q, %v; want %q, %v", c.in, c.size, got, ok, c.want, c.ok)
		}
	}
}
