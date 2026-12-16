package main

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// devplay's own scripted seats, beside devdrive's: a lane player that
// walks with its own wave, and a picker that waits for each press to show
// before the next, so it never overshoots when pictures arrive late (a
// guest at -speed 8 sees the grid several ticks behind).

// Wave holds Attack and walks its lane a little behind the front of its
// own team's minions there, so it reaches the enemy with its wave: both
// waves and their 社畜 meet at 宵夜街, and a lane whose wave wins is
// pushed tower by tower. With no minion of its own on the lane it waits
// near its own end of the lane.
func Wave(lane int, team world.Team) devdrive.Driver {
	return &wave{l: &world.Get().Lanes[max(0, min(lane, 2))], lane: int8(lane), team: team}
}

type wave struct {
	l    *world.Lane
	lane int8
	team world.Team
	low  bool // hurt: going home to heal at its 總公司
}

// The wave player's numbers (px along the lane).
const (
	waveBehind   = 60   // how far behind the front of its wave a ranged 社畜 walks
	waveAhead    = 12   // how far past it a melee one does
	waveWait     = 0.22 // with no wave, it waits this share of the lane from its own end
	waveBand     = 150  // a minion this far off the line is not on the lane
	waveNear     = 16   // close enough to its point to stand
	waveBack     = 140  // how far it steps back out of a tower's range
	waveTowerPad = 24   // px of margin round a tower's range
	waveLow      = 0.3  // below this share of its HP it goes home …
	waveHealed   = 0.9  // … until it is back above this
	waveHomeR    = 60   // near enough to its 總公司 to heal
)

func (d *wave) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := alive(p, me)
	if !ok {
		return rules.Input{}
	}
	way := 1.0 // blue walks from the lane's start, red from its end
	if d.team == world.TeamRed {
		way = -1
	}
	goal := d.l.Len * waveWait
	if way < 0 {
		goal = d.l.Len - goal
	}
	if front, ok := d.front(p, way); ok {
		behind := float64(waveBehind) // a thrower keeps behind its wave …
		if h.Char >= 0 && kit.Get(kit.CharID(h.Char)).Melee {
			behind = -waveAhead // … a melee 社畜 steps up to its front to reach anything
		}
		goal = front - way*behind
	}
	at := world.Pt{X: int32(h.X) * world.Sub, Y: int32(h.Y) * world.Sub}
	share := float64(h.HP) / float64(max(h.MaxHP, 1))
	switch {
	case share < waveLow:
		d.low = true
	case share > waveHealed:
		d.low = false
	}
	if d.low {
		return d.home(at)
	}
	if along, _ := d.l.Project(at); d.exposed(p, at) {
		goal = along - way*waveBack // under an enemy tower with no minion of its own to take the fire
	}
	pt, _ := d.l.At(max(0, min(goal, d.l.Len)))
	in := rules.Input{Attack: true}
	if world.DistPx(at, pt) > waveNear {
		dir := toward(at, pt)
		in = devdrive.Dir(dir)
		in.Attack = true
	}
	return in
}

// home walks to its own 總公司, where it heals.
func (d *wave) home(at world.Pt) rules.Input {
	w := world.Get()
	b := w.Buildings[world.HQ(d.team)].Box
	tx, ty := float64(b.X0+b.X1)/2/world.Sub, float64(b.Y0+b.Y1)/2/world.Sub
	if world.DistToBoxPx(at, b) < waveHomeR {
		return rules.Input{Attack: true}
	}
	in := devdrive.Dir(toward(at, world.PX(tx, ty)))
	in.Attack = true
	return in
}

// exposed is whether the 社畜 at at stands in an enemy building's range
// with no minion of its own there for the building to shoot first.
func (d *wave) exposed(p *rules.Picture, at world.Pt) bool {
	w := world.Get()
	for i := range w.Buildings {
		b := &w.Buildings[i]
		if b.Team == d.team || p.Building(i).Fallen || world.DistToBoxPx(at, b.Box) > b.Range+waveTowerPad {
			continue
		}
		covered := false
		for j := range p.NMinions() {
			r := p.Minion(j)
			if r.Team == d.team && world.DistToBoxPx(world.Pt{X: int32(r.X) * world.Sub, Y: int32(r.Y) * world.Sub}, b.Box) < b.Range {
				covered = true
				break
			}
		}
		if !covered {
			return true
		}
	}
	return false
}

