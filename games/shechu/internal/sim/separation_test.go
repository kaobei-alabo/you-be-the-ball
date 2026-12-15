package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestUnitsPassEachOther: units never block each other (design.md, soft
// separation only). Two 社畜 walking at each other at 宵夜圓環, allies or
// enemies, fast into slow, on one line or a little apart, pass within 3 s,
// and neither is ever carried backwards against its keys; a 社畜 walked
// into while standing is moved no farther than the feet overlap. At the
// M1 push of 2 px a tick an enemy pair stood locked nose to nose and a
// 業務 shoved his slower ally 總務 backwards.
func TestUnitsPassEachOther(t *testing.T) {
	footW := 2 * float64(world.FootOf(world.KindHero).HW) / world.Sub
	for _, c := range []struct {
		name  string
		picks []kit.CharID
		a, b  int     // the seats: a starts west and walks east; b east
		bWalk bool    // b walks west (else it stands)
		dy    float64 // b's start this far south of a's
	}{
		{"enemies head-on", []kit.CharID{kit.CharSales, kit.CharEngineer}, 0, 1, true, 0},
		{"enemies 12 px apart", []kit.CharID{kit.CharSales, kit.CharEngineer}, 0, 1, true, 12},
		{"fast ally into slow ally", []kit.CharID{kit.CharSales, kit.CharEngineer, kit.CharGeneral, kit.CharIntern}, 0, 2, true, 0},
		{"slowest into fastest", []kit.CharID{kit.CharManager, kit.CharIntern}, 0, 1, true, 3},
		{"into a standing enemy", []kit.CharID{kit.CharSales, kit.CharEngineer}, 0, 1, false, 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := fightT(t, 0, c.picks...)
			put(t, s, c.a, px(centre, -40, 0))
			put(t, s, c.b, px(centre, 40, c.dy))
			var in [6]Keys
			in[c.a] = KeyRight
			if c.bWalk {
				in[c.b] = KeyLeft
			}
			b0 := s.Heroes[c.b].Body.Pos()
			passed := false
			for tick := 0; tick < 3*TPS && !passed; tick++ {
				ax, bx := s.Heroes[c.a].Body.Pos().X, s.Heroes[c.b].Body.Pos().X
				stepT(t, s, in)
				na, nb := s.Heroes[c.a].Body.Pos().X, s.Heroes[c.b].Body.Pos().X
				if na <= ax {
					t.Fatalf("tick %d: seat %d holding Right went from x %d to %d", tick, c.a, ax, na)
				}
				if c.bWalk && nb >= bx {
					t.Fatalf("tick %d: seat %d holding Left went from x %d to %d", tick, c.b, bx, nb)
				}
				passed = na > nb+int32(footW*world.Sub)
			}
			if !passed {
				a, b := s.Heroes[c.a].Body.Pos(), s.Heroes[c.b].Body.Pos()
				t.Fatalf("after 3 s seat %d at %v and seat %d at %v have not passed", c.a, a, c.b, b)
			}
			if !c.bWalk {
				hold(t, s, [6]Keys{}, TPS) // let any push settle
				if d := s.Heroes[c.b].Body.Pos().Sub(b0); float64(max(abs(d.X), abs(d.Y)))/world.Sub > footW {
					t.Errorf("the standing 社畜 was carried %v (more than the %.0f px feet)", d, footW)
				}
			}
		})
	}
}

func abs(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}
