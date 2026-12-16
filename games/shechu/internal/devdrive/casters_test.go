package devdrive

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestCastersFight: two Casters (業務 against 客服) walk at each other,
// cast every ability as it comes ready (each press an edge) and hurt each
// other; the hard rule holds every frame.
func TestCastersFight(t *testing.T) {
	casts := map[int16]int{}
	hurt := false
	runWith(t, []kit.CharID{kit.CharSales, kit.CharService}, []Driver{Caster(1), Caster(2)}, 60*60, func(p *rules.Picture, evs []rules.Event) {
		for _, e := range evs {
			if e.K == rules.EvCast {
				casts[e.N]++
			}
		}
		for _, h := range p.Heroes {
			hurt = hurt || h.Char >= 0 && h.HP < h.MaxHP
		}
	})
	if len(casts) < 4 || !hurt {
		t.Errorf("casts %v, hurt %v: want both casting and fighting", casts, hurt)
	}
	t.Logf("casts by ability: %v", casts)
}

// TestBullyForcesMoves: a 總務 Bully against a 主管 Caster throws and is
// pulled about near walls: forced moves are pictured, and the hard rule
// holds on the host every frame.
func TestBullyForcesMoves(t *testing.T) {
	forced, casts := 0, 0
	runWith(t, []kit.CharID{kit.CharGeneral, kit.CharManager}, []Driver{Bully(3), Caster(4)}, 90*60, func(p *rules.Picture, evs []rules.Event) {
		for _, h := range p.Heroes {
			if h.Flags&rules.HeroForced != 0 {
				forced++
			}
		}
		for _, e := range evs {
			if e.K == rules.EvCast {
				casts++
			}
		}
	})
	if forced == 0 || casts < 5 {
		t.Errorf("%d forced frames, %d casts", forced, casts)
	}
	t.Logf("%d forced frames, %d casts", forced, casts)
}

// TestNearestWall: from the middle of 宵夜圓環's east-west street the
// nearest wall is north or south (116 px), not east or west (344 px).
func TestNearestWall(t *testing.T) {
	d, n := nearestWall(world.Get(), world.PX(1280, 720))
	if d%4 == 0 || n > 120 {
		t.Errorf("nearest wall %d at %d px", d, n)
	}
}
