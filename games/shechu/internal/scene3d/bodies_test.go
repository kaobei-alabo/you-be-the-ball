package scene3d

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// shot renders f with the bodies drawn as mode says and reads the picture
// back; it puts the mode back to layered.
func shot(r *Renderer, f *view.Frame, mode bodyMode, noSolids bool) []byte {
	px, _ := shotDepth(r, f, mode, noSolids)
	return px
}

// shotDepth is shot with the depth picture too.
func shotDepth(r *Renderer, f *view.Frame, mode bodyMode, noSolids bool) (px, depth []byte) {
	r.bodies.mode, r.noSolids = mode, noSolids
	defer func() { r.bodies.mode, r.noSolids = bodiesLayered, false }()
	r.render(f)
	w, h := r.cam.Size()
	px, depth = make([]byte, 4*w*h), make([]byte, 4*w*h)
	r.cam.ColorTexture().ReadPixels(px)
	r.cam.DepthTexture().ReadPixels(depth)
	return px, depth
}

// layeredVsSingle draws f with the bodies one by one and as mode says and
// counts the pixels that differ: tied where both show a body and the two
// stored depths are within tieDepth (two bodies' surfaces as good as
// coincident, so which one shows is z-fighting and the draw order, which the
// layers change, decides it), wrong otherwise (a layer drew a farther body
// over a clearly nearer one, or something else changed). Ties need two
// bodies at one point: the picture test stacks its poses on each spot. They
// turned up only on Linux's software OpenGL: 5 pixels in a tile of 728
// units, where the depths of two bodies standing on one spot were 11-63
// steps of 1/255³ apart (about 0.0001 units); Metal drew 0 differently.
func layeredVsSingle(r *Renderer, f *view.Frame, mode bodyMode, noSolids bool) (wrong, tied int) {
	a, da := shotDepth(r, f, bodiesSingle, noSolids)
	b, db := shotDepth(r, f, mode, noSolids)
	return compareDepth(r, a, da, b, db)
}

// compareDepth is layeredVsSingle's count over pictures already drawn: a
// and da with the bodies one by one, b and db the other way.
func compareDepth(r *Renderer, a, da, b, db []byte) (wrong, tied int) {
	if bytes.Equal(a, b) {
		return 0, 0
	}
	for i := 0; i+3 < len(a) && i+3 < len(b); i += 4 {
		if bytes.Equal(a[i:i+4], b[i:i+4]) {
			continue
		}
		unit := r.mask != MaskIDs || (IsUnitColour(color.NRGBA{a[i], a[i+1], a[i+2], a[i+3]}) &&
			IsUnitColour(color.NRGBA{b[i], b[i+1], b[i+2], b[i+3]}))
		if unit && da[i+3] != 0 && db[i+3] != 0 && math.Abs(storedDepth(da[i:i+4])-storedDepth(db[i:i+4])) <= tieDepth {
			tied++
		} else {
			wrong++
		}
	}
	return wrong, tied
}

// crowd is the teamfight bench's melee (cmd/devplay -scene teamfight): 54
// minions round 宵夜圓環 and six 社畜 among them, mid-swing, mid-walk,
// casting and fallen, every body seen by the follow camera over the centre.
// Since M4 the six are drawn from all 14 in turn (crowdChars) and a
// 董事長立牌 stands among them: the long hair, hats and the flat card are
// in the melee too.
func crowd() *view.Frame {
	cx, cy := float64(world.WorldW)/2, float64(world.WorldH)/2
	f := &view.Frame{Own: 0, Cam: view.CameraPose{FX: cx, FY: cy, Pitch: view.CamPitchDeg, Dist: view.CamDist, FovY: view.CamFovYDeg}}
	clips := []string{models.ClipWalk, models.ClipAttack, models.ClipCast, models.ClipDie}
	for n := 1; n <= 61; n++ {
		a := float64(n) * 2.39996
		u := view.Unit{ID: uint16(n), Kind: world.KindDispatch, Team: world.Team(n % 2), Clip: clips[n%4], ClipT: float32(n%7) * 0.13,
			ClipSpeed: 1, Alpha: 1, Yaw: float32(a), Down: n%4 == 3, Mine: n == 1, Ally: n%2 == 1}
		u.X, u.Y = cx+math.Cos(a)*105*math.Sqrt(float64(n)/60), cy+math.Sin(a)*68*math.Sqrt(float64(n)/60)
		if n%3 == 0 {
			u.Kind = world.KindTemp
		}
		switch {
		case n <= 6:
			u.Kind, u.Char = world.KindHero, crowdChars[(n-1+crowdTurn)%kit.NChars]
		case n == 61:
			u.ID, u.Kind, u.Clip, u.Down = 48, world.KindDecoy, models.ClipIdle, false
		}
		f.Units = append(f.Units, u)
	}
	return f
}

