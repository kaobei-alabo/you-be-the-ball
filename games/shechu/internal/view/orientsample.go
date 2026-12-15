package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Example values for M5's cues and creature looks, played through the
// real code (arrows, the camp track, the creature recipes), so the HUD and
// scene3d tests and the PNGs show what a match would.

// SampleOrient is SampleFrame with what keeps you oriented: an ally far
// away at your 總公司, an enemy just off the top of the view and a
// flagged one (稽核's 列管) off its right, your 上路 營業所 under attack
// off screen, the plate of 爆肝大道 二段 you just walked into, the alert
// line about the building with its marker, and the camps in every state.
func SampleOrient(long bool) *Frame {
	f := SampleFrame(long)
	f.Units = append(f.Units,
		Unit{ID: 5, Kind: world.KindHero, Char: kit.CharManager, Team: world.TeamBlue, X: 330, Y: 1150, HP: 800, MaxHP: 1100, Level: 5, Alpha: 1, Ally: true},
		Unit{ID: 6, Kind: world.KindHero, Char: kit.CharDesigner, Team: world.TeamRed, X: 1010, Y: 520, HP: 600, MaxHP: 900, Level: 6, Alpha: 1},
	)
	f.Units[3].X, f.Units[3].Y = 1430, 820 // the flagged 稽核 target, off the right
	f.Bldg[0].Hit = true
	f.Alerts = []Alert{{Kind: AlertBldgHit, Bldg: 0, Text: "上路 營業所 遭攻擊", Alpha: 1}}
	f.Plate = &Plate{Name: "爆肝大道 二段", Kind: PlateLane, Up: true, Alpha: 1}
	f.HUD.Arrows = arrows(nil, arrowIn{cam: f.Cam, units: f.Units, own: f.Own, team: world.TeamBlue,
		bldg: &f.Bldg, flagged: 1 << 4, r: f.R, w: world.Get(), plate: true})
	f.Mini.Camps = sampleCampStates()
	for _, u := range f.Units[len(f.Units)-2:] {
		f.Mini.Dots = append(f.Mini.Dots, MiniDot{X: u.X, Y: u.Y, Team: uint8(u.Team), Kind: uint8(u.Kind)})
	}
	return f
}

// SamplePlate is SampleFrame with plate p showing.
func SamplePlate(long bool, p Plate) *Frame {
	f := SampleFrame(long)
	f.Plate = &p
	return f
}

// SampleBigMap is SampleOrient with X held: the kit card and the big map.
func SampleBigMap(long bool) *Frame {
	f := SampleOrient(long)
	f.HUD.Card, f.HUD.Map = true, true
	return f
}

// sampleCampStates is every camp state: blue's copier awake (being
// fought), its mugs gone (cleared), the meetings and red's camps idle,
// the 南 clock awake and the 北 one idle.
func sampleCampStates() [8]CampShow {
	var c campTrack
	c.init(world.Get())
	st := [8]uint8{CampAwake, CampIdle, CampGone, CampIdle, CampIdle, CampIdle, CampAwake, CampIdle}
	for i := range c.shows {
		c.shows[i].State = st[i]
	}
	return c.shows
}

// sampleCreatures is camp i's creatures as drawn: each on its own spot
// (world.Camp.Spots, where the host puts them), facing the camera as the
// Smoother draws them.
func sampleCreatures(i int, awake bool) []Unit {
	w := world.Get()
	cp := &w.Camps[i]
	var st uint32
	clip := clipIdle
	if awake {
		st, clip = uint32(rules.UnitAwake), clipWalk
	}
	var us []Unit
	for k, kind := range cp.Members {
		x, y := cp.Spots[k].PxF()
		us = append(us, Unit{ID: creatureID(i, k), Kind: kind, Team: world.TeamNeutral, Yaw: SouthYaw,
			X: x, Y: y, HP: 180, MaxHP: 255, Alpha: 1, Clip: clip, ClipSpeed: 1, Status: st})
	}
	return us
}

// SampleCamp is the fight at blue's camp of kind k (the clock: 南夜市廣場's)
// t seconds into its attack, with you standing south of it: awake, the
// copier's third sheet still in the air and the jam begun, the mugs'
// gossip on a blow, the whiteboard's slam with its notes linked, the
// clock's ring coming (t < ClockTellSecs) or rung; not awake, its idle
// marker.
func SampleCamp(k world.CampKind, awake bool, t float64) *Frame {
	f := SampleFrame(false)
	i := 2 * int(k)
	hx, hy := world.Get().Camps[i].Home.PxF()
	px, py := freeNear(hx, hy)
	f.Units = append(f.Units[:0], Unit{ID: 1, Kind: world.KindHero, Char: kit.CharSales, Team: world.TeamBlue,
		X: px, Y: py, HP: 700, MaxHP: 960, Level: 4, Alpha: 1, Mine: true, Ally: true, Clip: clipIdle})
	f.Units = append(f.Units, sampleCreatures(i, awake)...)
	f.Cam.FX, f.Cam.FY = hx, hy+60
	f.Shots, f.Numbers, f.Alerts = nil, nil, nil
	var s fxState
	s.useWorld(world.Get())
	p := rules.Picture{Tick: uint32(f.R - t*tps), Phase: rules.PhaseFight}
	for _, u := range f.Units[1:] {
		r := rules.UnitRec{ID: u.ID, X: int16(u.X), Y: int16(u.Y), HPFrac: uint8(u.HP), Team: u.Team, Kind: u.Kind,
			Status: uint8(u.Status)}
		if awake && u.Kind == world.KindCopier {
			r.Act = rules.AnimJam // its third sheet just left: 卡紙
		}
		p.Creatures = rules.AppendUnit(p.Creatures, r)
	}
	s.push(&p)
	if awake {
		sampleAttack(&s, k, f, t)
	}
	for q := -t - 0.5; q < 0; q += 1.0 / 30 {
		f.Shots = f.Shots[:0]
		s.frame(f, f.R+q*tps)
	}
	f.Shots = f.Shots[:0]
	s.frame(f, f.R)
	f.Mini.Camps = *s.camps.states(f.R)
	return f
}

