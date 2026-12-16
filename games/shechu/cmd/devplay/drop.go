package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/bot"
)

// -drop pulls one driven guest out of the match and puts it back: its
// link is closed at the given time (the host sees the seat leave, and
// after bot's grace a computer player takes the seat over: 「○○ 斷線，電腦
// 代打」, the seat's name marked 「（代打）」), and after the given length
// it dials again on a new link as the same peer, as a player whose Wi-Fi
// came back would: the computer stops at once (「○○ 回來了」). This is how
// a dropped and returning player is seen on screen.

// dropPlan is one -drop: seat n at a time (a match time or a time into a
// phase, as -shot-at reads it) for a length of host time.
type dropPlan struct {
	on   bool
	seat game.SeatID
	at   shotAt
	long time.Duration

	outAt int     // host tick the link was closed; 0 not yet
	back  bool    // it has dialled again
	dv    *driven // the seat while it is out
	stood bool    // the window's picture has shown its stand-in
}

// parseDrop reads -drop "seat@when/for", e.g. "1@fight+20s/12s".
func parseDrop(s string, seats int) (dropPlan, error) {
	if s == "" {
		return dropPlan{}, nil
	}
	seat, rest, ok1 := strings.Cut(s, "@")
	when, long, ok2 := strings.Cut(rest, "/")
	n, err := strconv.Atoi(seat)
	if !ok1 || !ok2 || err != nil || n < 1 || n >= seats {
		return dropPlan{}, fmt.Errorf("-drop %q: seat@when/for with a driven seat 1..%d, e.g. 1@fight+20s/12s", s, seats-1)
	}
	at, err := parseShot(when)
	if err != nil || at.result {
		return dropPlan{}, fmt.Errorf("-drop %q: bad time %q", s, when)
	}
	d, err := time.ParseDuration(long)
	if err != nil {
		return dropPlan{}, fmt.Errorf("-drop %q: %w", s, err)
	}
	return dropPlan{on: true, seat: game.SeatID(n), at: at, long: d}, nil
}

// dropStep closes the planned seat's link when it is due and dials it again
// once its time out is over; it is called every window frame.
func (a *app) dropStep() {
	p := &a.drop
	if !p.on {
		return
	}
	a.watchStandIn()
	if p.back {
		return
	}
	t := a.ticks()
	if p.outAt == 0 {
		if !p.at.due(t, a.tps, 0, a.ghosts.phase) {
			return
		}
		for i, d := range a.seats {
			if d.seat == p.seat {
				_ = d.g.Close()
				p.dv, p.outAt = d, max(t, 1)
				a.seats = append(a.seats[:i], a.seats[i+1:]...)
				fmt.Printf("devplay: seat %d left at host tick %d\n", p.seat, t)
				return
			}
		}
		return
	}
	if t-p.outAt >= int(p.long.Seconds()*float64(a.tps)) {
		p.back = true
		fmt.Printf("devplay: seat %d dials again at host tick %d\n", p.seat, t)
		go a.join(a.setup.Seats[p.seat], p.dv.d)
	}
}

// watchStandIn says when the window's picture shows the dropped seat's
// stand-in start and stop (bot.FlagStandIn), with the host tick.
func (a *app) watchStandIn() {
	p := &a.drop
	v := a.view()
	if v == nil || p.outAt == 0 {
		return
	}
	pic := v.Picture()
	if int(p.seat) >= len(pic.Heroes) {
		return
	}
	on := pic.Heroes[p.seat].Flags&bot.FlagStandIn != 0
	if on != p.stood {
		p.stood = on
		what := "a computer stands in for it"
		if !on {
			what = "it plays its own seat again"
		}
		fmt.Printf("devplay: seat %d: %s at host tick %d\n", p.seat, what, a.ticks())
	}
}
