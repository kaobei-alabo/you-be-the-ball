package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Edge arrows (map.md section 10): for what matters and is off the view,
// an arrow at the edge of the world view pointing at it, always in the
// team colour of what it points at, its shape telling friend from foe:
// a large arrow with the portrait and the distance for an enemy 社畜 within
// ArrowEnemyPx (ArrowFlagPx when 稽核 has flagged it, with the red 「查」
// blinking at 2 Hz), a small chevron with the portrait for each ally
// wherever it is, and a house for each of your buildings under attack.
// Each is placed so the whole badge stays inside the world view between
// ArrowCeil and ArrowFloor: never on a bar, the minimap or the alert line.

// Arrow is one edge arrow, on the 1x screen.
type Arrow struct {
	Kind  uint8      // ArrowEnemy, ArrowAlly or ArrowBldg
	Team  world.Team // the team colour it is drawn in
	Char  kit.CharID // the 社畜's portrait (not for a building)
	Bldg  int        // the building (ArrowBldg), its index in world.Buildings
	X, Y  float64    // the badge's centre, 1x screen px
	Ang   float64    // the way it points, radians on the screen (0 right, π/2 down)
	R     float64    // the badge's radius
	Dist  int        // how far it is from you, map px (enemies)
	Flag  bool       // 稽核's flag: the 「查」 stamp
	Blink bool       // the flagged arrow's dark half: its stamp is not drawn
}

// The kinds of Arrow.
const (
	ArrowEnemy uint8 = iota
	ArrowAlly
	ArrowBldg
)

// Screen is where map point (x, y), h units up, is drawn on the 1x screen
// (the world view at ViewX0..ViewX1, ViewY0..ViewY1), and whether it is in
// front of the camera: the game camera's projection, as scene3d's.
func (p CameraPose) Screen(x, y, h float64) (sx, sy float64, ok bool) {
	pitch, half := p.Pitch*math.Pi/180, p.FovY*math.Pi/360
	ch, back := p.Dist*math.Sin(pitch), p.Dist*math.Cos(pitch)
	dx, dz, dy := (x-p.FX)/world.PxPerUnit, (y-p.FY)/world.PxPerUnit-back, h-ch
	depth := -dy*math.Sin(pitch) - dz*math.Cos(pitch)
	if depth <= 0.1 {
		return 0, 0, false
	}
	up := dy*math.Cos(pitch) - dz*math.Sin(pitch)
	w, hh := float64(ViewX1-ViewX0), float64(ViewY1-ViewY0)
	f := hh / 2 / math.Tan(half)
	return ViewX0 + w/2 + dx/depth*f, ViewY0 + hh/2 - up/depth*f, true
}

// seen is whether map point (x, y) is drawn well inside the world view.
func (p CameraPose) seen(x, y float64) bool {
	sx, sy, ok := p.Screen(x, y, ArrowBodyH)
	m := float64(ArrowOnScreen)
	return ok && sx >= ViewX0+m && sx <= ViewX1-m && sy >= ViewY0+m && sy <= ViewY1-m
}

// EdgeAt is where a badge of radius r goes to point from the middle of the
// world view at map point (x, y): on the edge of the world view inset by
// the badge, the tip and ArrowGap, along the screen line toward the point.
// The line is taken through a point ArrowDirPx along the way on the
// ground, which is always in front of the camera (a ground line through
// the focus is drawn as a line through the middle, so its way is the
// same however far the point is).
func (p CameraPose) EdgeAt(x, y, r float64) (ex, ey, ang float64) {
	dx, dy := x-p.FX, y-p.FY
	l := math.Hypot(dx, dy)
	if l < 1e-6 {
		dx, dy, l = 0, -1, 1
	}
	k := ArrowDirPx / l
	cx, cy, _ := p.Screen(p.FX, p.FY, 0)
	sx, sy, _ := p.Screen(p.FX+dx*k, p.FY+dy*k, 0)
	ang = math.Atan2(sy-cy, sx-cx)
	in := r + ArrowTip + ArrowGap
	x0, x1 := ViewX0+in, ViewX1-in
	y0, y1 := ArrowCeil+in-ArrowGap, ArrowFloor-in
	ox, oy := (x0+x1)/2, (y0+y1)/2
	ux, uy := math.Cos(ang), math.Sin(ang)
	t := math.Inf(1)
	if ux > 1e-9 {
		t = min(t, (x1-ox)/ux)
	} else if ux < -1e-9 {
		t = min(t, (x0-ox)/ux)
	}
	if uy > 1e-9 {
		t = min(t, (y1-oy)/uy)
	} else if uy < -1e-9 {
		t = min(t, (y0-oy)/uy)
	}
	return ox + ux*t, oy + uy*t, ang
}

// arrowIn is what an arrow pass needs from the frame.
type arrowIn struct {
	cam     CameraPose
	units   []Unit
	own     int // index of your 社畜 in units, or -1 (dead: distances from the camera's focus)
	team    world.Team
	bldg    *[14]BldShow
	flagged uint8 // bit id: 社畜 id is flagged (列管)
	r       float64
	w       *world.World
	plate   bool // an area plate shows at the top left: arrows keep off it
}

