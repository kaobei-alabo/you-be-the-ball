package view

import (
	"testing"

	"you-be-the-ball-cpn/internal/sim"
)

// stateWith builds a state: actor 0 is the boss, the rest employees.
func stateWith(n int, p1 sim.ActorID) sim.State {
	s := sim.State{P1: p1, Actors: make([]sim.Actor, n)}
	for i := 1; i < n; i++ {
		s.Actors[i].Zone = sim.ZoneInner
	}
	s.Actors[0] = sim.Actor{Role: sim.RoleBoss, Zone: sim.ZoneOuter}
	return s
}

func TestRosterOrder(t *testing.T) {
	// boss first, then P1, then the rest in roster order.
	got := RosterOrder(stateWith(5, 3))
	want := []sim.ActorID{0, 3, 1, 2, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("RosterOrder = %v, want %v", got, want)
		}
	}
}

func TestRosterOrderBossIsP1NoDuplicate(t *testing.T) {
	got := RosterOrder(stateWith(3, 0))
	if len(got) != 3 || got[0] != 0 {
		t.Errorf("RosterOrder = %v", got)
	}
}

func TestRosterTagAndOverlays(t *testing.T) {
	s := stateWith(4, 2)
	s.Actors[3].Zone = sim.ZoneOuter
	tests := []struct {
		id     sim.ActorID
		tag    string
		crown  bool
		collar bool
	}{
		{0, "NPC", true, false},
		{1, "NPC", false, false},
		{2, "P1", false, false},
		{3, "NPC", false, true},
	}
	for _, tt := range tests {
		if got := RosterTag(s, tt.id); got != tt.tag {
			t.Errorf("tag(%d) = %q want %q", tt.id, got, tt.tag)
		}
		crown, collar := RosterOverlays(s, tt.id)
		if crown != tt.crown || collar != tt.collar {
			t.Errorf("overlays(%d) = %v,%v want %v,%v", tt.id, crown, collar, tt.crown, tt.collar)
		}
	}
}

func inside(outer, in sim.Rect) bool {
	return in.X >= outer.X && in.Y >= outer.Y && in.Right() <= outer.Right() && in.Bottom() <= outer.Bottom()
}

func overlap(a, b sim.Rect) bool {
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

func TestRosterLayoutRows(t *testing.T) {
	area := sim.Court.Roster
	tests := []struct {
		n        int
		wantRows int
	}{{1, 1}, {14, 1}, {15, 2}, {20, 2}}
	for _, tt := range tests {
		cells := RosterLayout(tt.n, area)
		if len(cells) != tt.n {
			t.Fatalf("n=%d: %d cells", tt.n, len(cells))
		}
		rows := map[float64]bool{}
		for _, c := range cells {
			rows[c.Rect.Y] = true
		}
		if len(rows) != tt.wantRows {
			t.Errorf("n=%d: rows=%d want %d", tt.n, len(rows), tt.wantRows)
		}
	}
}

func TestRosterLayoutGeometry(t *testing.T) {
	area := sim.Court.Roster
	for n := 1; n <= sim.MaxActors; n++ {
		cells := RosterLayout(n, area)
		for i, c := range cells {
			p := sim.Rect{X: c.Portrait.X, Y: c.Portrait.Y, W: PortraitSize, H: PortraitSize}
			for name, r := range map[string]sim.Rect{"cell": c.Rect, "portrait": p, "name": c.Name, "tag": c.Tag} {
				if !inside(area, r) {
					t.Errorf("n=%d cell %d: %s %+v outside area", n, i, name, r)
				}
			}
			if !inside(c.Rect, p) || !inside(c.Rect, c.Name) || !inside(c.Rect, c.Tag) {
				t.Errorf("n=%d cell %d: contents outside own cell", n, i)
			}
			if overlap(p, c.Name) || overlap(p, c.Tag) || overlap(c.Name, c.Tag) {
				t.Errorf("n=%d cell %d: contents overlap", n, i)
			}
			for j := i + 1; j < n; j++ {
				if overlap(c.Rect, cells[j].Rect) {
					t.Errorf("n=%d: cells %d and %d overlap", n, i, j)
				}
			}
		}
	}
}

func TestRosterLayoutReadingOrder(t *testing.T) {
	cells := RosterLayout(20, sim.Court.Roster)
	if cells[0].Rect.Y >= cells[10].Rect.Y || cells[0].Rect.X != cells[10].Rect.X {
		t.Error("second row should start below the first, at the same x")
	}
	if cells[1].Rect.X <= cells[0].Rect.X {
		t.Error("cells should run left to right")
	}
}
