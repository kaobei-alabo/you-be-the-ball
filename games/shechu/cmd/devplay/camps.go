package main

import (
	"fmt"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The M5 scenes. -scene camps lines up each of blue's four camps for a
// screenshot, idle and then in a fight with seat 0, then presses seat 0
// against the copier and the punch clock, then holds X for the big map;
// the fight starts at 1:00, when the camps appear. -scene campfight is the
// bench's camp fight: the six 社畜 of the worst fight round blue's mugs at
// level 8, casting on cooldown, the mugs made whole whenever they run low,
// so a camp fight stays on screen for the whole run. The host does the
// staging between Steps through phys (Place, PlaceNear), like the other
// scenes: only where they stand is staged, never how they move.

// campStep is one stop of -scene camps: seat 0 is put at offset (dx, dy)
// px from member m of camp c, then holds keys for tenths of a second;
// card holds X (the big map). shots are the tenths into the stop that are
// worth a screenshot, each with its name.
type campStep struct {
	name   string
	camp   int
	member int
	dx, dy float64
	keys   rules.Input
	card   bool
	tenths int
	shots  []int
}

// campSteps is -scene camps' timeline: each of blue's camps idle and then
// fought from beside it (the clock long enough for its warning and its
// ring), seat 0 walking north into the copier's and the clock's south face
// and pushing on, and the big map.
var campSteps = []campStep{
	{name: "copier-idle", camp: 0, dy: 110, tenths: 25, shots: []int{8, 20}}, // the first: its clearing's plate shows
	{name: "copier-fight", camp: 0, dy: 110, keys: rules.Input{Attack: true}, tenths: 45, shots: []int{25, 40}},
	{name: "mugs-idle", camp: 2, dy: 110, tenths: 25, shots: []int{20}},
	{name: "mugs-fight", camp: 2, dy: 110, keys: rules.Input{Attack: true}, tenths: 45, shots: []int{25, 40}},
	{name: "meeting-idle", camp: 4, dy: 110, tenths: 25, shots: []int{20}},
	{name: "meeting-fight", camp: 4, dy: 110, keys: rules.Input{Attack: true}, tenths: 45, shots: []int{25, 40}},
	{name: "clock-idle", camp: 6, dy: 110, tenths: 25, shots: []int{20}},
	{name: "clock-fight", camp: 6, dy: 110, keys: rules.Input{Attack: true}, tenths: 60, shots: []int{25, 41, 47}},
	{name: "copier-press", camp: 0, dy: 60, keys: rules.Input{Up: true}, tenths: 30, shots: []int{25}},
	{name: "clock-press", camp: 6, dy: 60, keys: rules.Input{Up: true}, tenths: 30, shots: []int{25}},
	{name: "copier-press-east", camp: 0, dx: 70, keys: rules.Input{Left: true}, tenths: 30, shots: []int{25}},
	{name: "bigmap", camp: 6, dy: 140, card: true, tenths: 25, shots: []int{15}},
}

// campFirst is when -scene camps' first stop begins, in tenths of a second
// of the fight clock from its first picture.
const campFirst = 15

// campStepAt is the stop at fight clock c tenths, its index and how far
// into it c is; ok is false before the first and after the last.
func campStepAt(c int) (st campStep, i, in int, ok bool) {
	if c < campFirst {
		return campStep{}, -1, 0, false
	}
	t := c - campFirst
	for i, st := range campSteps {
		if t < st.tenths {
			return st, i, t, true
		}
		t -= st.tenths
	}
	return campStep{}, len(campSteps), 0, false
}

// campShotList is -scene camps' screenshots, named by stop and moment, in
// time order, from the fight's first picture.
func campShotList() []shotAt {
	var out []shotAt
	start := campFirst
	for _, st := range campSteps {
		for j, s := range st.shots {
			at := time.Duration(start+s) * time.Second / 10
			label := st.name
			if len(st.shots) > 1 {
				label = fmt.Sprintf("%s-%c", st.name, 'a'+j)
			}
			out = append(out, shotAt{label: label, phase: rules.PhaseFight, byName: true, at: at})
		}
		start += st.tenths
	}
	return out
}

// campShow is seat 0's driver in -scene camps: the keys of the stop.
func campShow() devdrive.Driver { return &campDriver{clock: showClock{first: -1}} }

type campDriver struct{ clock showClock }

func (d *campDriver) Next(p *rules.Picture, me game.SeatID) rules.Input {
	st, _, _, ok := campStepAt(d.clock.at(p))
	if !ok {
		return rules.Input{}
	}
	return st.keys
}

// campCardHeld is whether -scene camps holds X at fight clock c tenths.
func campCardHeld(c int) bool {
	st, _, _, ok := campStepAt(c)
	return ok && st.card
}

// campsFiller is -scene camps' host side: at the start of each stop it
// puts seat 0 where the stop says (PlaceNear finds the free point beside
// a solid creature's box), whole, and keeps every other seat at home. It
// waits while seat 0 is on a forced move or not in play.
func campsFiller() func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
	clock, done := showClock{first: -1}, -1
	foot := world.FootOf(world.KindHero)
	return func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
		s := rules.StateOf(m)
		st, i, _, ok := campStepAt(clock.at(p))
		if s == nil || !ok || i == done || s.NHeroes == 0 {
			return
		}
		h := &s.Heroes[0]
		if !h.Body.Live() || h.Dead || h.Away || h.Meeting || h.Forced.Left > 0 || h.Cast.On {
			return
		}
		c := &world.Get().Camps[st.camp]
		at := c.Spots[st.member].Add(world.PX(st.dx, st.dy))
		s.Tick++ // phys allows one move a body a tick: the put is a tick of its own (as proof's scenes)
		s.Space.Place(&h.Body, at, s.Space.PlaceNear(world.LayerWalk, foot, at, at), s.Tick)
		h.Level, h.HP = max(h.Level, 6), h.MaxHP
		done = i
	}
}

