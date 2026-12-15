package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The bench's set scene, -scene teamfight: the worst fight of M2 on screen.
// Every seat walks down 中路 to 宵夜圓環 and fights there (the centre driver),
// and the host keeps the minion cap of the whole map (9 per lane per team,
// 54 in all) alive on 中路 in a melee round the roundabout: as many minions
// as the rules allow anywhere, all in view at once (the side lanes' own
// waves walk on, off screen). The minions are added between host
// Steps through the host's own AddMinion, so they are spawned through phys
// like any wave and the ghost check covers them; only where they stand is
// staged. This is a dev bench, never a way to play.

// sceneCap is how many minions each team keeps in the scene: the map's cap.
const sceneCap = 27

// sceneRing is how far round the roundabout's centre the minions are put.
const sceneRing = 150.0 // px

// teamfight is the filler devplay's host runs after every Step.
func teamfight() func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
	n := 0
	return func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
		s := rules.StateOf(m)
		if s == nil || p.Phase != rules.PhaseFight {
			return
		}
		cx, cy := float64(world.WorldW)/2, float64(world.WorldH)/2
		for _, t := range [2]world.Team{world.TeamBlue, world.TeamRed} {
			for have := s.MinionsOn(t, world.LaneMid); have < sceneCap; have++ {
				n++
				a := float64(n) * 2.39996 // the golden angle: spread round the ring
				side := 1.0
				if t == world.TeamRed {
					side = -1
				}
				x := cx + side*40 + math.Cos(a)*sceneRing*0.7
				y := cy + math.Sin(a)*sceneRing*0.45
				k := world.KindDispatch
				if n%3 == 0 {
					k = world.KindTemp
				}
				s.AddMinion(t, world.LaneMid, k, world.PX(x, y))
			}
		}
	}
}

// siege is the filler of -scene siege, a look at a building under attack:
// the host keeps a squad of blue 派遣人員 at red's 中路 營業所 (spawned
// through phys, on the lane, a little west of it), so it is hit all the
// time, fires back, and its locked 分公司 stands just behind it.
//
// With drain (-scene hq) red's 總公司, once open, also loses hqDrain of its
// health every 3 s down to 1, so the squad finishes it within a couple of
// minutes and the match ends by its fall: the squad alone dies to its fire
// before then. Only the health is touched, never a position.
func siege(x, y float64, drain bool) func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
	n := 0
	var squad []uint16 // the ids the scene added
	return func(m game.RealtimeMatch[rules.Picture, rules.Input, rules.Event], p *rules.Picture) {
		s := rules.StateOf(m)
		every, size, kind := 180, siegeSquad, world.KindDispatch
		if drain {
			// the 總公司 fires on it: kept fuller, and 工讀生, whose reach
			// gets at its box from the plaza
			every, size, kind = 60, hqSquad, world.KindTemp
		}
		if s == nil || p.Phase != rules.PhaseFight || p.Tick%uint32(every) != 0 {
			return
		}
		if drain {
			hq := world.HQ(world.TeamRed)
			if b := &s.Bldg[hq]; !b.Locked && !b.Fallen {
				b.HP = max(1, b.HP-b.MaxHP*hqDrain*float64(every)/180)
				for j := range s.Minions { // squad minions added off the lane stand idle: strike for them
					if m := &s.Minions[j]; slices.Contains(squad, uint16(m.ID)) {
						s.MinionStrike(j, bldgUnit(m.ID, hq))
					}
				}
			}
		}
		squad = living(p, squad)
		for len(squad) < size {
			n++
			id := s.AddMinion(world.TeamBlue, world.LaneMid, kind, world.PX(x-float64(n%3)*20, y+float64(n%4)*14))
			squad = append(squad, uint16(id))
		}
	}
}

// bldgUnit is building i's unit id (sim's 16 + i, architecture 2.6) in
// like's type, which devplay may not name (it does not import sim).
func bldgUnit[T ~uint16](like T, i int) T { return T(16 + i) }

