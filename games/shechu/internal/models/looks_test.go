package models

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// dist is how far apart two colours are (0..√3).
func dist(a, b rgb) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

// TestEveryLookIsItsOwn: the 14 社畜 are told apart from the game camera
// by hair and outfit colour first (the props come after). No two share
// both: for every pair, the hair or the top differs clearly. And no 社畜
// wears a team's colour as its top, since blue and red always mean the
// teams (6.7).
func TestEveryLookIsItsOwn(t *testing.T) {
	const apart, offTeam = 0.25, 0.25
	ls := looks()
	for a := range kit.CharID(kit.NChars) {
		la := ls[a]
		for _, tm := range []world.Team{world.TeamBlue, world.TeamRed} {
			if d := dist(la.top, teamMain[tm]); d < offTeam {
				t.Errorf("社畜 %d: its top is %.2f from team %d's colour, want at least %.2f", a, d, tm, offTeam)
			}
		}
		for b := a + 1; b < kit.NChars; b++ {
			lb := ls[b]
			if dh, dt := dist(la.hair, lb.hair), dist(la.top, lb.top); max(dh, dt) < apart {
				t.Errorf("社畜 %d and %d: hair %.2f and top %.2f apart, want one at least %.2f", a, b, dh, dt, apart)
			}
		}
	}
}

// TestEveryLookHasItsProp: each 社畜 holds what it attacks with (2.9),
// and every one of the eight of M4 is its own look, not a shared stand-in.
func TestEveryLookHasItsProp(t *testing.T) {
	ls := looks()
	seen := map[*look]kit.CharID{}
	for c := range kit.CharID(kit.NChars) {
		l := ls[c]
		if l == nil {
			t.Fatalf("社畜 %d has no look", c)
		}
		if o, ok := seen[l]; ok {
			t.Errorf("社畜 %d and %d share a look", o, c)
		}
		seen[l] = c
		r, err := buildHero(c, detailHeroPlay)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.props) == 0 {
			t.Errorf("社畜 %d holds nothing", c)
		}
	}
}

// TestCastRaisesAHand: the cast clip is a real gesture (at its peak a
// hand is up by the head, well above where it hangs) and ends at rest,
// so a 社畜 casting never snaps when the clip gives way to idle.
func TestCastRaisesAHand(t *testing.T) {
	for c := range kit.CharID(kit.NChars) {
		m, err := Build(Spec{Kind: world.KindHero, Char: c})
		if err != nil {
			t.Fatal(err)
		}
		r, err := loadRig(m.GLB)
		if err != nil {
			t.Fatal(err)
		}
		rest, err := r.pose(ClipIdle, 0)
		if err != nil {
			t.Fatal(err)
		}
		peak, err := r.pose(ClipCast, 0.55*castLength)
		if err != nil {
			t.Fatal(err)
		}
		end, err := r.pose(ClipCast, castLength)
		if err != nil {
			t.Fatal(err)
		}
		moved, back := 0.0, 0.0
		for i := range rest {
			moved = max(moved, float64(peak[i][1]-rest[i][1]))
			back = max(back, math.Abs(float64(end[i][1]-rest[i][1])))
		}
		if moved < 0.45 {
			t.Errorf("社畜 %d: the cast lifts no vertex more than %.2f units, want a hand raised 0.45", c, moved)
		}
		if back > 0.01 {
			t.Errorf("社畜 %d: the cast ends %.3f units from the rest pose", c, back)
		}
	}
}

// TestDecoyIsAStandee: the 董事長立牌 is a flat board as tall as a 社畜,
// standing on a strut whose foot is on the ground behind it, inside the
// decoy's foot like every unit (TestPoseFitsFoot checks that).
func TestDecoyIsAStandee(t *testing.T) {
	m, err := Build(Spec{Kind: world.KindDecoy, Team: world.TeamBlue})
	if err != nil {
		t.Fatal(err)
	}
	if m.Height < float32(heights[world.KindHero])*(1-heightSlack) {
		t.Errorf("decoy is %.2f tall, a 社畜 is %.2f", m.Height, heights[world.KindHero])
	}
	vs, err := Pose(m, ClipIdle, 0)
	if err != nil {
		t.Fatal(err)
	}
	front, back, strutFoot := math.Inf(-1), math.Inf(1), false
	for _, v := range vs {
		x, y, z := float64(v[0]), float64(v[1]), float64(v[2])
		if y > 1.05 { // above the strut's top: only the board
			front, back = max(front, z), min(back, z)
		}
		if y < 0.02 && z < decoyStrut+0.03 && math.Abs(x) < 0.1 {
			strutFoot = true
		}
	}
	if d := front - back; d > 0.06 {
		t.Errorf("the board is %.3f units deep, want a flat card at most 0.06", d)
	}
	if !strutFoot {
		t.Error("no strut stands on the ground behind the board")
	}
}