// crowdChars is the order the crowd's six 社畜 are drawn from, and
// crowdTurn where it starts (TestLayersDrawLikeSingles turns it through all
// 14).
var (
	crowdChars = [kit.NChars]kit.CharID{kit.CharManager, kit.CharDesigner, kit.CharSales, kit.CharLegal, kit.CharIntern,
		kit.CharSecretary, kit.CharService, kit.CharHR, kit.CharGeneral, kit.CharMarketing, kit.CharEngineer, kit.CharPM,
		kit.CharAccount, kit.CharAuditor}
	crowdTurn = 0
)

// TestLayersDrawLikeSingles: the bodies drawn in layers give the picture
// of every body drawn on its own, lit and in ID colours, from the follow
// camera at both picture sizes over the teamfight's melee and straight down
// over the picture test's wall spots, while taking far fewer draws than
// bodies. The only difference allowed is a depth tie between two bodies
// (layeredVsSingle), never in the melee, and a few pixels at most a tile.
func TestLayersDrawLikeSingles(t *testing.T) {
	r := testRenderer(t)
	defer func() { r.SetMask(MaskOff); r.SetDetail(1); r.SetTopDown(false, 0, 0) }()
	for ci, c := range []struct {
		name string
		mask MaskMode
		k    int
	}{{"lit k=1", MaskOff, 1}, {"lit k=2", MaskOff, 2}, {"ids k=2", MaskIDs, 2}} {
		r.SetMask(c.mask)
		r.SetDetail(c.k)
		for i, turn := range []int{6, 12, 0} { // all 14 社畜 in the melee, six at a time
			if testing.Short() && c.k == 2 && i != ci {
				continue // under -short all 14 at 1x and one turn of six each 2x way (CI's software OpenGL is slow at 1536x672)
			}
			crowdTurn = turn
			if wrong, tied := layeredVsSingle(r, crowd(), bodiesLayered, false); wrong+tied > 0 {
				t.Errorf("teamfight %s, 社畜 from %d: %d pixels differ from the bodies drawn one by one (%d of them depth ties)",
					c.name, turn, wrong+tied, tied)
			}
		}
		f := crowd()
		if os.Getenv("SHECHU_PNG_DIR") != "" {
			single, layered := shot(r, f, bodiesSingle, false), shot(r, f, bodiesLayered, false)
			w, h := r.cam.Size()
			dump(t, fmt.Sprintf("teamfight-%d-%d", c.mask, c.k), nrgba(single, w, h), nrgba(layered, w, h))
		}
		if r.bodies.used < 2 || r.bodies.used > len(f.Units)/3 {
			t.Errorf("teamfight %s: %d layers for %d bodies", c.name, r.bodies.used, len(f.Units))
		}
		t.Logf("teamfight %s: %d bodies in %d layers", c.name, len(f.Units), r.bodies.used)
	}
	for _, v := range wallVerdicts(r) {
		tl := v.tile
		for i, noSolids := range []bool{true, false} {
			wrong, tied := v.wrong[i], v.tied[i]
			if wrong > 0 || tied > maxTiedPx {
				t.Errorf("tile (%.0f, %.0f), %d units, solids hidden %v: %d pixels differ in depth, %d are ties between two bodies (at most %d)",
					tl.cx, tl.cy, len(tl.spots), noSolids, wrong, tied, maxTiedPx)
			} else if tied > 0 {
				t.Logf("tile (%.0f, %.0f), solids hidden %v: %d pixels of two bodies at one depth show the other body", tl.cx, tl.cy, noSolids, tied)
			}
		}
	}
}

// TestOneBatchFails is why the bodies are layered rather than simply
// batched. The reverted M2 attempt put every body in one Tetra3D batch:
// over the picture test's crowded tiles that batch passed 21,845
// triangles, Tetra3D's uint16 indices wrapped, and triangles were drawn
// from other bodies' corners, so the check found unit pixels under solids
// (and units away from their own point). Kept under the cap, one batch
// still differs from the bodies drawn one by one where two bodies overlap
// on the screen: no body of a batch is depth-tested against another, so
// the one Tetra3D paints last (by distance to the camera's position, not
// by depth at that pixel) shows, the nearer or not.
func TestOneBatchFails(t *testing.T) {
	r := testRenderer(t)
	lost, wrong := map[bodyMode]int{}, 0
	for _, v := range wallVerdicts(r) {
		for m, n := range v.lost {
			lost[m] += n
		}
		wrong += v.oneBatchWrong
	}
	t.Logf("unit pixels under a solid: single %d, layered %d, one uncapped batch %d", lost[bodiesSingle], lost[bodiesLayered], lost[bodiesOneBatchUncapped])
	if lost[bodiesSingle] != 0 || lost[bodiesLayered] != 0 {
		t.Errorf("unit pixels under a solid: %d drawn one by one, %d in layers; want none", lost[bodiesSingle], lost[bodiesLayered])
	}
	if lost[bodiesOneBatchUncapped] == 0 {
		t.Error("one uncapped batch lost no unit pixels: this test no longer shows the M2 failure")
	}
	t.Logf("one batch under the cap: %d pixels differ in depth from the bodies drawn one by one", wrong)
	if wrong == 0 { // also shows that layeredVsSingle sees a farther body drawn over a nearer one
		t.Error("one batch under the cap draws the tiles at the right depths: this test no longer shows why the bodies are layered")
	}
}