// sampleAttack plays camp kind k's attack on you, t seconds before f.R.
func sampleAttack(s *fxState, k world.CampKind, f *Frame, t float64) {
	c := f.Units[1]
	at := f.R - t*tps
	ev := eventAt(c.ID, 1, c.X, c.Y)
	switch k {
	case world.CampCopier:
		ev.K, ev.N = rules.EvShot, 50
		for n := 2; n >= 0; n-- {
			s.event(ev, at-float64(n)*1.4*tps, f.Units, 1, nil)
		}
	case world.CampClock:
		ev.K, ev.T, ev.N = rules.EvRing, ringTelegraph, int16(ClockTellSecs*tps)
		s.event(ev, at, f.Units, 1, nil)
		if rang := at + ClockTellSecs*tps; rang <= f.R { // the ring itself, as the host sends it, once it is due
			ev.T, ev.N = 1, 0
			s.event(ev, rang, f.Units, 1, nil)
			hit := eventAt(c.ID, 1, f.Units[0].X, f.Units[0].Y)
			hit.K, hit.N = rules.EvHit, 60
			s.event(hit, rang, f.Units, 1, nil)
		}
	default:
		ev.K, ev.N = rules.EvHit, 45
		s.event(ev, at, f.Units, 1, nil)
		if k == world.CampMeeting { // a note's sticky note in the air too
			n := f.Units[2]
			shot := eventAt(n.ID, 1, n.X, n.Y)
			shot.K, shot.N = rules.EvShot, 60
			s.event(shot, at, f.Units, 1, nil)
		}
	}
}

// SampleOutline is SampleFrame with you at blue's 中路 營業所, near red's
// 爆肝大道營業所 and 中區分公司: their range outlines on the ground.
func SampleOutline() *Frame {
	f := SampleFrame(false)
	f.Units = f.Units[:1]
	f.Units[0].X, f.Units[0].Y = 1500, 640
	f.Cam.FX, f.Cam.FY = 1500, 660
	f.Zones, f.Outlines = f.Zones[:0], f.Outlines[:0]
	outlines(f, world.Get())
	return f
}

// SampleAround is SampleFrame with an ally, an enemy (flagged) and your
// 中路 營業所 (under attack) all d px from you the way a (radians, 0 east,
// counter-clockwise, as Dir8), with their edge arrows: the HUD tests use
// it to check every way an arrow can point.
func SampleAround(a, d float64) *Frame {
	f := SampleFrame(false)
	me := f.Units[0]
	x, y := me.X+d*math.Cos(a), me.Y-d*math.Sin(a)
	f.Units = append(f.Units[:1],
		Unit{ID: 3, Kind: world.KindHero, Char: kit.CharPM, Team: world.TeamBlue, X: x, Y: y, Alpha: 1, Ally: true},
		Unit{ID: 4, Kind: world.KindHero, Char: kit.CharAuditor, Team: world.TeamRed, X: x + 30*math.Sin(a), Y: y + 30*math.Cos(a), Alpha: 1})
	f.Cam.FX, f.Cam.FY = me.X, me.Y
	for i := range f.Bldg {
		f.Bldg[i].Hit = false
	}
	w := world.Get()
	best, bd := 0, math.Inf(1)
	for i := range world.NBuildings { // your building nearest that way
		cx, cy := boxCentre(w.Buildings[i].Box)
		if g := math.Hypot(cx-x, cy-y); g < bd {
			best, bd = i, g
		}
	}
	f.Bldg[best] = BldShow{Hit: true, HP: 0.5, State: BldHurt}
	f.HUD.Arrows = arrows(nil, arrowIn{cam: f.Cam, units: f.Units, own: 0, team: world.TeamBlue,
		bldg: &f.Bldg, flagged: 1 << 4, r: f.R, w: w})
	f.Alerts, f.Plate = nil, nil
	return f
}

// freeNear is where the sample puts you by a camp home: the first point
// south of it, a little to one side so your name is not over the camp,
// where a 社畜 may stand (a sample never draws one inside a wall).
func freeNear(hx, hy float64) (float64, float64) {
	wl := newWalls(world.Get())
	foot := world.FootOf(world.KindHero)
	for _, d := range [][2]float64{{56, 96}, {-56, 96}, {56, 72}, {-56, 72}, {0, 110}, {0, 90}, {0, 70}, {80, 40}, {-80, 40}} {
		if x, y := hx+d[0], hy+d[1]; wl.Free(world.LayerWalk, foot, world.PX(x, y)) {
			return x, y
		}
	}
	return hx, hy + 60
}

// creatureID is the unit id of member k of camp i, as the rules number
// them (rules.CampOf the other way).
func creatureID(i, k int) uint16 {
	for id := uint16(firstCreatureID); id <= lastCreatureID; id++ {
		if c, m, ok := rules.CampOf(id); ok && c == i && m == k {
			return id
		}
	}
	return firstCreatureID + uint16(i*2+k)
}