// living is the ids of ids still pictured.
func living(p *rules.Picture, ids []uint16) []uint16 {
	keep := ids[:0]
	for _, id := range ids {
		for i := range p.NMinions() {
			if p.Minion(i).ID == id {
				keep = append(keep, id)
				break
			}
		}
	}
	return keep
}

// Where -scene siege's squad is put (map px: west of red's 中路 營業所 at
// 1632..1696 x 544..640), where -scene hq's (on red's base plaza, south-west
// of its 總公司 at 2332..2436 x 104..248), and how many the squad keeps.
const (
	siegeX, siegeY = 1560.0, 580.0
	hqX, hqY       = 2290.0, 280.0
	siegeSquad     = 6
	hqDrain        = 0.05 // of its health every 3 s
	hqSquad        = 10
)

// sceneDefaults are the flags a scene implies: teamfight, every seat
// holding a spot at 宵夜圓環 and the cast given at once; siege, the blue seats pushing 中路; hq, the
// same with the squad at red's 總公司 from 15:00, so the match ends by its fall.
func sceneDefaults(o *opts) {
	switch o.scene {
	case "teamfight":
		o.skipPick = true
		o.drive = "centre"
		if o.self == "keys" {
			o.self = "centre"
		}
	case "teamfight-worst":
		o.skipPick, o.seats = true, 6
		o.drive = "centre-caster"
		if o.self == "keys" {
			o.self = "centre-caster"
		}
		if o.pick == "" {
			o.pick = charList(worstCast)
		}
	case "abilities":
		o.skipPick, o.seats = true, 4
		o.drive = "stand"
		if o.self == "keys" {
			o.self = "showcase"
		}
	case "camps":
		o.skipPick = true
		o.drive = "stand"
		if o.self == "keys" {
			o.self = "campshow"
		}
		if o.pick == "" {
			o.pick = charList(campCast)
		}
		if o.start == 0 {
			o.start = time.Minute // the camps appear at 1:00
		}
	case "campfight":
		o.skipPick, o.seats = true, 6
		o.drive = "camp-caster"
		if o.self == "keys" {
			o.self = "camp-caster"
		}
		if o.pick == "" {
			o.pick = charList(worstCast)
		}
		if o.start == 0 {
			o.start = time.Minute
		}
	case "siege", "hq":
		o.skipPick = o.pickWait == 0 // with -pick-wait the picks are made on the pick screen
		o.drive = "push"
		if o.self == "keys" {
			o.self = "push"
		}
		if o.scene == "hq" && o.start == 0 {
			o.start = 15 * time.Minute // every 總公司 open from 15:00
		}
	}
}

// charList is cs as a -pick list.
func charList(cs []kit.CharID) string {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = kit.Get(c).Key
	}
	return strings.Join(names, ",")
}

// overReport is the line devplay ends a finished match with: how long it
// took in match time and how it ended.
func (a *app) overReport() string {
	over, clock, res := a.ghosts.ended()
	if over == 0 {
		return "devplay: left the match before it ended"
	}
	play := time.Duration(over) * time.Second / time.Duration(a.tps)
	fight := time.Duration(clock) * time.Second / 10
	how := "?"
	if r, err := rules.DecodeResult(res); err == nil {
		how = fmt.Sprintf("winner %q by %s at %d:%02d, MVP seat %d", r.Winner, r.Reason, r.Seconds/60, r.Seconds%60, r.MVP)
	}
	msg := fmt.Sprintf("devplay: the match is over after %d host ticks = %v of match time (fight clock %d:%02d): %s",
		over, play.Round(time.Second/10), int(fight.Minutes()), int(fight.Seconds())%60, how)
	if a.o.ghostcheck {
		msg += fmt.Sprintf("\n  ghost check: no body inside a solid; host CheckSolid every tick; pictured units checked: %s", a.ghosts.pics.summary())
	}
	return msg
}
