package scene3d

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestTopDownNoUnitUnderASolid is the drawn picture's check of the hard rule
// (architecture 8.4): in mask mode, straight down at a map pixel per
// picture pixel, every unit is drawn alone and then with the solids. A unit
// pixel that turns into a solid's colour is a unit drawn inside (or under)
// a structure. The units stand (a) at the extreme spot beside closed
// ground, pushed in with phys.SlideFrom until blocked: 社畜 on the Walk
// mask, 派遣人員 and 工讀生 on the MinionLane mask, each walking and facing
// the wall, and again attacking or dying (held at the end) at one of 8
// facings, and (b) where a recorded 6-seat wall-hugging match drew them
// through the real Smoother (spots.go), and (c) since M5 where a recorded
// match at the camps drew every unit, creatures included; the copier, the
// whiteboard and the clock are solids in mask mode (SrcCreature), so a
// unit drawn inside one is caught as one inside a building would be.
func TestTopDownNoUnitUnderASolid(t *testing.T) {
	r := testRenderer(t)
	stride, secs := 2, 180
	if testing.Short() || raceOn {
		stride, secs = 6, 45 // the waves meet at 0:31 of the fight
	}
	spots := wallSpots(stride, world.LayerWalk, world.KindHero)
	lane := wallSpots(stride, world.LayerMinionLane, world.KindDispatch)
	for i, s := range wallSpots(stride, world.LayerMinionLane, world.KindTemp) {
		if i%2 == 0 { // the two minions' feet are alike: half the spots each
			lane = append(lane, s)
		}
	}
	spots = append(spots, lane...)
	spots = append(spots, castSpots(stride)...)                                     // a hand raised to cast (M4)
	spots = append(spots, wallSpots(stride*2, world.LayerWalk, world.KindDecoy)...) // the 董事長立牌 (M4)
	spots = append(spots, shortSample(recordedSpots(t, secs))...)
	camp := recordedCampSpots(t, secs) // M5: the camps, their creatures and the 社畜 at them
	var kinds [world.KindClock + 1]int
	for _, s := range camp {
		kinds[s.kind]++
	}
	camp = shortSample(camp)
	spots = append(spots, camp...)
	t.Logf("the camp run by kind: %v", kinds)
	for k := world.KindCopier; k <= world.KindClock; k++ {
		if kinds[k] == 0 {
			t.Errorf("the camp run drew no creature of kind %d", k)
		}
	}
	if len(spots) < 1000 {
		t.Fatalf("only %d spots: the test would prove little", len(spots))
	}
	tiles := tilesOf(spots)
	r.SetMask(MaskIDs)
	defer func() { r.SetMask(MaskOff); r.SetTopDown(false, 0, 0); r.noSolids = false }()
	var bad, seen, units int
	inside := 0
	for _, tl := range tiles {
		b, s := checkTile(t, r, withoutStanding(tl))
		bad, seen, units = bad+b, seen+s, units+len(tl.spots)
		inside += planOverlap(t, r, tl)
	}
	if inside > 0 {
		t.Errorf("%d unit pixels are drawn inside a standing creature", inside)
	}
	t.Logf("%d spots (%d of the camp run) in %d tiles; %d of them drawn at their own point; %d unit pixels hidden by a solid",
		units, len(camp), len(tiles), seen, bad)
	if seen < units*9/10 {
		t.Errorf("only %d of %d units were found at their own point in the picture: the camera or the colours are wrong", seen, units)
	}
	if bad > 0 {
		t.Errorf("%d unit pixels are drawn under a solid", bad)
	}
}

// shortSample is the recorded spots ss the picture test draws: all of
// them, but under -short (or the race detector) a fixed draw of one in
// shortKeep, every standing creature kept (planOverlap holds the units
// against them). The recorded runs give about 23,000 spots a few px apart
// along their paths; drawing them all is most of the test's two minutes
// on CI's software OpenGL, while the wall spots, which stand each kind of
// unit at the extreme spot beside every wall, are always drawn in full.
func shortSample(ss []spot) []spot {
	if !testing.Short() && !raceOn {
		return ss
	}
	rng := rand.New(rand.NewPCG(31, 7)) // fixed: every -short run draws the same spots
	out := ss[:0:0]
	for _, s := range ss {
		if s.stands != 0 || rng.IntN(shortKeep) == 0 {
			out = append(out, s)
		}
	}
	return out
}

// shortKeep is shortSample's one in so many.
const shortKeep = 3

// spot is one unit to draw.
type spot struct {
	x, y     float64 // map px
	yaw      float32
	kind     world.BodyKind
	clipName string
	clip     float32 // ClipT
	down     bool    // a downed unit lying in its die pose
	what     string  // where it came from, for the failure message
	// stands and live (the recorded camp run, M5): which standing
	// creature this spot is (bit i), and which of them were standing
	// when this unit was drawn, so a unit is held only against those.
	stands, live uint8
}

