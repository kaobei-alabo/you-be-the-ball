// Command devplay plays a 社畜亂打 match on one Mac without other people: a
// stand-alone window hosts the match through shell.HostMatch on a loopback
// listener on 127.0.0.1; seat 0 is you, and seats 1..N-1 are real
// realtime.Join guests in the same process, each holding keys from a
// devdrive Driver (scripted keys, not computer players; never in the app).
//
//	go run ./games/shechu/cmd/devplay -seats 6 -drive lane
//	go run ./games/shechu/cmd/devplay -self wallhug -run 20s -shots /tmp/shots
//	go run ./games/shechu/cmd/devplay -bench -seconds 12 -warmup 3 -detail 2
//
// With -ghostcheck (on by default) the host runs the hard rule's CheckSolid
// after every tick; the first violation is printed, the picture is saved
// and devplay exits with status 3.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// opts are the command's flags.
type opts struct {
	seats      int
	drive      string
	self       string
	pick       string
	as         string
	lag        time.Duration
	jitter     time.Duration
	start      time.Duration
	ghostcheck bool
	bench      bool
	seconds    time.Duration
	warmup     time.Duration
	out        string
	run        time.Duration
	shots      string
	shotAt     string
	detail     int
	walls      bool
	feet       bool
	seed       uint64
	vsync      bool
	selftest   int
}

func parse() opts {
	var o opts
	flag.IntVar(&o.seats, "seats", 2, "seats in the match: 2, 4 or 6")
	flag.StringVar(&o.drive, "drive", "stand", "what the other seats hold: stand, lane, chaos, wallhug")
	flag.StringVar(&o.self, "self", "keys", "what seat 0 holds: keys (the keyboard) or a driver: stand, lane, chaos, wallhug, walk, hq")
	flag.StringVar(&o.pick, "pick", "", "the 社畜 you play (M1 has a fixed pick by seat; ignored)")
	flag.StringVar(&o.as, "as", "host", "whose screen you see: host or guest")
	flag.DurationVar(&o.lag, "lag", 0, "added one-way delay on every guest's link, each way")
	flag.DurationVar(&o.jitter, "jitter", 0, "random extra delay on the guests' links")
	flag.DurationVar(&o.start, "start", 0, "the fight clock at its start, e.g. 14m")
	flag.BoolVar(&o.ghostcheck, "ghostcheck", true, "run CheckSolid every tick; on a violation save the picture and exit 3")
	flag.BoolVar(&o.bench, "bench", false, "measure the render times for -seconds after -warmup, print them and exit")
	flag.DurationVar(&o.seconds, "seconds", 12*time.Second, "how long -bench runs, warm-up included")
	flag.DurationVar(&o.warmup, "warmup", 3*time.Second, "how much of -bench is not measured")
	flag.StringVar(&o.out, "out", "", "with -bench: write the results as JSON here")
	flag.DurationVar(&o.run, "run", 0, "play this much simulated time (host ticks), then exit 0 (0: until the window closes)")
	flag.StringVar(&o.shots, "shots", "", "save screenshots into this directory (at -shot-at, and on a ghost)")
	flag.StringVar(&o.shotAt, "shot-at", "", "simulated times of the screenshots, e.g. 5s,12s,20s (default: the end of -run)")
	flag.IntVar(&o.detail, "detail", 0, "picture size: 1 (768x432), 2 (1536x864), 0 the screen's default")
	flag.BoolVar(&o.walls, "walls", false, "draw the Walk mask's edges in red over the 3D world (SHECHU_DEBUG=walls)")
	flag.BoolVar(&o.feet, "feet", false, "outline every foot (SHECHU_DEBUG=feet)")
	flag.Uint64Var(&o.seed, "seed", 1, "the match seed, also the drivers' seed")
	flag.BoolVar(&o.vsync, "vsync", true, "wait for the display (off with -bench to measure without it)")
	flag.IntVar(&o.selftest, "ghost-selftest", 0, "pretend the ghost check failed at this host tick, to check that devplay reports it")
	flag.Parse()
	return o
}

func main() {
	o := parse()
	code, err := run(o)
	if err != nil {
		fmt.Fprintln(os.Stderr, "devplay:", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

func run(o opts) (int, error) {
	if o.seats < 2 || o.seats > 6 || o.seats%2 != 0 {
		return 2, errors.New("-seats must be 2, 4 or 6")
	}
	if o.as != "host" && o.as != "guest" {
		return 2, errors.New("-as must be host or guest")
	}
	if o.pick != "" {
		fmt.Fprintln(os.Stderr, "devplay: -pick is ignored in M1 (the cast is a fixed pick by seat)")
	}
	shotAt, err := parseTimes(o)
	if err != nil {
		return 2, err
	}
	a, err := newApp(o, shotAt)
	if err != nil {
		return 1, err
	}
	defer a.close()
	k := max(1, o.detail)
	ebiten.SetWindowSize(768*k, 432*k)
	ebiten.SetWindowTitle("社畜亂打 devplay")
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetVsyncEnabled(o.vsync)
	ebiten.SetTPS(a.tps)
	if err := ebiten.RunGame(a); err != nil && !errors.Is(err, ebiten.Termination) {
		return 1, err
	}
	return a.exit, a.err
}

// parseTimes reads -shot-at: the times of the screenshots, by default the
// end of -run. Without -shots there are none, so nothing waits for them.
func parseTimes(o opts) ([]time.Duration, error) {
	s, end := o.shotAt, o.run
	if o.shots == "" {
		return nil, nil
	}
	if s == "" {
		if end > 0 {
			return []time.Duration{end - time.Second/2}, nil
		}
		return nil, nil
	}
	var out []time.Duration
	for _, f := range strings.Split(s, ",") {
		d, err := time.ParseDuration(strings.TrimSpace(f))
		if err != nil {
			return nil, fmt.Errorf("-shot-at: %w", err)
		}
		out = append(out, d)
	}
	return out, nil
}
