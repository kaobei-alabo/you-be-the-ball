package main

import (
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// TestParseDrop: -drop reads seat@when/for, the when as -shot-at reads it,
// and refuses the window's seat, a seat past the match and a bad time.
func TestParseDrop(t *testing.T) {
	cases := []struct {
		in    string
		seats int
		ok    bool
		seat  int
		phase rules.Phase
		at    time.Duration
		long  time.Duration
	}{
		{"", 2, true, 0, 0, 0, 0},
		{"1@fight+20s/12s", 2, true, 1, rules.PhaseFight, 20 * time.Second, 12 * time.Second},
		{"5@30s/1m", 6, true, 5, 0, 30 * time.Second, time.Minute},
		{"0@fight+1s/1s", 2, false, 0, 0, 0, 0},
		{"2@fight+1s/1s", 2, false, 0, 0, 0, 0},
		{"1@result/1s", 2, false, 0, 0, 0, 0},
		{"1@fight+1s", 2, false, 0, 0, 0, 0},
		{"1@later/1s", 2, false, 0, 0, 0, 0},
	}
	for _, c := range cases {
		p, err := parseDrop(c.in, c.seats)
		if (err == nil) != c.ok {
			t.Errorf("%q: error %v, want ok %v", c.in, err, c.ok)
			continue
		}
		if !c.ok || c.in == "" {
			continue
		}
		if int(p.seat) != c.seat || p.at.at != c.at || p.long != c.long || (p.at.byName && p.at.phase != c.phase) {
			t.Errorf("%q: %+v", c.in, p)
		}
	}
}