// tile is the spots one top-down picture holds.
type tile struct {
	cx, cy float64
	spots  []spot
}

// tileStep is how far apart tile centres are: a little less than a tile,
// so a unit at a tile's edge is whole in its tile.
const tileStep = MaskTilePx - 48

// tilesOf sorts spots into tiles by the nearest tile centre.
func tilesOf(ss []spot) []tile {
	cols := int(math.Ceil(float64(world.WorldW) / tileStep))
	rows := int(math.Ceil(float64(world.WorldH) / tileStep))
	ts := make([]tile, cols*rows)
	for j := range rows {
		for i := range cols {
			ts[j*cols+i] = tile{cx: float64(i)*tileStep + MaskTilePx/2, cy: float64(j)*tileStep + MaskTilePx/2}
		}
	}
	for _, s := range ss {
		i := min(cols-1, max(0, int(s.x/tileStep)))
		j := min(rows-1, max(0, int(s.y/tileStep)))
		ts[j*cols+i].spots = append(ts[j*cols+i].spots, s)
	}
	out := ts[:0]
	for _, tl := range ts {
		if len(tl.spots) > 0 {
			out = append(out, tl)
		}
	}
	return out
}

// checkTile renders one tile twice and compares: it returns the unit
// pixels a solid hides and how many units were found at their own point.
func checkTile(t *testing.T, r *Renderer, tl tile) (bad, seen int) {
	f := &view.Frame{Own: -1}
	for i, s := range tl.spots {
		f.Units = append(f.Units, view.Unit{ID: uint16(i + 1), Kind: s.kind, Char: kit.CharID(i % kit.NChars),
			Team: world.Team(i % 2), X: s.x, Y: s.y, Yaw: s.yaw, Clip: s.clipName, ClipT: s.clip, ClipSpeed: 1, Alpha: 1, Down: s.down})
	}
	r.SetTopDown(true, tl.cx, tl.cy)
	r.noSolids = true
	alone := grab(r, f)
	r.noSolids = false
	with := grab(r, f)
	var first []string
	for i := 0; i < len(alone.Pix); i += 4 {
		a := color.NRGBA{alone.Pix[i], alone.Pix[i+1], alone.Pix[i+2], alone.Pix[i+3]}
		b := color.NRGBA{with.Pix[i], with.Pix[i+1], with.Pix[i+2], with.Pix[i+3]}
		if !IsUnitColour(a) || IsUnitColour(b) {
			continue
		}
		bad++
		if len(first) < 8 {
			id := int(a.G) | int(a.B)<<8
			src, _ := IsSolidColour(b)
			px, py := (i/4)%MaskTilePx, (i/4)/MaskTilePx
			s := tl.spots[max(0, min(id-1, len(tl.spots)-1))]
			first = append(first, fmt.Sprintf("unit %d (%s) at (%.1f, %.1f): pixel (%d, %d) under source %v",
				id, s.what, s.x, s.y, px, py, src))
		}
	}
	for _, s := range tl.spots {
		sx, sy, ok := r.Project(s.x, s.y, 0.9)
		if !ok {
			continue
		}
		x, y := int(sx), int(sy)
		if x >= 0 && y >= 0 && x < MaskTilePx && y < MaskTilePx {
			o := 4 * (y*MaskTilePx + x)
			c := color.NRGBA{alone.Pix[o], alone.Pix[o+1], alone.Pix[o+2], alone.Pix[o+3]}
			if IsUnitColour(c) && (int(c.G)|int(c.B)<<8) != 0 {
				seen++
			}
		}
	}
	if bad > 0 || os.Getenv("SHECHU_PNG_DIR") != "" {
		dump(t, fmt.Sprintf("topdown-%04.0f-%04.0f", tl.cx, tl.cy), alone, with)
	}
	for _, m := range first {
		t.Error(m)
	}
	return bad, seen
}

// grab renders f and reads the picture back.
func grab(r *Renderer, f *view.Frame) *image.NRGBA {
	r.render(f)
	img := image.NewNRGBA(image.Rect(0, 0, MaskTilePx, MaskTilePx))
	r.cam.ColorTexture().ReadPixels(img.Pix)
	return img
}

// dump writes both passes where SHECHU_PNG_DIR says, else to the test's
// temporary directory.
func dump(t *testing.T, name string, imgs ...*image.NRGBA) {
	dir := os.Getenv("SHECHU_PNG_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	for i, img := range imgs {
		p := filepath.Join(dir, fmt.Sprintf("%s-%d.png", name, i))
		f, err := os.Create(p)
		if err != nil {
			t.Log(err)
			return
		}
		_ = png.Encode(f, img)
		_ = f.Close()
		t.Log("wrote", p)
	}
}