// arrows appends the frame's edge arrows to dst.
func arrows(dst []Arrow, in arrowIn) []Arrow {
	ox, oy := in.cam.FX, in.cam.FY
	if in.own >= 0 && in.own < len(in.units) {
		ox, oy = in.units[in.own].X, in.units[in.own].Y
	}
	for i := range in.units {
		u := &in.units[i]
		if u.Kind != world.KindHero || u.Mine || u.Down || u.Alpha <= 0 || len(dst) >= MaxArrows || in.cam.seen(u.X, u.Y) {
			continue
		}
		d := math.Hypot(u.X-ox, u.Y-oy)
		flag := in.flagged&(1<<min(u.ID, 7)) != 0
		a := Arrow{Kind: ArrowAlly, Team: u.Team, Char: u.Char, R: ArrowAllyR, Dist: int(math.Round(d)), Flag: flag}
		if !u.Ally {
			if d > ArrowEnemyPx && !(flag && d <= ArrowFlagPx) {
				continue
			}
			a.Kind, a.R = ArrowEnemy, ArrowEnemyR
			a.Blink = flag && math.Mod(in.r/tps*ArrowFlagHz, 1) >= 0.5
		}
		a.X, a.Y, a.Ang = in.cam.EdgeAt(u.X, u.Y, a.R)
		dst = append(dst, a)
	}
	return spread(buildingArrows(dst, in), in.plate)
}

// offPlate moves arrow a off the area plate's corner (PlateKeepW by
// PlateKeepY at the top left), along the edge it sits on: down the left
// side, or right along the top. An arrow over the plate hid a character
// of 「爆肝大道 二段」 (the look review of M5).
func offPlate(a *Arrow) {
	in := a.R + ArrowTip + ArrowGap
	if a.X-in >= PlateKeepW || a.Y-in >= PlateKeepY {
		return
	}
	if math.Abs(a.X-(ViewX0+in)) < 0.5 { // on the left side
		a.Y = PlateKeepY + in
	} else {
		a.X = PlateKeepW + in
	}
}

// buildingArrows appends an arrow for each of your buildings under attack
// (hit in the last 2 s) that is off the view.
func buildingArrows(dst []Arrow, in arrowIn) []Arrow {
	if in.w == nil || in.bldg == nil {
		return dst
	}
	for i := range in.w.Buildings {
		b, show := &in.w.Buildings[i], &in.bldg[i]
		if b.Team != in.team || !show.Hit || show.Fallen() || len(dst) >= MaxArrows {
			continue
		}
		cx, cy := boxCentre(b.Box)
		if in.cam.seen(cx, cy) {
			continue
		}
		a := Arrow{Kind: ArrowBldg, Team: b.Team, Bldg: i, R: ArrowBldgR, Char: kit.NChars}
		a.X, a.Y, a.Ang = in.cam.EdgeAt(cx, cy, a.R)
		dst = append(dst, a)
	}
	return dst
}

// spread slides arrows that would overlap along the edge they sit on, a
// badge's width at a time, so two allies the same way read as two. Each
// arrow keeps sliding the way it first went (toward the middle of its
// edge), turning back only at the edge's end.
func spread(as []Arrow, plate bool) []Arrow {
	for i := range as {
		dir := 0.0
		if plate {
			offPlate(&as[i])
		}
		for range 6 {
			j := overlapping(as[:i], &as[i])
			if j < 0 {
				break
			}
			dir = slide(&as[i], as[j].R+as[i].R+2, dir)
			if plate {
				offPlate(&as[i])
			}
		}
	}
	return as
}

// overlapping is the index of an arrow in as that a's badge overlaps, or -1.
func overlapping(as []Arrow, a *Arrow) int {
	for j := range as {
		if math.Hypot(as[j].X-a.X, as[j].Y-a.Y) < as[j].R+a.R+2 {
			return j
		}
	}
	return -1
}

// slide moves arrow a d px along the edge it sits on, the way dir says
// (0: toward the middle of that edge), keeping it inside its inset world
// view, and returns the way it went.
func slide(a *Arrow, d, dir float64) float64 {
	in := a.R + ArrowTip + ArrowGap
	x0, x1, y0, y1 := ViewX0+in, ViewX1-in, ArrowCeil+in-ArrowGap, ArrowFloor-in
	p, lo, hi := &a.X, x0, x1
	if math.Abs(a.X-x0) < 0.5 || math.Abs(a.X-x1) < 0.5 { // on a side: along y
		p, lo, hi = &a.Y, y0, y1
	}
	if dir == 0 {
		dir = 1
		if *p > (lo+hi)/2 {
			dir = -1
		}
	}
	if next := *p + dir*d; next < lo || next > hi {
		dir = -dir
	}
	*p = min(max(*p+dir*d, lo), hi)
	return dir
}
