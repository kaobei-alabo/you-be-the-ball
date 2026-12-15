package devdrive

import (
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Duel fights another player: it walks out along lane (0 上路, 1 中路,
// 2 下路) holding Attack, like Lane, until the foe's 社畜 is within 320 px;
// then it walks straight at the foe and keeps holding Attack, so auto-aim
// strikes it once in reach (or whatever else is nearer). While the foe is
// dead or away it stands where it is, still holding Attack. Two Duels on
// one lane meet near its middle and fight it out.
func Duel(lane int, foe game.SeatID) Driver {
	return &duel{lane: Lane(lane).(*laneDriver), foe: foe}
}

type duel struct {
	lane *laneDriver
	foe  game.SeatID
	seen bool // the foe has been in sight: from then on never walk on alone
}

func (d *duel) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := own(p, me)
	if !ok {
		return rules.Input{}
	}
	at := pxPt(h.X, h.Y)
	f, alive := own(p, d.foe)
	if !alive {
		if d.seen {
			return rules.Input{Attack: true}
		}
		return d.walkOut(p, me)
	}
	there := pxPt(f.X, f.Y)
	dist := world.DistPx(at, there)
	if dist > duelSight && !d.seen {
		return d.walkOut(p, me)
	}
	d.seen = true
	if dist <= duelClose {
		return rules.Input{Attack: true}
	}
	return with(rules.Input{Attack: true}, dirToward(at, there))
}

// walkOut is the lane walk with Attack held and no ability presses.
func (d *duel) walkOut(p *rules.Picture, me game.SeatID) rules.Input {
	in := d.lane.Next(p, me)
	in.Ab1, in.Ab2, in.Ab3 = false, false, false
	return in
}
