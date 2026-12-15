package view

import (
	"fmt"
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The 1x rectangles no arrow may touch: the two bars and the minimap with
// its frame (map.md section 10).
var (
	topBarR  = [4]float64{0, 0, 768, ViewY0}
	botBarR  = [4]float64{0, ViewY1, 768, 432}
	miniBoxR = [4]float64{637, 358, 767, 432}
)

// sampleCam is the game camera over (x, y).
func sampleCam(x, y float64) CameraPose {
	return CameraPose{FX: x, FY: y, Pitch: CamPitchDeg, Dist: CamDist, FovY: CamFovYDeg}
}

// arrowBox is the square round an arrow's badge and its tip.
func arrowBox(a Arrow) [4]float64 {
	r := a.R + ArrowTip
	return [4]float64{a.X - r, a.Y - r, a.X + r, a.Y + r}
}

func boxesCross(a, b [4]float64) bool {
	return a[0] < b[2] && b[0] < a[2] && a[1] < b[3] && b[1] < a[3]
}

// TestArrowsPointTheWayAndKeepOffTheBars: for a target in each of 32 ways
// at three distances, seen from cameras over the middle and near the
// map's corners, the arrow's badge and point lie inside the world view
// (never over a bar or the minimap), and it points where the target is:
// the way the screen draws the line from the middle of the view to it
// (within 1°), so left is left and up is up.
func TestArrowsPointTheWayAndKeepOffTheBars(t *testing.T) {
	cams := [][2]float64{{1280, 720}, {CamMinX, CamMinY}, {CamMaxX, CamMaxY}, {CamMinX, CamMaxY}, {CamMaxX, CamMinY}}
	for _, c := range cams {
		cam := sampleCam(c[0], c[1])
		for k := range 32 {
			a := 2 * math.Pi * float64(k) / 32
			for _, d := range []float64{420, 900, 2400} {
				x, y := c[0]+d*math.Cos(a), c[1]-d*math.Sin(a)
				for _, r := range []float64{ArrowEnemyR, ArrowAllyR, ArrowBldgR} {
					ex, ey, ang := cam.EdgeAt(x, y, r)
					ar := Arrow{X: ex, Y: ey, R: r, Ang: ang}
					b := arrowBox(ar)
					if b[0] < ViewX0 || b[2] > ViewX1 || b[1] < ViewY0 || b[3] > ViewY1 {
						t.Fatalf("cam %v, way %d, %v px: arrow %v leaves the world view", c, k, d, b)
					}
					for _, bar := range [][4]float64{topBarR, botBarR, miniBoxR} {
						if boxesCross(b, bar) {
							t.Fatalf("cam %v, way %d: arrow %v over %v", c, k, b, bar)
						}
					}
					checkWay(t, cam, x, y, ang, fmt.Sprintf("cam %v way %d at %v px", c, k, d))
				}
			}
		}
	}
}

// checkWay fails unless ang is the screen's way from the view's middle to
// the near part of the ground line toward (x, y), and its signs agree
// with the map's: east is right, north is up.
func checkWay(t *testing.T, cam CameraPose, x, y, ang float64, name string) {
	t.Helper()
	dx, dy := x-cam.FX, y-cam.FY
	l := math.Hypot(dx, dy)
	cx, cy, _ := cam.Screen(cam.FX, cam.FY, 0)
	sx, sy, ok := cam.Screen(cam.FX+dx/l*60, cam.FY+dy/l*60, 0)
	if !ok {
		t.Fatalf("%s: a point 60 px away does not project", name)
	}
	want := math.Atan2(sy-cy, sx-cx)
	if diff := math.Abs(math.Remainder(ang-want, 2*math.Pi)); diff > math.Pi/180 {
		t.Fatalf("%s: points at %.1f°, the screen's way is %.1f°", name, ang*180/math.Pi, want*180/math.Pi)
	}
	if math.Abs(dx) > l*0.2 && (math.Cos(ang) > 0) != (dx > 0) {
		t.Fatalf("%s: points %s for a target to the %s", name, lr(math.Cos(ang)), lr(dx))
	}
	if math.Abs(dy) > l*0.2 && (math.Sin(ang) > 0) != (dy > 0) {
		t.Fatalf("%s: points the wrong way up or down", name)
	}
}

func lr(v float64) string {
	if v > 0 {
		return "right"
	}
	return "left"
}

// TestScreenIsTheCamerasProjection: the focus is the middle of the world
// view, and the ground trapezoid's corners (CameraPose.Ground) are the
// world view's corners.
func TestScreenIsTheCamerasProjection(t *testing.T) {
	cam := sampleCam(1200, 700)
	if x, y, ok := cam.Screen(1200, 700, 0); !ok || math.Abs(x-384) > 0.01 || math.Abs(y-196) > 0.01 {
		t.Fatalf("the focus is drawn at %.2f, %.2f", x, y)
	}
	want := [4][2]float64{{0, ViewY0}, {768, ViewY0}, {768, ViewY1}, {0, ViewY1}}
	for i, g := range cam.Ground(CamAspect) {
		x, y, ok := cam.Screen(g[0], g[1], 0)
		if !ok || math.Abs(y-want[i][1]) > 0.5 || math.Abs(x-want[i][0]) > 0.5 {
			t.Errorf("ground corner %d is drawn at %.1f, %.1f, not %v", i, x, y, want[i])
		}
	}
}

// TestArrowsChooseTheirTargets: allies off the view anywhere get a small
// chevron; enemies only within ArrowEnemyPx, or ArrowFlagPx when flagged
// (with 「查」, blinking at 2 Hz); a unit on screen, a downed one and you
// get none; your building under attack and off screen gets a house, an
// enemy's or a fallen one none.
func TestArrowsChooseTheirTargets(t *testing.T) {
	me := Unit{ID: 1, Kind: world.KindHero, Team: world.TeamBlue, X: 1200, Y: 700, Alpha: 1, Mine: true, Ally: true}
	hero := func(id uint16, team world.Team, x, y float64) Unit {
		return Unit{ID: id, Kind: world.KindHero, Char: kit.CharID(id), Team: team, X: x, Y: y, Alpha: 1, Ally: team == world.TeamBlue}
	}
	us := []Unit{me,
		hero(2, world.TeamBlue, 300, 1200), // ally far away: chevron
		hero(3, world.TeamRed, 1200, 380),  // enemy 320 px north, off view: arrow
		hero(4, world.TeamRed, 1700, 700),  // enemy 500 px east: none …
		hero(5, world.TeamRed, 1750, 900),  // … unless flagged (585 px): arrow with 查
		hero(6, world.TeamBlue, 1250, 720), // ally on screen: none
	}
	var bl [14]BldShow
	bl[0].Hit, bl[8].Hit = true, true // yours at 上路, and an enemy's
	bl[4] = BldShow{Hit: true, State: BldRuin}
	in := arrowIn{cam: sampleCam(1200, 700), units: us, own: 0, team: world.TeamBlue, bldg: &bl, flagged: 1 << 5, w: world.Get()}
	got := map[string]bool{}
	for _, a := range arrows(nil, in) {
		key := fmt.Sprintf("k%d-c%d", a.Kind, a.Char)
		if a.Kind == ArrowBldg {
			key = fmt.Sprintf("b%d", a.Bldg)
		}
		if a.Flag {
			key += "-flag"
		}
		got[key] = true
	}
	want := map[string]bool{"k1-c2": true, "k0-c3": true, "k0-c5-flag": true, "b0": true}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("arrows %v, want %v", got, want)
	}
	in.flagged = 0
	for _, a := range arrows(nil, in) {
		if a.Char == 5 {
			t.Error("an unflagged enemy 585 px away has an arrow")
		}
	}
	in.flagged = 1 << 5
	blinks := 0
	for k := range 60 {
		in.r = float64(k) / 60 * tps
		for _, a := range arrows(nil, in) {
			if a.Flag && a.Blink {
				blinks++
			}
		}
	}
	if blinks < 25 || blinks > 35 {
		t.Errorf("the flagged arrow is dark %d of 60 frames, not half", blinks)
	}
}

