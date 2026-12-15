package view

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// TestACancelledCastShowsNothing: an EvCancel (a stun in the wind-up, or
// a fizzle at the release) takes back the wind-up and the effect still to
// come, and the blackout's building flicker with it.
func TestACancelledCastShowsNothing(t *testing.T) {
	w := world.Get()
	i := 7 // red's first building
	b := w.Buildings[i].Box
	x, y := float64(b.X0)/world.Sub-60, float64(b.Y0+b.Y1)/2/world.Sub
	f := &Frame{R: 600, Units: []Unit{{ID: 1, Kind: world.KindHero, Team: world.TeamBlue, X: x, Y: y, Alpha: 1}}}
	var s fxState
	n := int16(AbilityID(kit.CharGeneral, 2))
	s.event(rules.Event{K: rules.EvCast, A: 1, X: int16(x), Y: int16(y), N: n, T: 30}, f.R, f.Units, 1, w)
	s.frame(f, f.R+9)
	if !s.event(rules.Event{K: rules.EvCancel, A: 1, N: n}, f.R+10, f.Units, 1, w) {
		t.Error("EvCancel was left for the shots")
	}
	for k := 10.0; k < 90; k++ {
		s.frame(f, f.R+k)
		if len(f.Zones)+len(f.Stamps) != 0 || f.Bldg[i].Dark {
			t.Fatalf("%.0f ticks on: zones %d, stamps %d, dark %v after the cancel", k, len(f.Zones), len(f.Stamps), f.Bldg[i].Dark)
		}
	}
}

// TestThrownPiecesClearTheRoofs: 畫大餅's pie and 甩鍋's pan between two
// free points with a block between them stay above everything solid that
// is drawn under them, at every moment of the throw (map.md: paper flies
// over the roofs).
func TestThrownPiecesClearTheRoofs(t *testing.T) {
	w := world.Get()
	sc, err := worldgen.Build(w, worldgen.Options{Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	solid := worldgen.Raster(sc.Meshes, func(c worldgen.Class) bool { return c == worldgen.ClassSolid }, worldgen.HeightsCellPx)
	pairs := acrossSolid(w, solid, 150, 3)
	if len(pairs) == 0 {
		t.Fatal("no pair of free points across a solid found")
	}
	for _, rec := range []*FxRecipe{RecipeOf(kit.CharManager, 0), RecipeOf(kit.CharManager, 1)} {
		for _, pr := range pairs {
			p := thrownPart(t, rec)
			var pin fxPin
			l := fxLive{rec: rec, px: pr[2], py: pr[3], sx: pr[0], sy: pr[1]}
			caster := &Unit{X: pr[0], Y: pr[1]}
			target := &Unit{X: pr[2], Y: pr[3]}
			for k := 0.0; k <= float64(p.Life); k += 1.0 / 120 {
				e, _ := l.ends(p, &pin, caster, target)
				e.hg = &sc.Heights
				pc, ok := p.at(k, e)
				if !ok {
					continue
				}
				if top := float64(solid.At(pc.pose.X, pc.pose.Y)); pc.pose.H < top {
					t.Fatalf("%v at (%.0f, %.0f) -> (%.0f, %.0f), %.2f s: at height %.2f inside a solid %.2f tall",
						p.Mesh, pr[0], pr[1], pr[2], pr[3], k, pc.pose.H, top)
				}
			}
		}
	}
}

// thrownPart is the arcing flying part of rec's go-off or extra stage.
func thrownPart(t *testing.T, rec *FxRecipe) *FxPart {
	for _, st := range []uint8{CastGo, CastExtra} {
		for i := range rec.Stages[st] {
			if p := &rec.Stages[st][i]; p.Arc > 0 {
				return p
			}
		}
	}
	t.Fatal("no thrown part")
	return nil
}

// acrossSolid is pairs of walkable points d px apart, north-south or
// east-west, whose straight line crosses a solid at least tall units tall
// (x0, y0, x1, y1), at most 40 of each.
func acrossSolid(w *world.World, solid worldgen.HeightGrid, d, tall float64) [][4]float64 {
	var out [][4]float64
	for _, dir := range [][2]float64{{0, 1}, {1, 0}} {
		n := 0
		for y := 60.0; y < world.WorldH-60 && n < 40; y += 9 {
			for x := 60.0; x < world.WorldW-60 && n < 40; x += 17 {
				x1, y1 := x+d*dir[0], y+d*dir[1]
				if x1 > world.WorldW-60 || y1 > world.WorldH-60 || !freeAt(w, x, y) || !freeAt(w, x1, y1) {
					continue
				}
				if float64(solid.MaxAlong(x, y, x1, y1)) >= tall {
					out = append(out, [4]float64{x, y, x1, y1})
					n++
				}
			}
		}
	}
	return out
}

// freeAt is whether a 社畜 may stand at map px (x, y).
func freeAt(w *world.World, x, y float64) bool {
	return w.Masks[world.LayerWalk].FreeBox(world.FootOf(world.KindHero).Box(world.PX(x, y)))
}
