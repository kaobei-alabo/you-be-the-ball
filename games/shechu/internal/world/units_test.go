package world

import "testing"

func TestMirrorIsAnInvolution(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    Pt
	}{
		{"origin", Pt{}},
		{"respawn", respawns[0]},
		{"fraction", PX(100.5, 7.25)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.Mirror().Mirror(); got != tc.p {
				t.Errorf("Mirror twice = %v, want %v", got, tc.p)
			}
		})
	}
	if respawns[0].Mirror() != respawns[1] {
		t.Errorf("the respawns are not twins: %v, %v", respawns[0], respawns[1])
	}
}

func TestUnitsRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		px, py float64
		x, z   float64
	}{
		{0, 0, -40, -22.5},
		{1280, 720, 0, 0},
		{2560, 1440, 40, 22.5},
	} {
		p := PX(tc.px, tc.py)
		x, z := ToUnits(p)
		if x != tc.x || z != tc.z {
			t.Errorf("ToUnits(%v,%v) = %v,%v, want %v,%v", tc.px, tc.py, x, z, tc.x, tc.z)
		}
		if q := FromUnits(x, z); q != p {
			t.Errorf("FromUnits(ToUnits(%v)) = %v", p, q)
		}
	}
}

func TestFeetAreTheTable(t *testing.T) {
	for _, tc := range []struct {
		k      BodyKind
		hw, hh int32
	}{
		{KindHero, 12 * Sub, 12 * Sub},
		{KindNote, 8 * Sub, 8 * Sub},
		{KindBoard, 20 * Sub, 12 * Sub},
		{KindCopier, 20 * Sub, 16 * Sub},
		{KindClock, 16 * Sub, 12 * Sub},
	} {
		if f := FootOf(tc.k); f.HW != tc.hw || f.HH != tc.hh {
			t.Errorf("FootOf(%d) = %+v, want %d x %d", tc.k, f, tc.hw, tc.hh)
		}
	}
}