// TestArrowsDoNotPile: four allies the same way get four arrows apart.
func TestArrowsDoNotPile(t *testing.T) {
	us := []Unit{{ID: 1, Kind: world.KindHero, Team: world.TeamBlue, X: 1200, Y: 700, Alpha: 1, Mine: true, Ally: true}}
	for i := range 4 {
		us = append(us, Unit{ID: uint16(2 + i), Kind: world.KindHero, Team: world.TeamBlue, X: 300 + float64(i)*8, Y: 700, Alpha: 1, Ally: true})
	}
	as := arrows(nil, arrowIn{cam: sampleCam(1200, 700), units: us, own: 0, team: world.TeamBlue})
	if len(as) != 4 {
		t.Fatalf("%d arrows", len(as))
	}
	for i := range as {
		for j := i + 1; j < len(as); j++ {
			if math.Hypot(as[i].X-as[j].X, as[i].Y-as[j].Y) < as[i].R+as[j].R {
				t.Errorf("arrows %d and %d overlap at %.0f,%.0f and %.0f,%.0f", i, j, as[i].X, as[i].Y, as[j].X, as[j].Y)
			}
		}
		b := arrowBox(as[i])
		if b[0] < ViewX0 || b[2] > ViewX1 || b[1] < ViewY0 || b[3] > ViewY1 {
			t.Errorf("arrow %d slid out of the view to %v", i, b)
		}
	}
}

