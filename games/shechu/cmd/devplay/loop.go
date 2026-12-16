package main

import (
	"fmt"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/screen"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Update runs one frame of every seat: the screenless host (-as guest),
// the window's Scene with the keyboard or its driver, then the driven
// guests; then the ghost check, the run length and the benchmark.
func (a *app) Update() error {
	if a.bench != nil {
		defer func(t0 time.Time) { a.bench.update(time.Since(t0)) }(time.Now())
	}
	if a.stopped {
		return ebiten.Termination
	}
	if a.err != nil {
		return ebiten.Termination
	}
	if a.host != nil {
		in := a.hostDrv.Next(&a.hostPic, 0)
		a.hostPic, _, _, _ = a.host.Frame(in)
	}
	a.takeJoins()
	if over, _, _ := a.ghosts.ended(); over > 0 {
		a.afterOver++
	}
	if a.scene != nil {
		_ = a.scene.Update(a.windowKeys())
		if _, done := a.scene.Done(); done {
			a.stop(0, a.overReport())
			return nil
		}
	}
	for _, d := range a.seats {
		in := d.d.Next(d.picOrNil(), d.seat)
		if p, _, ok, _, _, err := d.g.Frame(in); ok {
			d.pic, d.have = p, true
		} else if err != nil && a.err == nil {
			a.err = fmt.Errorf("seat %d: %w", d.seat, err)
		}
	}
	a.dropStep()
	a.check()
	return nil
}

// takeJoins picks up guests that have joined, and the window's own seat
// with -as guest.
func (a *app) takeJoins() {
	for {
		select {
		case d := <-a.joinCh:
			if d.err != nil {
				a.err = fmt.Errorf("seat %d could not join: %w", d.seat, d.err)
				return
			}
			a.seats = append(a.seats, d)
		case j := <-a.sceneCh:
			if j.err != nil {
				a.err = fmt.Errorf("the window's seat could not join: %w", j.err)
				return
			}
			a.scene = j.s
		default:
			return
		}
	}
}

func (d *driven) picOrNil() *rules.Picture {
	if !d.have {
		return nil
	}
	return &d.pic
}

// windowKeys is the keyboard, or the shown seat's driver as keys. Once
// the match is over a driven window holds nothing until the screenshots
// are taken, then presses Confirm to leave the result (-until-over).
func (a *app) windowKeys() ui.Input {
	if a.self == nil {
		return ui.Read()
	}
	if a.afterOver > 0 {
		var in ui.Input
		if a.o.untilOver && a.nextSh >= len(a.shotAt) && a.afterOver > a.tps {
			in.Pressed[ui.Confirm], in.Held[ui.Confirm] = true, true
		}
		return in
	}
	v := a.view()
	if v == nil {
		return ui.Input{}
	}
	k := keysOf(a.self.Next(v.Picture(), a.shownSeat()))
	switch a.o.scene {
	case "abilities":
		k.Held[ui.Cancel] = showCardHeld(a.cardClock.at(v.Picture())) // X: the kit card
	case "camps":
		k.Held[ui.Cancel] = campCardHeld(a.cardClock.at(v.Picture())) // X: the big map
	}
	return k
}

// view is the window's screen, once made.
func (a *app) view() *screen.View {
	for _, v := range a.views {
		if v != nil {
			return v
		}
	}
	return nil
}

// check runs the ghost check's verdict, the run length and the benchmark.
// A fast run (-speed) drops to real time once the Ending begins, so the end
// glide and the result card, which run on the screen's own clock, are seen
// as a player sees them.
func (a *app) check() {
	if a.o.speed > 1 && !a.slowed {
		if _, ok := a.ghosts.phase(rules.PhaseEnding); ok {
			a.slowed = true
			ebiten.SetTPS(a.tps)
		}
	}
	if err, _ := a.ghosts.found(); err != nil {
		a.ghost = err
		return // Draw saves the picture, then stops
	}
	if err := viewGhost(); err != nil {
		a.ghost = err
		return
	}
	if !a.o.untilOver && runDone(a.o, a.simTime(), a.nextSh, a.shotAt) {
		msg := fmt.Sprintf("devplay: ran %v of match time, %d host ticks checked, no body inside a solid", a.o.run, a.ticks())
		if a.o.ghostcheck {
			msg += "; pictured units checked: " + a.ghosts.pics.summary()
		}
		a.stop(0, msg)
	}
	if a.bench != nil {
		if v := a.view(); v != nil && a.o.detail > 0 && v.Detail() != a.o.detail {
			v.SetDetail(a.o.detail) // the screen's automatic fall to k = 1: -bench measures the size asked for
			a.bench.fell++
		}
		if v := a.view(); v != nil && v.Ready() {
			if done := a.bench.step(v); done {
				a.exit = a.bench.report()
				a.stopped = true
			}
		}
	}
}

// viewGhost is the ghost check of what the window draws (architecture
// 3.7, layers 4 and 5): a pictured point the view found inside a solid (a
// rules or unpacking bug) or a point it was about to draw inside one.
// The host's CheckSolid cannot see either.
func viewGhost() error {
	_, bad := view.GuardCount()
	if drawn := view.DrawnCount(); bad > 0 || drawn > 0 {
		return fmt.Errorf("the window's view: %d pictured and %d drawn points inside a solid", bad, drawn)
	}
	return nil
}

// runDone is whether -run is over: its match time has been played and
// every screenshot asked for has been taken (none without -shots).
func runDone(o opts, sim time.Duration, nextSh int, shotAt []shotAt) bool {
	if o.run <= 0 || sim < o.run {
		return false
	}
	return o.shots == "" || nextSh >= len(shotAt)
}

func (a *app) ticks() int {
	_, t := a.ghosts.found()
	return t
}

// Draw draws the window's Scene into a canvas (so it can be saved), puts
// it on the screen and takes the screenshots that are due. Without -shots
// nothing is saved, so the Scene draws straight on the screen, as in the
// app: the canvas cost two more full-screen passes a frame, which -bench
// counted against the game.
func (a *app) Draw(dst *ebiten.Image) {
	b := dst.Bounds()
	switch {
	case a.o.shots == "":
		a.canvas = dst // the screen is cleared every frame by Ebitengine
	case a.canvas == nil || a.canvas.Bounds() != b:
		a.canvas = ebiten.NewImage(b.Dx(), b.Dy())
	}
	if a.canvas != dst {
		a.canvas.Clear()
	}
	if a.scene != nil {
		t0 := time.Now()
		a.scene.Draw(a.canvas)
		if a.bench != nil {
			a.bench.drawn(time.Since(t0))
		}
	}
	if a.canvas != dst {
		dst.DrawImage(a.canvas, nil)
	}
	if a.bench != nil {
		a.bench.frame()
	}
	a.shoot()
}

// shoot saves the screenshots that are due, and the ghost's picture.
func (a *app) shoot() {
	k := max(1, a.canvas.Bounds().Dx()/ui.ScreenW)
	if a.ghost != nil {
		msg := "devplay: GHOST: " + a.ghost.Error()
		if a.o.shots != "" {
			if p, err := savePNG(a.canvas, a.o.shots, fmt.Sprintf("ghost-%dx.png", k)); err == nil {
				msg += "\n  picture: " + p
			}
		}
		a.stop(3, msg)
		return
	}
	v := a.view()
	if a.o.shots == "" || a.nextSh >= len(a.shotAt) || v == nil || !v.Ready() {
		return
	}
	if sh := a.shotAt[a.nextSh]; sh.due(a.ticks(), a.tps, a.afterOver, a.ghosts.phase) {
		name := fmt.Sprintf("devplay-%s-%s-%dx.png", a.o.self, sh.label, k)
		if p, err := savePNG(a.canvas, a.o.shots, name); err != nil {
			a.err = err
		} else {
			fmt.Println("devplay: wrote", p)
		}
		a.nextSh++
	}
}

// Layout is the app's screen, as large as the shown match wants it.
func (a *app) Layout(int, int) (int, int) {
	k := 1
	if a.scene != nil {
		k = a.scene.Detail()
	}
	return ui.ScreenW * k, ui.ScreenH * k
}
