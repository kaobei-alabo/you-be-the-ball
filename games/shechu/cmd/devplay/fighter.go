package main

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Fighter is a scripted seat that plays its 社畜 the way its kind is meant
// to be played, for every one of the 14 (M4): it walks 中路 with its own
// wave until an enemy 社畜 is in sight, then fights it, holding Attack and
// pressing every ability as soon as the picture shows it ready (and going
// back to a 限時動態 marker a second or so later). A melee 社畜 closes in;
// a ranged one keeps at about its attack reach, stepping back when the
// enemy comes too near and sideways now and then; a support keeps beside
// its nearest teammate on the side away from the enemy, and fights from
// there. Every seat on 中路 makes a 3v3 brawl with mixed melee and ranged
// 社畜 at 宵夜街. Scripted keys for screenshots and soaks, never a computer
// player.
func Fighter(seat game.SeatID) devdrive.Driver {
	t := world.Team(seat % 2) // the default 分隊 (輪流) puts even seats in blue
	return &fighter{team: t, walk: Wave(int(world.LaneMid), t), seed: uint32(seat)*2654435761 + 1}
}

type fighter struct {
	team   world.Team
	walk   devdrive.Driver
	seed   uint32
	frame  int
	strafe int // the way it is stepping sideways, while left > 0
	left   int
	keys   abilityKeys
}

// The fighter's numbers (map px and frames).
const (
	fighterSight   = 400.0 // an enemy 社畜 this near is fought
	fighterMelee   = 0.8   // a melee 社畜 closes to this share of its reach
	fighterRange   = 0.85  // a ranged one keeps at this share of its reach …
	fighterTooNear = 0.55  // … and steps back inside this share
	fighterSlack   = 10.0  // px either side of its distance it does not mind
	fighterBeside  = 60.0  // a support stays this near its teammate …
	fighterBehind  = 40.0  // … this far on the side away from the enemy
	fighterStrafe  = 80    // one time in this many frames it steps sideways …
	fighterSteps   = 20    // … for this many frames
)

func (d *fighter) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := alive(p, me)
	if !ok {
		return rules.Input{}
	}
	d.frame++
	at := pxPt(h.X, h.Y)
	foe, ok := nearestHero(p, me, at, false)
	if !ok || world.DistPx(at, foe) > fighterSight {
		in := d.walk.Next(p, me)
		d.keys.reset()
		return in
	}
	ch := kit.Get(kit.CharID(h.Char))
	in := rules.Input{Attack: true}
	switch {
	case ch.Melee:
		if world.DistPx(at, foe) > ch.Atk.Reach*fighterMelee {
			in = dirIn(in, toward(at, foe))
		}
	case ch.Support:
		in = d.support(p, me, in, at, foe, ch)
	default:
		in = d.ranged(in, at, foe, ch)
	}
	d.keys.press(&in, h, d.frame)
	return in
}

// ranged keeps at about its attack reach from foe.
func (d *fighter) ranged(in rules.Input, at, foe world.Pt, ch *kit.Char) rules.Input {
	dist, want := world.DistPx(at, foe), ch.Atk.Reach*fighterRange
	switch {
	case dist > want+fighterSlack:
		return dirIn(in, toward(at, foe))
	case dist < ch.Atk.Reach*fighterTooNear:
		return dirIn(in, toward(foe, at)) // straight away from it
	case d.left > 0:
		d.left--
		return dirIn(in, d.strafe)
	case d.roll(fighterStrafe):
		side := 2 // a quarter turn either way from the enemy
		if d.roll(2) {
			side = 6
		}
		d.strafe, d.left = (toward(at, foe)+side)%8, fighterSteps
	}
	return in
}

// support keeps beside its nearest teammate, away from the enemy, and
// fights from there like a ranged 社畜; with no teammate it is one.
func (d *fighter) support(p *rules.Picture, me game.SeatID, in rules.Input, at, foe world.Pt, ch *kit.Char) rules.Input {
	mate, ok := nearestHero(p, me, at, true)
	if !ok {
		return d.ranged(in, at, foe, ch)
	}
	away := unitPx(foe, mate)
	spot := mate.Add(world.PX(away[0]*fighterBehind, away[1]*fighterBehind))
	if world.DistPx(at, spot) > fighterBeside {
		return dirIn(in, toward(at, spot))
	}
	return d.ranged(in, at, foe, ch)
}

// roll is true one time in n, from the fighter's own sequence (so a run
// with the same seed is the same run).
func (d *fighter) roll(n int) bool {
	d.seed = d.seed*1664525 + 1013904223
	return int(d.seed>>16)%n == 0
}

// abilityKeys presses every ability the picture shows ready, one key every
// casterGap/3 frames in turn (each press an edge), and goes back to a
// 限時動態 marker returnDelay frames after it is first pictured.
type abilityKeys struct {
	recast int // the frame the marker was first seen, or 0
}

// returnDelay is how many frames after the cast a 限時動態 return comes.
const returnDelay = 70

func (k *abilityKeys) reset() { k.recast = 0 }

func (k *abilityKeys) press(in *rules.Input, h rules.HeroPic, frame int) {
	keys := [3]*bool{&in.Ab1, &in.Ab2, &in.Ab3}
	ch := kit.Get(kit.CharID(max(h.Char, 0)))
	waiting := h.Flags&rules.HeroRecast != 0
	if !waiting {
		k.recast = 0
	} else if k.recast == 0 {
		k.recast = frame
	}
	for i, key := range keys {
		due := frame%casterGap == i*casterGap/3
		*key = h.CD[i] == 0 && due
		if waiting && ch.Ab[i].Recast != nil {
			*key = due && frame-k.recast >= returnDelay
		}
	}
}

// nearestHero is the nearest living 社畜 of the other team (or, with
// mates, of its own, not itself) to at.
func nearestHero(p *rules.Picture, me game.SeatID, at world.Pt, mates bool) (world.Pt, bool) {
	best, bd, ok := world.Pt{}, math.Inf(1), false
	for i, h := range p.Heroes {
		same := i%2 == int(me)%2
		if i == int(me) || same != mates || h.Char < 0 || h.Flags&(rules.HeroAway|rules.HeroDead) != 0 {
			continue
		}
		q := pxPt(h.X, h.Y)
		if d := world.DistPx(at, q); d < bd {
			best, bd, ok = q, d, true
		}
	}
	return best, ok
}

// pxPt is a picture's whole-pixel point.
func pxPt(x, y int16) world.Pt { return world.Pt{X: int32(x) * world.Sub, Y: int32(y) * world.Sub} }

// unitPx is the unit vector from a to b in map px (zero when they meet).
func unitPx(a, b world.Pt) [2]float64 {
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	l := math.Hypot(dx, dy)
	if l == 0 {
		return [2]float64{}
	}
	return [2]float64{dx / l, dy / l}
}

// dirIn is in with the arrows of direction d held.
func dirIn(in rules.Input, d int) rules.Input {
	k := devdrive.Dir(d)
	in.Up, in.Down, in.Left, in.Right = k.Up, k.Down, k.Left, k.Right
	return in
}
