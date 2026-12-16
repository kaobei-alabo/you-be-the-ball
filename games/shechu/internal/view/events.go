package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The events of the fight played on the render clock (architecture 6.4):
// an event waits until the render clock reaches the tick of the picture it
// came with, so a shot leaves from where its shooter is drawn and a number
// rises where the hit is seen to land.

// flight is a shot in the air: from its shooter toward its target's drawn
// point, which it follows (homing), for n ticks from t0.
type flight struct {
	kind   uint8
	team   world.Team
	char   int8
	to     uint16
	x0, y0 float64 // where it left, map px
	h0     float64
	tx, ty float64 // the target's last drawn point
	th     float64
	t0, n  float64 // render-clock ticks
	apex   float64
	from   uint16
}

// floater is a damage or heal number rising from where the hit landed.
type floater struct {
	n    int32
	heal bool
	to   uint16
	x, y float64
	h    float64
	t0   float64 // render-clock ticks
}

// notice is one alert line and when it began (render-clock ticks).
type notice struct {
	text string
	t0   float64
}

// unitIDs: 社畜 are seat+1 (1..6) and buildings 16+i (sim's UnitID ranges,
// architecture 4.1).
const (
	firstBldgID = 16
	maxHeroID   = 6
)

// bldgOf is the building index of unit id, or -1.
func bldgOf(id uint16) int {
	if i := int(id) - firstBldgID; i >= 0 && i < 2*world.NBuildings {
		return i
	}
	return -1
}

// isHero is whether unit id is a 社畜.
func isHero(id uint16) bool { return id >= 1 && id <= maxHeroID }

// play handles every queued event the render clock r has reached, with the
// units as drawn this frame, and keeps the rest.
func (m *Model) play(r float64, us []Unit) {
	n := 0
	for _, q := range m.evq {
		if float64(q.tick) > r {
			m.evq[n] = q
			n++
			continue
		}
		m.handle(q.ev, float64(q.tick), us)
	}
	m.evq = m.evq[:n]
}

// handle turns one event into what it shows.
func (m *Model) handle(e rules.Event, t float64, us []Unit) {
	m.noteCast(e, t)
	if m.fx.event(e, t, us, heroID(int(m.me)), m.w) {
		return // a cast or a refused press: only an effect's
	}
	switch e.K {
	case rules.EvShot:
		m.launch(e, t, us)
	case rules.EvHit:
		if m.showHit(e, t) {
			m.float(int32(e.N), false, uint16(e.B), float64(e.X), float64(e.Y), t, us)
		}
	case rules.EvHeal:
		if e.N > 0 {
			m.float(int32(e.N), true, uint16(e.B), float64(e.X), float64(e.Y), t, us)
		}
	case rules.EvDeath:
		m.dropShotsAt(uint16(e.A))
	case rules.EvGo:
		m.goAt = t
	default:
		m.announce(e, t)
	}
}

// showHit is whether hit e at render tick t gets a number: every hit on a
// 社畜 or a building and every grey 0; a 社畜's hit on a minion only when
// it is that 社畜's first minion number of the tick. An area landing on a wave
// (Logo 再大一點 on twenty units) used to raise twenty equal numbers that
// merged into one unreadable string over the fight (the look review of
// M4); now the 社畜 hit show theirs and the minions one between them.
func (m *Model) showHit(e rules.Event, t float64) bool {
	a, b := uint16(e.A), uint16(e.B)
	if isHero(b) || bldgOf(b) >= 0 || e.N == 0 {
		return true
	}
	if !isHero(a) {
		return false // a minion's or a building's blow on a minion: no number
	}
	if m.hitSrc[a-1] == t {
		return false
	}
	m.hitSrc[a-1] = t
	return true
}

// launch starts a shot's flight.
func (m *Model) launch(e rules.Event, t float64, us []Unit) {
	if len(m.flights) >= MaxShots {
		copy(m.flights, m.flights[1:])
		m.flights = m.flights[:len(m.flights)-1]
	}
	fl := flight{kind: e.T, char: -1, from: uint16(e.A), to: uint16(e.B), x0: float64(e.X), y0: float64(e.Y),
		h0: ShotHandH, t0: t, n: max(float64(e.N), 1)}
	if i := bldgOf(fl.from); i >= 0 {
		b := &m.w.Buildings[i]
		fl.team, fl.h0 = b.Team, m.roof(b)*0.8
	} else if u := unitByID(us, fl.from); u != nil {
		fl.x0, fl.y0, fl.team = u.X, u.Y, u.Team
		if u.Kind == world.KindHero {
			fl.char = int8(u.Char)
		}
	}
	fl.tx, fl.ty, fl.th = m.aimPoint(fl.to, fl.x0, fl.y0, us)
	top := max(ShotApexH, (fl.h0+fl.th)/2)
	if m.hg.W > 0 {
		top = max(top, float64(m.hg.MaxAlong(fl.x0, fl.y0, fl.tx, fl.ty))+ShotOverRoof)
	}
	fl.apex = top
	m.flights = append(m.flights, fl)
}

// aimPoint is where a shot at unit id lands: its drawn point at chest
// height, a building's middle part way up, or (gone) the fallback.
func (m *Model) aimPoint(id uint16, fx, fy float64, us []Unit) (x, y, h float64) {
	if i := bldgOf(id); i >= 0 {
		b := &m.w.Buildings[i]
		cx, cy := boxCentre(b.Box)
		return cx, cy, m.roof(b) * 0.6
	}
	if u := unitByID(us, id); u != nil {
		return u.X, u.Y, ShotChestH
	}
	return fx, fy, ShotChestH
}

