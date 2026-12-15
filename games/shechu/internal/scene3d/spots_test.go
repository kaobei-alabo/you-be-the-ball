package scene3d

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// wallSpots are the extreme spots beside closed ground on layer l for a
// unit of kind k: from every stride-th open cell with closed ground two
// cells away in one of 8 directions, the unit a little back from it is
// pushed toward it with phys.SlideFrom until blocked. Each spot is drawn
// twice: walking and facing the wall, and in one of M2's one-shot poses
// (the attack at three moments, the die clip mid-way and held at its
// end, as a downed unit lies for its whole respawn wait) at one of 8
// facings, so a swing or a fall that reaches into a facade is caught.
func wallSpots(stride int, l world.Layer, k world.BodyKind) []spot {
	w := world.Get()
	m, sp, f := &w.Masks[l], phys.NewSpace(w), world.FootOf(k)
	closed := func(i, j int) bool { return i < 0 || j < 0 || i >= world.MaskW || j >= world.MaskH || !m.Open(i, j) }
	seen := map[[2]int32]bool{}
	var out []spot
	n := 0
	back := float64(f.HW)/world.Sub + 2
	for j := 0; j < world.MaskH; j += stride {
		for i := 0; i < world.MaskW; i += stride {
			if closed(i, j) {
				continue
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if (dx == 0 && dy == 0) || !closed(i+2*dx, j+2*dy) {
						continue
					}
					cx, cy := float64(i*world.MaskCell+2)-float64(dx)*back, float64(j*world.MaskCell+2)-float64(dy)*back
					p := world.Pt{X: int32(cx * world.Sub), Y: int32(cy * world.Sub)}
					if !sp.Free(l, f, p) {
						continue
					}
					q := sp.SlideFrom(l, f, p, world.Pt{X: int32(dx * 48 * world.Sub), Y: int32(dy * 48 * world.Sub)})
					if seen[[2]int32{q.X / 8, q.Y / 8}] {
						continue
					}
					seen[[2]int32{q.X / 8, q.Y / 8}] = true
					x, y := q.PxF()
					n++
					yaw := float32(math.Atan2(float64(-dy), float64(dx)))
					what := fmt.Sprintf("kind %d wall push (%d,%d)", k, dx, dy)
					out = append(out, spot{x: x, y: y, yaw: yaw, kind: k, clipName: models.ClipWalk,
						clip: []float32{0.2, 0.6}[n%2], what: what})
					pose := oneShotPoses[n%len(oneShotPoses)]
					out = append(out, spot{x: x, y: y, yaw: yaw + float32(n%8)*math.Pi/4, kind: k, clipName: pose.name,
						clip: pose.t, down: pose.name == models.ClipDie, what: what + " " + pose.name})
				}
			}
		}
	}
	return out
}

// oneShotPoses are the moments of the attack and die clips the wall spots
// are drawn in (the die clip's last is held: 3 s is past its end).
var oneShotPoses = []struct {
	name string
	t    float32
}{{models.ClipAttack, 0.12}, {models.ClipAttack, 0.25}, {models.ClipAttack, 0.4}, {models.ClipDie, 0.4}, {models.ClipDie, 3}}

// castSpots are the 社畜's wall spots again in the cast clip (M4) at the
// moment its hand is highest, facing the wall and along it in turn, so a
// raised hand that reached into a facade is caught. They are the picture
// test's only (TestLayersDrawLikeSingles keeps M3's spots: bodies standing
// on one another's feet there tie in depth where they cross).
func castSpots(stride int) []spot {
	ss := wallSpots(stride, world.LayerWalk, world.KindHero)
	out := make([]spot, 0, len(ss)/2)
	for i, s := range ss {
		if s.clipName != models.ClipWalk {
			continue // one cast pose per spot, from the walking copy
		}
		s.clipName, s.clip, s.what = models.ClipCast, 0.3, s.what+" cast"
		s.yaw += float32(i%3) * math.Pi / 2
		out = append(out, s)
	}
	return out
}

// recordedSpots are where 6 wall-hugging 社畜 and the minions of the waves
// are drawn through the real Smoother over secs seconds of a match from
// its line-up on (the 社畜 are given, so no time goes on the Pick),
// sampled between pictures (where a guest lerps) every few ticks.
func recordedSpots(t *testing.T, secs int) []spot {
	t.Helper()
	names := []string{"a", "b", "c", "d", "e", "f"}
	setup := gametest.Setup(rules.Info.ID, names, 0)
	// The 秘書 and the 行銷 cast on 中路 against the 業務 (devdrive.Caster,
	// seed 1 mod 3) from level 3, so the decoy and the 限時動態 return are
	// drawn too; the others hug walls.
	cast := rules.Picks(kit.CharSales, kit.CharIntern, kit.CharService, kit.CharSecretary, kit.CharMarketing, kit.CharEngineer)
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(cast), setup) // no Pick phase: the fight starts at once
	ds := map[game.SeatID]devdrive.Driver{}
	for i := range names {
		ds[game.SeatID(i)] = devdrive.WallHug(uint64(i + 1))
		if i == 0 || i == 3 || i == 4 {
			ds[game.SeatID(i)] = devdrive.Caster(uint64(3*i + 1))
		}
	}
	levelled := false
	sm := view.NewSmoother(world.Get(), rules.TeamsOf(setup))
	var p *rules.Picture
	var buf []view.Unit
	var out []spot
	for tick := range secs * 60 {
		if s := rules.StateOf(r.Match); !levelled && s.Phase == rules.PhaseFight {
			for i := range s.NHeroes {
				s.Heroes[i].XP, s.Heroes[i].Level = float64(kit.XPCum[2]), 3
			}
			levelled = true
		}
		r.Step(devdrive.Inputs(ds, p))
		pic := r.State
		p = &pic
		sm.Push(p, time.Duration(tick)*time.Second/60)
		if tick%7 != 0 {
			continue
		}
		buf = sm.At(float64(pic.Tick)-0.5, buf[:0])
		for _, u := range buf {
			if u.Alpha > 0 && (u.Kind == world.KindHero || u.Kind == world.KindDispatch || u.Kind == world.KindTemp || u.Kind == world.KindDecoy) {
				clip := models.ClipWalk
				if u.Kind == world.KindDecoy {
					clip = models.ClipIdle
				}
				out = append(out, spot{x: u.X, y: u.Y, yaw: u.Yaw, kind: u.Kind, clipName: clip, clip: float32(tick%48) / 60,
					what: fmt.Sprintf("recorded tick %d", tick)})
			}
		}
	}
	return out
}