// campfightFiller is -scene campfight's host side: the six 社畜 at blue's
// mugs (campfightCamp), level 8, made whole below worstLow and put back on
// their spots when knocked more than worstOut px off; the camp's creatures
// made whole every tick, so the camp is fought all run long.
func campfightFiller() func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
	last := -1
	foot := world.FootOf(world.KindHero)
	home := world.Get().Camps[campfightCamp].Home
	return func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
		s := rules.StateOf(m)
		if s == nil || p.Phase != rules.PhaseFight {
			return
		}
		for i := range s.Creatures {
			cr := &s.Creatures[i]
			if int(cr.Camp) == campfightCamp && cr.HP > 0 {
				// Whole every tick, and tougher than any one tick's burst
				// of six level-8 社畜 (a mug has 280): the camp never falls.
				cr.MaxHP = max(cr.MaxHP, campfightHP)
				cr.HP = cr.MaxHP
			}
		}
		// Nobody is put at the camp before it is up: a 社畜 in its area
		// holds a camp back from appearing (map.md section 6).
		back, bumped := int(p.Clock)/worstEvery != last && s.Camps[campfightCamp].Up, false
		last = int(p.Clock) / worstEvery
		for i := range int(s.NHeroes) {
			h := &s.Heroes[i]
			h.Level = max(h.Level, 8)
			if !h.Dead && h.HP < h.MaxHP*worstLow {
				h.HP = h.MaxHP
			}
			if !back || !h.Body.Live() || h.Dead || h.Forced.Left > 0 || h.Cast.On ||
				world.DistPx(h.Body.Pos(), home) <= worstOut {
				continue
			}
			if !bumped {
				s.Tick++
				bumped = true
			}
			at := campSpot(game.SeatID(i))
			s.Space.Place(&h.Body, at, s.Space.PlaceNear(world.LayerWalk, foot, at, at), s.Tick)
		}
	}
}

// campfightCamp is the camp fight's camp: blue's 八卦馬克杯 (world.Camps
// order), three creatures that chase.
const campfightCamp = 2

// campfightHP is the health the camp fight's creatures are given.
const campfightHP = 50000

// campSpot is seat's own spot round the camp fight's camp: the six round
// its home, a little out, blue on the west and red on the east.
func campSpot(seat game.SeatID) world.Pt {
	offs := [6][2]float64{{-80, 40}, {80, 40}, {-100, -20}, {100, -20}, {-50, 90}, {50, 90}}
	o := offs[int(seat)%6]
	return world.Get().Camps[campfightCamp].Home.Add(world.PX(o[0], o[1]))
}

// CampCaster walks to its spot round the camp fight's camp and casts
// every ready ability there, Attack held: the bench's camp fight.
func CampCaster(seat game.SeatID) devdrive.Driver { return &campCaster{at: campSpot(seat)} }

type campCaster struct {
	at    world.Pt
	frame int
	keys  abilityKeys
}

func (d *campCaster) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := alive(p, me)
	if !ok {
		return rules.Input{}
	}
	at := world.Pt{X: int32(h.X) * world.Sub, Y: int32(h.Y) * world.Sub}
	in := rules.Input{Attack: true}
	if world.DistPx(at, d.at) > waveNear {
		in = devdrive.Dir(toward(at, d.at))
		in.Attack = true
	}
	d.frame++
	d.keys.press(&in, h, d.frame)
	return in
}

// campCast is -scene camps' seat 0 by default: a ranged 社畜, so it fights
// a camp from beside it.
var campCast = []kit.CharID{kit.CharEngineer}