// front is how far along the lane the most advanced own minion is.
func (d *wave) front(p *rules.Picture, way float64) (float64, bool) {
	best, ok := 0.0, false
	for i := range p.NMinions() {
		r := p.Minion(i)
		if r.Team != d.team {
			continue
		}
		along, off := d.l.Project(world.Pt{X: int32(r.X) * world.Sub, Y: int32(r.Y) * world.Sub})
		if math.Abs(off) > waveBand {
			continue
		}
		if !ok || along*way > best*way {
			best, ok = along, true
		}
	}
	return best, ok
}

// toward is the one of the 8 directions nearest the way from a to b.
func toward(a, b world.Pt) int {
	ang := math.Atan2(-float64(b.Y-a.Y), float64(b.X-a.X))
	return (int(math.Round(ang/(math.Pi/4))) + 8) % 8
}

// alive is the seat's 社畜 in the fight, if it is in play.
func alive(p *rules.Picture, me game.SeatID) (rules.HeroPic, bool) {
	if p == nil || int(me) >= len(p.Heroes) || p.Phase != rules.PhaseFight {
		return rules.HeroPic{}, false
	}
	h := p.Heroes[me]
	return h, h.Char >= 0 && h.Flags&(rules.HeroAway|rules.HeroDead) == 0
}

// patientPicker moves its pick cursor to its 社畜 one press at a time,
// pressing again only once the picture shows the last press, then locks.
func patientPicker(c kit.CharID) devdrive.Driver { return &patient{want: int8(c), last: -2} }

type patient struct {
	want  int8
	last  int8 // the cursor when it last pressed (-2: never)
	wait  int  // frames since then
	press bool // a key was held last frame: release before the next press
}

func (k *patient) Next(p *rules.Picture, me game.SeatID) rules.Input {
	if p == nil || p.Phase != rules.PhasePick || int(me) >= len(p.Pick) || p.Pick[me].Locked {
		return rules.Input{}
	}
	cur := p.Pick[me].Cursor
	k.wait++
	if k.press {
		k.press = false
		return rules.Input{}
	}
	if cur == k.last && k.wait < patientWait {
		return rules.Input{} // the last press is not in the picture yet
	}
	k.last, k.wait, k.press = cur, 0, true
	const cols = 7 // the pick grid (sim.PickCols)
	switch {
	case cur < 0:
		return rules.Input{Right: true} // the first press only shows the cursor
	case cur/cols != k.want/cols:
		return rules.Input{Down: true} // up and down both switch rows
	case cur%cols < k.want%cols:
		return rules.Input{Right: true}
	case cur%cols > k.want%cols:
		return rules.Input{Left: true}
	}
	return rules.Input{Attack: true}
}

// patientWait is how many frames a press may take to show before the
// picker tries again (a press refused, or lost).
const patientWait = 90

// Centre walks to its own spot round 宵夜圓環, the middle of the map, and
// holds Attack there: the bench's teamfight, where every seat fights in one
// place and the camera of seat 0 sees all of it.
func Centre(seat game.SeatID) devdrive.Driver {
	return &centre{at: centreSpot(seat)}
}

// centreSpot is seat's own spot round 宵夜圓環.
func centreSpot(seat game.SeatID) world.Pt {
	a := float64(seat) * math.Pi / 3
	return world.PX(world.WorldW/2+centreR*math.Cos(a), world.WorldH/2+centreR*0.6*math.Sin(a))
}

// centreR is how far from the middle the seats' spots are (px).
const centreR = 70.0

type centre struct{ at world.Pt }

func (d *centre) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := alive(p, me)
	if !ok {
		return rules.Input{}
	}
	at := world.Pt{X: int32(h.X) * world.Sub, Y: int32(h.Y) * world.Sub}
	if world.DistPx(at, d.at) <= waveNear {
		return rules.Input{Attack: true}
	}
	in := devdrive.Dir(toward(at, d.at))
	in.Attack = true
	return in
}
