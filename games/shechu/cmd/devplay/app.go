package main

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/screen"
	"github.com/kaobei-alabo/you-be-the-ball/shell"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// app is devplay's window: the shown seat's Scene, the other seats as
// driven guests (and, with -as guest, a host with no screen).
type app struct {
	o      opts
	tps    int
	setup  game.MatchSetup
	links  *links
	game   shell.Game
	ghosts *ghosts
	views  []*screen.View

	scene   *shell.Scene                                            // the window's seat
	sceneCh chan joined                                             // with -as guest, the window's JoinMatch result
	host    *realtime.Host[rules.Picture, rules.Input, rules.Event] // with -as guest
	hostDrv devdrive.Driver
	hostPic rules.Picture
	self    devdrive.Driver // seat shown, when not the keyboard
	seats   []*driven       // joined guests holding scripted keys
	joinCh  chan *driven

	canvas    *ebiten.Image
	shotAt    []shotAt
	nextSh    int
	afterOver int  // window frames since the match ended
	slowed    bool // -speed is over: the Ending runs in real time
	bench     *bench
	ghost     error // the first body the ghost check found inside a solid
	exit      int
	err       error
	stopped   bool
	cardClock showClock // -scene abilities: when the window holds X
	drop      dropPlan  // -drop: a guest pulled out and back in
}

// driven is one guest seat held by a driver.
type driven struct {
	seat game.SeatID
	g    *realtime.Guest[rules.Picture, rules.Input, rules.Event]
	d    devdrive.Driver
	pic  rules.Picture
	have bool
	err  error
}

type joined struct {
	s   *shell.Scene
	err error
}

func newApp(o opts, shotAt []shotAt) (*app, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	g := &ghosts{on: o.ghostcheck, selftest: o.selftest, pics: newPicGuard(), phaseAt: map[rules.Phase]int{}}
	switch o.scene {
	case "teamfight":
		g.fill = teamfight()
	case "siege":
		g.fill = siege(siegeX, siegeY, false)
	case "hq":
		g.fill = siege(hqX, hqY, true)
	case "door":
		g.fill = door()
	case "abilities":
		g.fill = showMarksFiller()
	case "teamfight-worst":
		g.fill = worstFiller()
	case "camps":
		g.fill = campsFiller()
	case "campfight":
		g.fill = campfightFiller()
	}
	a := &app{o: o, tps: rules.New().TPS(), setup: withStrength(setupFor(o.seats, o.bots, o.seed), o.strength), ghosts: g, cardClock: showClock{first: -1},
		links: &links{ln: ln, lag: o.lag, jitter: o.jitter, seed: o.seed}, shotAt: shotAt, joinCh: make(chan *driven, 8)}
	screen.Debug.Walls, screen.Debug.Feet = o.walls, o.feet
	if a.drop, err = parseDrop(o.dropAt, o.seats-o.bots); err != nil {
		_ = ln.Close()
		return nil, err
	}
	a.game = gameFor(o, a.ghosts, &a.views)
	if o.self != "keys" {
		if a.self, err = a.driver(o.self, a.shownSeat()); err != nil {
			return nil, err
		}
	}
	if o.bench {
		a.bench = &bench{o: o}
	}
	if err := a.start(); err != nil {
		_ = ln.Close()
		return nil, err
	}
	return a, nil
}

// shownSeat is the seat the window shows.
func (a *app) shownSeat() game.SeatID {
	if a.o.as == "guest" {
		return 1
	}
	return 0
}

// opts are the realtime options the shell uses, so guests and host agree.
func wireOpts() realtime.Options { return realtime.Options{Version: realtime.Wire(rules.Info)} }

// start opens the match: the host (the window's Scene, or a screenless
// host with -as guest) and a joining goroutine per driven guest.
func (a *app) start() error {
	var err error
	if a.o.as == "host" {
		if a.scene, err = shell.HostMatch(a.game, a.links, a.setup); err != nil {
			return err
		}
	} else {
		if a.host, err = realtime.NewHost(a.links.Listen(), hostRules(a.o, a.ghosts), a.setup, wireOpts()); err != nil {
			return err
		}
		if a.hostDrv, err = a.driver(a.o.drive, 0); err != nil {
			return err
		}
		a.sceneCh = make(chan joined, 1)
		go func() {
			s, err := shell.JoinMatch(context.Background(), a.game, a.links, "", a.setup, a.setup.Seats[1].Peer)
			a.sceneCh <- joined{s, err}
		}()
	}
	for _, s := range a.setup.Seats {
		if s.ID == 0 || s.ID == a.shownSeat() || s.Bot {
			continue // the host's, the window's, or the computer's (bot.Wrap plays it on the host)
		}
		d, err := a.driver(a.o.drive, s.ID)
		if err != nil {
			return err
		}
		go a.join(s, d)
	}
	return nil
}

// driver is a scripted seat: it picks its 社畜 of the cast on the pick
// screen (unless -skip-pick gave it already), then plays as the driver
// called name.
func (a *app) driver(name string, seat game.SeatID) (devdrive.Driver, error) {
	d, err := driverFor(name, seat, a.o.seed)
	if err != nil || a.o.skipPick {
		return d, err
	}
	wait := int(a.o.pickWait.Seconds()*float64(a.tps)) * int(seat)
	return pickThen(a.o.cast[seat], wait, d), nil
}

// join connects one driven guest.
func (a *app) join(s game.Seat, d devdrive.Driver) {
	dv := &driven{seat: s.ID, d: d}
	c, err := a.links.Dial(context.Background(), "")
	if err == nil {
		dv.g, err = realtime.Join[rules.Picture, rules.Input, rules.Event](context.Background(), c, a.setup, s.Peer, wireOpts())
	}
	dv.err = err
	a.joinCh <- dv
}

func (a *app) close() {
	if a.scene != nil {
		_ = a.scene.Close()
	}
	for _, d := range a.seats {
		_ = d.g.Close()
	}
	if a.host != nil {
		_ = a.host.Close()
	}
	_ = a.links.ln.Close()
}

// keysOf turns a driver's held keys into the keyboard the shell reads, so
// a scripted seat 0 goes through the screen's real Input.
func keysOf(in rules.Input) ui.Input {
	var k ui.Input
	k.Held[ui.Up], k.Held[ui.Down], k.Held[ui.Left], k.Held[ui.Right] = in.Up, in.Down, in.Left, in.Right
	k.Held[ui.Confirm] = in.Attack
	for _, l := range []struct {
		on bool
		c  byte
	}{{in.Ab1, 'J'}, {in.Ab2, 'K'}, {in.Ab3, 'L'}} {
		k.LettersHeld[l.c-'A'] = l.on
	}
	return k
}

// savePNG writes img to dir/name.
func savePNG(img *ebiten.Image, dir, name string) (string, error) {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	img.ReadPixels(out.Pix)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return path, png.Encode(f, out)
}

// simTime is how much match time the host has stepped.
func (a *app) simTime() time.Duration {
	_, ticks := a.ghosts.found()
	return time.Duration(ticks) * time.Second / time.Duration(a.tps)
}

// stop ends the run with code and message.
func (a *app) stop(code int, msg string) {
	if a.stopped {
		return
	}
	a.stopped, a.exit = true, code
	if msg != "" {
		fmt.Println(msg)
	}
}