// roof is how tall building b stands where it is drawn, in units.
func (m *Model) roof(b *world.Building) float64 {
	if m.hg.W > 0 {
		cx, cy := boxCentre(b.Box)
		if h := float64(m.hg.At(cx, cy)); h > 0 {
			return h
		}
	}
	return BldShotH / 0.8
}

// dropShotsAt removes the shots flying at a unit that died (a death event
// removes the shot, architecture 5.3).
func (m *Model) dropShotsAt(id uint16) {
	n := 0
	for _, fl := range m.flights {
		if fl.to != id {
			m.flights[n] = fl
			n++
		}
	}
	m.flights = m.flights[:n]
}

// shots fills f.Shots with every flight at render clock r, following each
// target's drawn point, and drops the flights that have landed.
func (m *Model) shots(f *Frame, r float64) {
	f.Shots = f.Shots[:0]
	n := 0
	for _, fl := range m.flights {
		u := (r - fl.t0) / fl.n
		if u >= 1 {
			continue
		}
		fl.tx, fl.ty, fl.th = m.aimPoint(fl.to, fl.tx, fl.ty, f.Units)
		m.flights[n] = fl
		n++
		u = max(u, 0)
		base := fl.h0 + (fl.th-fl.h0)*u
		bump := max(fl.apex-(fl.h0+fl.th)/2, 0) * 4 * u * (1 - u)
		f.Shots = append(f.Shots, Shot{Kind: fl.kind, Team: fl.team, Char: fl.char,
			X: fl.x0 + (fl.tx-fl.x0)*u, Y: fl.y0 + (fl.ty-fl.y0)*u, H: base + bump,
			TX: fl.tx, TY: fl.ty, Apex: fl.apex, T: float32(u * fl.n / tps)})
	}
	m.flights = m.flights[:n]
}

// float starts a number over unit to (or at x, y when it is not drawn).
// A hit (or heal) on a unit whose last number of the same kind began
// less than NumberMergeSecs ago is added to that number instead: in a
// crowd one target takes many blows a moment, and a pile of small
// numbers on top of each other cannot be read (the look review of M3).
func (m *Model) float(n int32, heal bool, to uint16, x, y, t float64, us []Unit) {
	for i := len(m.floats) - 1; i >= 0; i-- {
		if o := &m.floats[i]; o.to == to && o.heal == heal && n != 0 && o.n != 0 && t-o.t0 < NumberMergeSecs*tps {
			o.n += n
			return
		}
	}
	if len(m.floats) >= MaxNumbers {
		copy(m.floats, m.floats[1:])
		m.floats = m.floats[:len(m.floats)-1]
	}
	h := UnitTopH
	switch {
	case bldgOf(to) >= 0:
		b := &m.w.Buildings[bldgOf(to)]
		x, y = boxCentre(b.Box)
		h = m.roof(b) + 0.3
	case isHero(to):
		h = HeroTopH
	}
	if u := unitByID(us, to); u != nil {
		x, y = u.X, u.Y
	}
	// A number on a target that already has a fresh one starts a step
	// higher and to the side, so hits landing together stay readable.
	k := 0
	for _, o := range m.floats {
		if o.to == to && t-o.t0 < NumberStackSecs*tps {
			k++
		}
	}
	x += float64([4]int{0, 14, -14, 0}[k%4])
	h += NumberStackH * float64(k%4)
	m.floats = append(m.floats, floater{n: n, heal: heal, to: to, x: x, y: y, h: h, t0: t})
}

// numbers fills f.Numbers at render clock r and drops the finished ones.
func (m *Model) numbers(f *Frame, r float64) {
	f.Numbers = f.Numbers[:0]
	n := 0
	for _, fl := range m.floats {
		age := (r - fl.t0) / tps
		if age >= NumberSecs {
			continue
		}
		m.floats[n] = fl
		n++
		age = max(age, 0)
		a := min((NumberSecs-age)/NumberFade, 1)
		f.Numbers = append(f.Numbers, Number{N: fl.n, X: fl.x, Y: fl.y, H: fl.h + NumberRise*age/NumberSecs,
			Heal: fl.heal, Alpha: float32(a)})
	}
	m.floats = m.floats[:n]
}

// unitByID is the drawn unit with id, alive, or nil.
func unitByID(us []Unit, id uint16) *Unit {
	for i := range us {
		if us[i].ID == id && !us[i].Down {
			return &us[i]
		}
	}
	return nil
}

// say adds an alert line at render clock t.
func (m *Model) say(text string, t float64) {
	if len(m.notices) >= MaxAlerts {
		copy(m.notices, m.notices[1:])
		m.notices = m.notices[:len(m.notices)-1]
	}
	m.notices = append(m.notices, notice{text: text, t0: t})
}

// alerts fills f.Alerts at render clock r, newest last, fading out.
func (m *Model) alerts(f *Frame, r float64) {
	f.Alerts = f.Alerts[:0]
	n := 0
	for _, a := range m.notices {
		age := (r - a.t0) / tps
		if age >= AlertSecs {
			continue
		}
		m.notices[n] = a
		n++
		f.Alerts = append(f.Alerts, Alert{Text: a.text, Alpha: float32(min(max((AlertSecs-age)/AlertFade, 0), 1))})
	}
	m.notices = m.notices[:n]
}

// trainAt is how far the 末班捷運 has crossed at render clock r: 0 when it
// is not running, else (0, 1].
func (m *Model) trainAt(r float64) float32 {
	if m.trainT < 0 {
		return 0
	}
	t := (r - m.trainT) / (TrainSecs * tps)
	if t < 0 || t > 1 {
		return 0
	}
	return float32(math.Max(t, 0.001))
}
