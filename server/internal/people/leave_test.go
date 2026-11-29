package people

import (
	"testing"
	"time"
)

func TestWorkingDays(t *testing.T) {
	d := func(s string) time.Time {
		v, _ := time.Parse(time.DateOnly, s)
		return v
	}
	cases := []struct {
		start, end string
		want       int
	}{
		{"2026-12-07", "2026-12-11", 5},
		{"2026-12-07", "2026-12-14", 6},
		{"2026-12-12", "2026-12-13", 0},
		{"2026-12-11", "2026-12-11", 1},
		{"2026-12-11", "2026-12-10", 0},
	}
	for _, c := range cases {
		if got := WorkingDays(d(c.start), d(c.end)); got != c.want {
			t.Errorf("WorkingDays(%s, %s) = %d, want %d", c.start, c.end, got, c.want)
		}
	}
}