// TestSampleOrientHasEveryCue: the sample the HUD draws holds an arrow of
// each kind, a flagged one, the plate and a marked alert.
func TestSampleOrientHasEveryCue(t *testing.T) {
	f := SampleOrient(false)
	kinds := map[uint8]bool{}
	flag := false
	for _, a := range f.HUD.Arrows {
		kinds[a.Kind] = true
		flag = flag || a.Flag
	}
	if len(kinds) != 3 || !flag || f.Plate == nil || f.Alerts[0].Kind != AlertBldgHit {
		t.Errorf("arrow kinds %v, flagged %v, plate %v, alerts %v", kinds, flag, f.Plate, f.Alerts)
	}
}

// TestOrientAllocatesNothing: once warm, the camps, creature looks,
// outlines, plate and arrows of a frame allocate nothing.
func TestOrientAllocatesNothing(t *testing.T) {
	f := SampleCamp(world.CampMeeting, true, 0.1)
	f.Units = append(f.Units, SampleOrient(false).Units[1:]...)
	var s fxState
	s.useWorld(world.Get())
	s.push(creaturePic(uint32(f.R), map[int]bool{4: true}))
	r := f.R
	step := func() {
		r += 0.5
		s.frame(f, r)
		s.hud(&f.HUD, r, rulesHero(), nil, false)
	}
	for range 50 {
		step()
	}
	if n := testing.AllocsPerRun(100, step); n > 0 {
		t.Errorf("%.1f allocations a frame", n)
	}
}

// rulesHero is a picked 社畜 of the newest picture, for fxState.hud.
func rulesHero() rules.HeroPic { return rules.HeroPic{Char: int8(kit.CharSales), Lvl: 4} }

// TestArrowsKeepOffThePlate: while an area plate shows, an arrow of every
// size the way of every point off screen keeps its badge out of the
// plate's corner, and still inside the world view and off the bars.
func TestArrowsKeepOffThePlate(t *testing.T) {
	cam := sampleCam(1280, 720)
	plate := [4]float64{0, 0, PlateKeepW, PlateKeepY}
	for k := range 64 {
		a := 2 * math.Pi * float64(k) / 64
		for _, d := range []float64{420, 900} {
			x, y := 1280+d*math.Cos(a), 720-d*math.Sin(a)
			for _, r := range []float64{ArrowEnemyR, ArrowAllyR, ArrowBldgR} {
				ex, ey, ang := cam.EdgeAt(x, y, r)
				as := spread([]Arrow{{X: ex, Y: ey, R: r, Ang: ang}}, true)
				b := arrowBox(as[0])
				if boxesCross(b, plate) {
					t.Fatalf("way %d, r %v: arrow %v over the plate", k, r, b)
				}
				if b[0] < ViewX0 || b[2] > ViewX1 || b[1] < ViewY0 || b[3] > ViewY1 {
					t.Fatalf("way %d: arrow %v leaves the world view", k, b)
				}
			}
		}
	}
}
