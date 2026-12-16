package proof

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// failTB is a testing.TB whose Fatal ends the run's goroutine and keeps
// the message, so a test can see that Run failed and why.
type failTB struct {
	testing.TB
	msg string
}

func (f *failTB) Helper() {}

func (f *failTB) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func (f *failTB) Fatal(args ...any) {
	f.msg = fmt.Sprint(args...)
	runtime.Goexit()
}

// runBroken is Run with the canary hooks set, on its own goroutine; it
// returns Run's failure message, "" if it passed.
func runBroken(t *testing.T, host func(int, *sim.State), pic func(int, *rules.Picture)) string {
	t.Helper()
	canary.host, canary.pic = host, pic
	defer func() { canary.host, canary.pic = nil, nil }()
	f := &failTB{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(f, RunConfig{Seats: 2, Picks: Cast(2), Seed: 1, Ticks: 600, Drivers: func(game.SeatID) devdrive.Driver { return devdrive.Chaos(3) }})
	}()
	<-done
	return f.msg
}

// breakAt is the tick the canaries strike: well into the fight.
const breakAt = 400

// TestRunCatchesABodyInASolid: a host body inside a solid (the copier's
// box turned on over a 社畜) fails Run with the tick and the unit.
func TestRunCatchesABodyInASolid(t *testing.T) {
	msg := runBroken(t, func(tick int, s *sim.State) {
		if tick == breakAt {
			b := world.FootOf(world.KindHero).Box(s.Heroes[0].Body.Pos())
			s.Space.SetDynamic(0, b, true)
		}
	}, nil)
	if !strings.Contains(msg, "tick") || !strings.Contains(msg, "unit 1") {
		t.Errorf("Run did not report the body inside a solid with its tick and unit: %q", msg)
	}
}

// TestRunCatchesAPicturedPointInASolid: a Picture that puts a 社畜 inside
// the blue 總公司 fails Run, naming the tick and the seat.
func TestRunCatchesAPicturedPointInASolid(t *testing.T) {
	box := world.Get().Buildings[world.HQ(world.TeamBlue)].Box
	msg := runBroken(t, nil, func(tick int, p *rules.Picture) {
		if tick == breakAt {
			p.Heroes[0].X, p.Heroes[0].Y = int16((box.X0+box.X1)/2/world.Sub), int16((box.Y0+box.Y1)/2/world.Sub)
		}
	})
	if want := fmt.Sprintf("tick %d: seat 0 pictured", breakAt+1); !strings.Contains(msg, want) {
		t.Errorf("Run's message %q does not say %q", msg, want)
	}
}

// TestRunCatchesADecoyPicturedInASolid: a decoy record inside the blue
// 總公司 fails Run, naming the tick (the guard reads Picture.Zones too).
func TestRunCatchesADecoyPicturedInASolid(t *testing.T) {
	box := world.Get().Buildings[world.HQ(world.TeamBlue)].Box
	msg := runBroken(t, nil, func(tick int, p *rules.Picture) {
		if tick == breakAt {
			p.Zones = append(p.Zones, rules.ZonePic{Kind: rules.ZoneKindDecoy, Owner: 0,
				X: int16((box.X0 + box.X1) / 2 / world.Sub), Y: int16((box.Y0 + box.Y1) / 2 / world.Sub), HP: 350})
		}
	})
	if want := fmt.Sprintf("tick %d: decoy of seat 0 pictured", breakAt+1); !strings.Contains(msg, want) {
		t.Errorf("Run's message %q does not say %q", msg, want)
	}
}

// TestRunCatchesALerpThroughASolid: two pictures in a row, each point
// free, whose straight line crosses the blue 總公司 (what a guest would
// lerp through) fail Run with the tick and the seat.
func TestRunCatchesALerpThroughASolid(t *testing.T) {
	w := world.Get()
	box := w.Buildings[world.HQ(world.TeamBlue)].Box
	f := world.FootOf(world.KindHero)
	sp := phys.NewSpace(w)
	a, b, ok := across(sp, box, f)
	if !ok {
		t.Fatal("no two free spots facing each other across the 總公司")
	}
	put := func(h *rules.HeroPic, at world.Pt) { h.X, h.Y = int16(at.X/world.Sub), int16(at.Y/world.Sub) }
	msg := runBroken(t, nil, func(tick int, p *rules.Picture) {
		// A warp into a first (no lerp to it), then b with the same warp:
		// only the lerp a → b breaks the rule.
		switch tick {
		case breakAt:
			put(&p.Heroes[0], a)
			p.Heroes[0].Warp++
		case breakAt + 1:
			put(&p.Heroes[0], b)
			p.Heroes[0].Warp++
		}
	})
	if want := fmt.Sprintf("tick %d: seat 0 lerps", breakAt+2); !strings.Contains(msg, want) {
		t.Errorf("Run's message %q does not say %q", msg, want)
	}
}

// across is two free whole-pixel spots for foot f on opposite sides of
// box, level with each other (west and east, or north and south).
func across(sp *phys.Space, box world.Box, f world.Foot) (a, b world.Pt, ok bool) {
	free := func(p world.Pt) bool { return sp.Free(world.LayerWalk, f, p) }
	for y := box.Y0; y < box.Y1; y += world.Sub {
		a, b = world.Pt{X: box.X0 - f.HW - world.Sub, Y: y}, world.Pt{X: box.X1 + f.HW + world.Sub, Y: y}
		if free(a) && free(b) {
			return a, b, true
		}
	}
	for x := box.X0; x < box.X1; x += world.Sub {
		a, b = world.Pt{X: x, Y: box.Y0 - f.HH - world.Sub}, world.Pt{X: x, Y: box.Y1 + f.HH + world.Sub}
		if free(a) && free(b) {
			return a, b, true
		}
	}
	return a, b, false
}
