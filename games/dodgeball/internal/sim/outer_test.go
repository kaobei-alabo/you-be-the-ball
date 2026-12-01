package sim

import "testing"

func TestOuterIntentOnTopStrip(t *testing.T) {
	// Left outfield, middle of the top strip: path runs right→left, normal down.
	p := Court.Out[SideLeft].Path
	s := p.Len() * 0.15 // well inside segment 0, away from the corner
	if p.InCorner(s) {
		t.Fatalf("test point s=%.1f is in a corner", s)
	}
	tests := []struct {
		name       string
		in         Input
		wantMove   int
		wantFacing Dir8
	}{
		{"idle faces straight in", Input{}, 0, DirDown},
		{"left walks toward corner, aims down-left", Input{Left: true}, 1, DirDownLeft},
		{"right walks back, aims down-right", Input{Right: true}, -1, DirDownRight},
		{"down only changes nothing", Input{Down: true}, 0, DirDown},
		{"up (outward) is ignored", Input{Up: true}, 0, DirDown},
		{"left+right cancel", Input{Left: true, Right: true}, 0, DirDown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			move, facing := OuterIntent(SideLeft, s, tt.in)
			if move != tt.wantMove || facing != tt.wantFacing {
				t.Errorf("got (%d, %v), want (%d, %v)", move, facing, tt.wantMove, tt.wantFacing)
			}
		})
	}
}

func TestOuterIntentRoundsCorner(t *testing.T) {
	// At the left outfield's top-left vertex, both ← (old segment) and ↓ (new
	// segment) continue forward.
	p := Court.Out[SideLeft].Path
	corner := p.Nearest(p.Points[1])
	for _, in := range []Input{{Left: true}, {Down: true}} {
		if move, _ := OuterIntent(SideLeft, corner, in); move != 1 {
			t.Errorf("input %+v at corner: move = %d, want 1", in, move)
		}
	}
	for _, in := range []Input{{Right: true}, {Up: true}} {
		if move, _ := OuterIntent(SideLeft, corner, in); move != -1 {
			t.Errorf("input %+v at corner: move = %d, want -1", in, move)
		}
	}
}

func TestOuterIntentAlwaysAimsIntoCourt(t *testing.T) {
	inputs := []Input{{}, {Left: true}, {Right: true}, {Up: true}, {Down: true},
		{Up: true, Left: true}, {Down: true, Right: true}}
	for _, side := range []Side{SideLeft, SideRight} {
		p := Court.Out[side].Path
		for s := 0.0; s <= p.Len(); s += 2 {
			for _, in := range inputs {
				_, f := OuterIntent(side, s, in)
				if !Court.Inner.RayHits(p.At(s), f.Vec()) {
					t.Fatalf("side %d s=%.0f input %+v: facing %v misses the court", side, s, in, f)
				}
			}
		}
	}
}

func TestRayHits(t *testing.T) {
	r := Rect{10, 10, 10, 10}
	tests := []struct {
		name string
		o, d Vec
		want bool
	}{
		{"straight in", Vec{0, 15}, Vec{1, 0}, true},
		{"pointing away", Vec{0, 15}, Vec{-1, 0}, false},
		{"parallel outside", Vec{0, 5}, Vec{1, 0}, false},
		{"diagonal in", Vec{0, 0}, Vec{1, 1}.Norm(), true},
		{"from inside", Vec{15, 15}, Vec{0, -1}, true},
	}
	for _, tt := range tests {
		if got := r.RayHits(tt.o, tt.d); got != tt.want {
			t.Errorf("%s: RayHits = %v, want %v", tt.name, got, tt.want)
		}
	}
}
