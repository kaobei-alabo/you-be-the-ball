package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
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
		compact  bool
	}{{1, 1, false}, {14, 1, false}, {15, 2, true}, {20, 2, true}}
	for _, tt := range tests {
		cells := RosterLayout(tt.n, area)
		if len(cells) != tt.n {
			t.Fatalf("n=%d: %d cells", tt.n, len(cells))
		}
		rows := map[float64]bool{}
		for _, c := range cells {
			rows[c.Rect.Y] = true
			if c.Compact != tt.compact {
				t.Errorf("n=%d: Compact=%v want %v", tt.n, c.Compact, tt.compact)
			}
		}
		if len(rows) != tt.wantRows {
			t.Errorf("n=%d: rows=%d want %d", tt.n, len(rows), tt.wantRows)
		}
	}
}

// portraitSizes covers the art's current size and the 40×40 target.
var portraitSizes = [][2]int{{art.PortraitW, art.PortraitH}, {40, 40}}

func TestRosterLayoutGeometry(t *testing.T) {
	area := sim.Court.Roster
	for _, ps := range portraitSizes {
		for n := 1; n <= sim.MaxActors; n++ {
			cells := RosterLayoutFor(n, area, ps[0], ps[1])
			for i, c := range cells {
				p := sim.Rect{X: c.Portrait.X, Y: c.Portrait.Y, W: float64(ps[0]), H: float64(ps[1])}
				rects := map[string]sim.Rect{"cell": c.Rect, "portrait": p, "name": c.Name}
				if c.ShowTag {
					rects["tag"] = c.Tag
				}
				for name, r := range rects {
					if !inside(area, r) {
						t.Errorf("n=%d cell %d: %s %+v outside area", n, i, name, r)
					}
					if !inside(c.Rect, r) {
						t.Errorf("n=%d cell %d: %s %+v outside own cell %+v", n, i, name, r, c.Rect)
					}
				}
				if overlap(p, c.Name) {
					t.Errorf("n=%d cell %d: portrait overlaps name", n, i)
				}
				if c.ShowTag && !c.Compact && (overlap(p, c.Tag) || overlap(c.Name, c.Tag)) {
					t.Errorf("n=%d cell %d: tag overlaps", n, i)
				}
				for j := i + 1; j < n; j++ {
					if overlap(c.Rect, cells[j].Rect) {
						t.Errorf("n=%d: cells %d and %d overlap", n, i, j)
					}
				}
			}
		}
	}
}

// TestRosterTextFits uses the real 12 px glyph width: 12 px per CJK glyph,
// 6 px per ASCII character.
func TestRosterTextFits(t *testing.T) {
	names := []string{"魔塔斯", "愛麗絲", "冠軍", "美樂蒂", "安森"}
	for _, ps := range portraitSizes {
		for n := 1; n <= sim.MaxActors; n++ {
			for i, c := range RosterLayoutFor(n, sim.Court.Roster, ps[0], ps[1]) {
				name := names[i%len(names)]
				lines := NameLines(name, c)
				if len(lines) > c.NameLines {
					t.Errorf("n=%d cell %d: name %q needs %d lines, cell has %d", n, i, name, len(lines), c.NameLines)
				}
				if float64(c.NameLines)*FontPx > c.Name.H {
					t.Errorf("n=%d cell %d: %d name lines of %d px do not fit height %v", n, i, c.NameLines, FontPx, c.Name.H)
				}
				for _, l := range lines {
					if w := EstimateWidth(l, FontPx); w > c.Name.W {
						t.Errorf("n=%d cell %d: name line %q is %v px, box %v", n, i, l, w, c.Name.W)
					}
				}
				if c.ShowTag {
					if w := EstimateWidth("NPC", FontPx); w > c.Tag.W {
						t.Errorf("n=%d cell %d: tag %v px wider than box %v", n, i, w, c.Tag.W)
					}
					if c.Tag.H < FontPx {
						t.Errorf("n=%d cell %d: tag box too short", n, i)
					}
				}
			}
		}
	}
}

func TestRosterShowsTagForEveryoneInSingleRow(t *testing.T) {
	for _, c := range RosterLayout(14, sim.Court.Roster) {
		if !c.ShowTag || !c.Centered {
			t.Fatal("single-row cells show a centred tag")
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

func TestWrapLines(t *testing.T) {
	m := func(s string) float64 { return EstimateWidth(s, 12) }
	tests := []struct {
		in   string
		w    float64
		want int
	}{
		{"短", 100, 1},
		{"一二三四五六七八九十", 60, 2},
		{"一二三四五六七八九十", 59, 3},
		{"abc def ghi", 40, 3},
		{"", 50, 1},
	}
	for _, tt := range tests {
		got := WrapLines(tt.in, tt.w, m)
		if len(got) != tt.want {
			t.Errorf("WrapLines(%q,%v) = %q, want %d lines", tt.in, tt.w, got, tt.want)
		}
		for _, l := range got {
			if m(l) > tt.w+0.001 && len([]rune(l)) > 1 {
				t.Errorf("line %q too wide", l)
			}
		}
	}
}