// wallVerdict is what TestLayersDrawLikeSingles and TestOneBatchFails find
// on one of wallTiles' tiles: the layers against the bodies drawn one by
// one with the solids hidden and shown ([0] and [1]), the unit pixels each
// way of drawing loses under a solid, and how many pixels one batch under
// the cap draws at the wrong depth.
type wallVerdict struct {
	tile          tile
	wrong, tied   [2]int
	lost          map[bodyMode]int
	oneBatchWrong int
}

var (
	wallOnce sync.Once
	wallSeen []wallVerdict
)

// wallVerdicts draws wallTiles(4) once for both tests: each picture the two
// need (seven a tile) is drawn once and only the counts are kept, where
// the tests had drawn twelve a tile between them (CI's software OpenGL
// takes about 0.2 s a picture). It leaves the renderer as testRenderer
// hands it out.
func wallVerdicts(r *Renderer) []wallVerdict {
	wallOnce.Do(func() {
		r.SetDetail(1)
		r.SetMask(MaskIDs)
		defer func() { r.SetMask(MaskOff); r.SetTopDown(false, 0, 0) }()
		for _, tl := range wallTiles(4) {
			f := tileFrame(tl)
			r.SetTopDown(true, tl.cx, tl.cy)
			v := wallVerdict{tile: tl, lost: map[bodyMode]int{}}
			type pic struct{ px, depth []byte }
			shots := map[[2]int]pic{}
			for _, m := range []bodyMode{bodiesSingle, bodiesLayered, bodiesOneBatchUncapped} {
				for i, noSolids := range []bool{true, false} {
					px, d := shotDepth(r, f, m, noSolids)
					shots[[2]int{int(m), i}] = pic{px, d}
				}
				v.lost[m] = underSolids(shots[[2]int{int(m), 0}].px, shots[[2]int{int(m), 1}].px)
			}
			for i := range 2 {
				a, b := shots[[2]int{int(bodiesSingle), i}], shots[[2]int{int(bodiesLayered), i}]
				v.wrong[i], v.tied[i] = compareDepth(r, a.px, a.depth, b.px, b.depth)
			}
			px, d := shotDepth(r, f, bodiesOneBatch, false)
			single := shots[[2]int{int(bodiesSingle), 1}]
			v.oneBatchWrong, _ = compareDepth(r, single.px, single.depth, px, d)
			wallSeen = append(wallSeen, v)
		}
	})
	return wallSeen
}

// storedDepth decodes a pixel of Tetra3D's depth picture (its depth shader
// keeps depth in red, green and blue, 1/255, 1/255² and 1/255³ apart).
func storedDepth(p []byte) float64 {
	return float64(p[0])/255 + float64(p[1])/(255*255) + float64(p[2])/(255*255*255)
}

// tieDepth is how close two stored depths count as one surface: 128 steps
// of 1/255³, about 0.0003 units for the top-down picture's camera.
const tieDepth = 128.0 / (255 * 255 * 255)

// maxTiedPx is the most depth-tied pixels a picture-test tile may show
// differently in layers: 5 seen on Linux CI, 0 on the Mac.
const maxTiedPx = 32

// wallTiles are the picture test's wall spots (a coarse stride), sorted
// into tiles; every stride-th tile is kept.
func wallTiles(stride int) []tile {
	spots := wallSpots(6, world.LayerWalk, world.KindHero)
	spots = append(spots, wallSpots(6, world.LayerMinionLane, world.KindDispatch)...)
	var out []tile
	for i, tl := range tilesOf(spots) {
		if i%stride == 0 {
			out = append(out, tl)
		}
	}
	return out
}

// tileFrame is the units of a tile, as checkTile draws them.
func tileFrame(tl tile) *view.Frame {
	f := &view.Frame{Own: -1}
	for i, s := range tl.spots {
		f.Units = append(f.Units, view.Unit{ID: uint16(i + 1), Kind: s.kind, Char: kit.CharID(i % kit.NChars),
			Team: world.Team(i % 2), X: s.x, Y: s.y, Yaw: s.yaw, Clip: s.clipName, ClipT: s.clip, ClipSpeed: 1, Alpha: 1, Down: s.down})
	}
	return f
}

// nrgba wraps read-back pixels as an image, for dump.
func nrgba(px []byte, w, h int) *image.NRGBA {
	return &image.NRGBA{Pix: px, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}
}

// underSolids counts the pixels that are a unit's alone and not with the
// solids drawn: checkTile's count.
func underSolids(alone, with []byte) int {
	n := 0
	for i := 0; i+3 < len(alone); i += 4 {
		a := color.NRGBA{alone[i], alone[i+1], alone[i+2], alone[i+3]}
		b := color.NRGBA{with[i], with[i+1], with[i+2], with[i+3]}
		if IsUnitColour(a) && !IsUnitColour(b) {
			n++
		}
	}
	return n
}
