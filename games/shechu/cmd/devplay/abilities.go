package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The M3 scenes with abilities. -scene abilities lines up each ability of
// seat 0's 社畜 for a screenshot: every few seconds the host puts the four
// 社畜 back on their marks at 宵夜圓環 (through phys, as a dev scene), at
// level 8 and whole, cooldowns ready, and seat 0 presses J, then K, then
// L, one a cycle; the last cycle holds X for the kit card. -scene
// teamfight-worst is the bench's worst fight with effects: the teamfight
// with the six melee 社畜 at level 8 casting everything on cooldown.

// The abilities scene's timeline, in tenths of a second of the fight
// clock from its first picture: cycle k (0, 1, 2 the abilities, 3 the
// card) begins at showFirst + k·showCycle with the marks, and its press
// (or the card) comes showPress later.
const (
	showFirst  = 20
	showCycle  = 40
	showPress  = 10
	showCycles = 4
	showCard   = 3 // the cycle that holds X instead of pressing
)

// showMarks are the four 社畜's marks round 宵夜圓環's centre (map px):
// seat 0 the caster, seat 1 the enemy it aims at (the nearest), seat 2 an
// ally within 畫大餅's reach, seat 3 a second enemy further off.
var showMarks = [4][2]float64{{-50, 10}, {50, 10}, {-100, -40}, {120, 60}}

// showHurt is the seat put on its mark hurt (the ally, so a heal has a
// teammate to go to), and how much of its health it keeps.
const (
	showHurt      = 2
	showHurtShare = 0.7
)

// showAt is the map point the marks stand round (-marks; 宵夜圓環's centre
// by default).
var showAt = [2]float64{world.WorldW / 2, world.WorldH / 2}

// showShots are when the abilities scene's screenshots are due after each
// press: the wind-up, the moment it goes off, and its zone or flight.
var showShots = []time.Duration{200 * time.Millisecond, 600 * time.Millisecond, 1200 * time.Millisecond}

// showClock is the fight clock since its first picture, in tenths, or -1.
type showClock struct{ first int }

func (c *showClock) at(p *rules.Picture) int {
	if p == nil || p.Phase != rules.PhaseFight {
		return -1
	}
	if c.first < 0 {
		c.first = int(p.Clock)
	}
	return int(p.Clock) - c.first
}

// showcase is seat 0's driver in the abilities scene: it stands on its
// mark and presses slot k for one tenth of a second in cycle k.
func showcase() devdrive.Driver { return &showDriver{clock: showClock{first: -1}} }

type showDriver struct{ clock showClock }

func (d *showDriver) Next(p *rules.Picture, me game.SeatID) rules.Input {
	c := d.clock.at(p)
	if c < showFirst {
		return rules.Input{}
	}
	k, in := (c-showFirst)/showCycle, (c-showFirst)%showCycle
	if k >= showCard {
		return rules.Input{}
	}
	again := false // the same key again: the 限時動態 return (M4) …
	if h, ok := alive(p, me); ok && h.Char >= 0 && kit.Get(kit.CharID(h.Char)).Ab[k].Recast != nil {
		again = in == showPress+showReturn
		if in > showPress && in < showPress+showReturn-showStop {
			return devdrive.Dir(showAway) // … after a walk away from the marker, so the return is seen
		}
	}
	if in != showPress && !again {
		return rules.Input{}
	}
	return rules.Input{Ab1: k == 0, Ab2: k == 1, Ab3: k == 2}
}

// showReturn is how long after a 限時動態 cast (tenths) the showcase
// presses its key again to go back to the marker; it walks the way
// showAway (north-west) until showStop tenths before.
const (
	showReturn = 15
	showStop   = 3
	showAway   = 3
)

// showCardHeld is whether the abilities scene holds X (the kit card) at
// fight clock c tenths.
func showCardHeld(c int) bool {
	k, in := (c-showFirst)/showCycle, (c-showFirst)%showCycle
	return c >= showFirst && k == showCard && in >= showPress
}

// showMarksFiller is the abilities scene's host side: at the start of each
// cycle it puts every 社畜 on its mark through phys (PlaceNear finds the
// free point), whole, at level 8 with every cooldown ready. It waits while
// one is on a forced move, winding up or not in play.
func showMarksFiller() func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
	clock, done := showClock{first: -1}, -1
	foot := world.FootOf(world.KindHero)
	return func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
		s := rules.StateOf(m)
		c := clock.at(p)
		if s == nil || c < showFirst {
			return
		}
		k := (c - showFirst) / showCycle
		n := min(int(s.NHeroes), len(showMarks))
		if k == done || k >= showCycles {
			return
		}
		for i := range n {
			h := &s.Heroes[i]
			if !h.Body.Live() || h.Dead || h.Away || h.Meeting || h.Forced.Left > 0 || h.Cast.On {
				return
			}
		}
		s.Tick++ // phys allows one move a body a tick: the marks are a tick of their own (as proof's scenes)
		for i := range n {
			h := &s.Heroes[i]
			at := world.PX(showAt[0]+showMarks[i][0], showAt[1]+showMarks[i][1])
			s.Space.Place(&h.Body, at, s.Space.PlaceNear(world.LayerWalk, foot, at, at), s.Tick)
			h.Level, h.HP, h.CD = max(h.Level, 8), h.MaxHP, [3]int32{}
			if i == showHurt {
				h.HP = h.MaxHP * showHurtShare // something for 員工關懷 to heal
			}
		}
		done = k
	}
}

