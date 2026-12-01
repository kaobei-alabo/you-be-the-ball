package sim

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestDefaultLayoutThirds(t *testing.T) {
	l := DefaultLayout()
	if !near(l.Third*3, l.Inner.W) {
		t.Fatalf("thirds %v do not span inner width %v", l.Third, l.Inner.W)
	}
	for i, g := range l.Gaps {
		if !near(g.X, l.Inner.X+l.Third) || !near(g.W, l.Third) {
			t.Errorf("gap %d = %+v, want the middle third", i, g)
		}
	}
	if l.Inner.Y < l.HUD.Bottom() || l.Inner.Bottom() > l.Roster.Y {
		t.Errorf("inner %+v overlaps HUD or roster", l.Inner)
	}
}

func TestClassifyExit(t *testing.T) {
	l := DefaultLayout()
	in := l.Inner
	tests := []struct {
		name     string
		p        Vec
		wantSide Side
		wantOut  bool
	}{
		{"left end line", Vec{in.X, in.Center().Y}, SideLeft, false},
		{"right end line", Vec{in.Right(), in.Center().Y}, SideRight, false},
		{"top edge, left third", Vec{in.X + l.Third/2, in.Y}, SideLeft, false},
		{"bottom edge, right third", Vec{in.Right() - l.Third/2, in.Bottom()}, SideRight, false},
		{"top edge, middle gap", Vec{in.Center().X, in.Y}, 0, true},
		{"bottom edge, middle gap", Vec{in.Center().X, in.Bottom()}, 0, true},
		{"top-left corner", Vec{in.X, in.Y}, SideLeft, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			side, out := l.ClassifyExit(tt.p)
			if out != tt.wantOut || (!out && side != tt.wantSide) {
				t.Errorf("ClassifyExit(%v) = (%v, %v), want (%v, %v)", tt.p, side, out, tt.wantSide, tt.wantOut)
			}
		})
	}
}

func TestPathWalkAndNormals(t *testing.T) {
	l := DefaultLayout()
	for _, side := range []Side{SideLeft, SideRight} {
		p := l.Out[side].Path
		if got := p.At(0); got != p.Points[0] {
			t.Errorf("side %d At(0) = %v, want %v", side, got, p.Points[0])
		}
		if got := p.At(p.Len()); got != p.Points[3] {
			t.Errorf("side %d At(Len) = %v, want %v", side, got, p.Points[3])
		}
		// Every normal must point from the path into the inner rectangle.
		for s := 0.0; s <= p.Len(); s += 5 {
			probe := p.At(s).Add(p.Normal(s).Scale(bandW))
			if !l.Inner.Contains(probe) {
				t.Errorf("side %d s=%.0f: normal %v does not point inward", side, s, p.Normal(s))
			}
		}
		// Nearest inverts At.
		for _, s := range []float64{0, 17, p.Len() / 2, p.Len() - 3} {
			if got := p.Nearest(p.At(s)); !near(got, s) {
				t.Errorf("side %d Nearest(At(%v)) = %v", side, s, got)
			}
		}
	}
}

func TestDirFromInput(t *testing.T) {
	tests := []struct {
		in   Input
		want Dir8
		ok   bool
	}{
		{Input{}, 0, false},
		{Input{Left: true, Right: true}, 0, false},
		{Input{Down: true}, DirDown, true},
		{Input{Up: true, Right: true}, DirUpRight, true},
		{Input{Down: true, Left: true}, DirDownLeft, true},
	}
	for _, tt := range tests {
		got, ok := DirFromInput(tt.in)
		if ok != tt.ok || (ok && got != tt.want) {
			t.Errorf("DirFromInput(%+v) = (%v, %v), want (%v, %v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
	if v := DirUpLeft.Vec(); !near(v.Len(), 1) {
		t.Errorf("diagonal not unit length: %v", v)
	}
}