// showShotList is the abilities scene's screenshots: for each ability the
// showShots after its press and its showExtra ones, named by the 社畜 and
// the ability, and the kit card, in time order. Times are from the fight's
// first picture.
func showShotList(c kit.CharID) []shotAt {
	var out []shotAt
	ch := kit.Get(c)
	for k := range 3 {
		press := time.Duration(showFirst+k*showCycle+showPress) * time.Second / 10
		ds := append(slices.Clone(showShots), showExtra[[2]int{int(c), k}]...)
		for j, d := range ds {
			out = append(out, shotAt{label: fmt.Sprintf("%s-%d%c", ch.Key, k+1, 'a'+j), phase: rules.PhaseFight, byName: true, at: press + d})
		}
	}
	card := time.Duration(showFirst+showCard*showCycle+showPress+5) * time.Second / 10
	out = append(out, shotAt{label: ch.Key + "-card", phase: rules.PhaseFight, byName: true, at: card})
	slices.SortStableFunc(out, func(a, b shotAt) int { return int(a.at - b.at) })
	return out
}

// showExtra are the later moments an ability is worth a picture at, after
// its press (M4): the 爆肝 that follows 通宵加班's 7 s, the revision zone
// heating up, the 限時動態 return (pressed showReturn after the cast) and
// the cardboard chairman standing through its life, and so on.
var showExtra = map[[2]int][]time.Duration{
	{int(kit.CharEngineer), 2}:  {3 * time.Second, 7400 * time.Millisecond},         // the glow, then 爆肝
	{int(kit.CharAccount), 1}:   {2500 * time.Millisecond},                          // the ledger mat in use
	{int(kit.CharAccount), 2}:   {2500 * time.Millisecond},                          // the marks bleeding
	{int(kit.CharDesigner), 1}:  {2500 * time.Millisecond, 3500 * time.Millisecond}, // the zone at 第29版, 最終版？
	{int(kit.CharDesigner), 2}:  {900 * time.Millisecond},                           // the logo about to land
	{int(kit.CharLegal), 0}:     {900 * time.Millisecond},                           // 傳票送達
	{int(kit.CharLegal), 2}:     {2500 * time.Millisecond},                          // the no-cast circle
	{int(kit.CharMarketing), 1}: {1600 * time.Millisecond, 1900 * time.Millisecond}, // the return
	{int(kit.CharPM), 2}:        {2 * time.Second},                                  // banners over the team
	{int(kit.CharSecretary), 1}: {2500 * time.Millisecond},                          // the calendar page carried
	{int(kit.CharSecretary), 2}: {2500 * time.Millisecond},                          // the chairman standing
}

// The worst fight with effects, by seat (blue the even seats): since M4
// the six 社畜 whose looks weigh most in view's TestEffectBudget (行銷,
// 主管, 秘書, 設計師, 法務, then 業務 for a second melee one), melee and
// ranged on both sides. M3's six melee 社畜 are -pick 主管,客服,業務,總務,實習生,稽核.
var worstCast = []kit.CharID{kit.CharManager, kit.CharMarketing, kit.CharDesigner, kit.CharSecretary,
	kit.CharLegal, kit.CharSales}

// worstFiller is -scene teamfight-worst's host side: the teamfight's
// minions, every 社畜 raised to level 8 so ability 3 is in the fight and
// made whole when low (so all six stay in view, casting), and,
// every worstEvery tenths, a 社畜 knocked or pulled out of the melee (the
// centre driver walks straight, so a block between can hold it) put back
// on its spot through phys.
func worstFiller() func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
	fill, last := teamfight(), -1
	foot := world.FootOf(world.KindHero)
	return func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
		fill(m, p)
		s := rules.StateOf(m)
		if s == nil || p.Phase != rules.PhaseFight {
			return
		}
		back, bumped := int(p.Clock)/worstEvery != last, false
		last = int(p.Clock) / worstEvery
		for i := range int(s.NHeroes) {
			h := &s.Heroes[i]
			h.Level = max(h.Level, 8)
			if !h.Dead && h.HP < h.MaxHP*worstLow {
				h.HP = h.MaxHP // nobody falls: all six stay in the fight, casting
			}
			if !back || !h.Body.Live() || h.Dead || h.Forced.Left > 0 || h.Cast.On {
				continue
			}
			if world.DistPx(h.Body.Pos(), world.PX(world.WorldW/2, world.WorldH/2)) > worstOut {
				if !bumped {
					s.Tick++ // phys allows one move a body a tick: the put-back is a tick of its own (as proof's scenes)
					bumped = true
				}
				at := centreSpot(game.SeatID(i))
				s.Space.Place(&h.Body, at, s.Space.PlaceNear(world.LayerWalk, foot, at, at), s.Tick)
			}
		}
	}
}

// A 社畜 further than worstOut px from the centre is put back every
// worstEvery tenths of a second.
const (
	worstOut   = 240
	worstEvery = 30
	worstLow   = 0.35 // a 社畜 below this share of its health is made whole
)

// CentreCaster is Centre with every ability pressed as soon as the picture
// shows it ready: the bench's worst fight, every seat casting at
// 宵夜圓環 in seat 0's view.
func CentreCaster(seat game.SeatID) devdrive.Driver {
	return &centreCaster{at: Centre(seat)}
}

type centreCaster struct {
	at    devdrive.Driver
	frame int
	keys  abilityKeys
}

// casterGap is how often (frames) a ready key is pressed: a press is an
// edge, so it is let go between presses, and the three keys take turns.
const casterGap = 12

func (d *centreCaster) Next(p *rules.Picture, me game.SeatID) rules.Input {
	in := d.at.Next(p, me)
	h, ok := alive(p, me)
	if !ok {
		return in
	}
	d.frame++
	d.keys.press(&in, h, d.frame)
	return in
}
