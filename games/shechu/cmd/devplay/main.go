// Command devplay plays a 社畜亂打 match on one Mac without other people: a
// stand-alone window hosts the match through shell.HostMatch on a loopback
// listener on 127.0.0.1; seat 0 is you, and seats 1..N-1 are real
// realtime.Join guests in the same process, each holding keys from a
// devdrive Driver (scripted keys; never in the app). With -bots N the last
// N seats are instead computer players (package bot, as in the app's
// practice mode), played on the host through the same keys.
//
//	go run ./games/shechu/cmd/devplay -seats 6 -drive lane -pick 業務
//	go run ./games/shechu/cmd/devplay -self duel -drive duel -until-over -speed 8
//	go run ./games/shechu/cmd/devplay -self wallhug -run 20s -shots /tmp/shots -shot-at pick+3s,fight+40s,result
//	go run ./games/shechu/cmd/devplay -seats 6 -bots 5 -self fighter -until-over -speed 8
//	go run ./games/shechu/cmd/devplay -bench -scene teamfight -seats 6 -seconds 12 -warmup 3 -detail 2
//
// Every scripted seat picks its 社畜 on the real pick screen (-pick names
// them in seat order) and then plays as its driver. With -ghostcheck (on by
// default) the host runs the hard rule's CheckSolid after every tick, and
// every unit of every kind the host pictures is tested as a guest will
// draw it; the first violation is printed, the picture is saved and
// devplay exits with status 3.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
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
	skipPick   bool
	pickWait   time.Duration
	speed      int
	untilOver  bool
	scene      string
	dropAt     string
	bots       int          // the last this many seats are computer players
	strength   string       // their 電腦強度: 簡單 or 普通
	cast       []kit.CharID // every seat's 社畜, from -pick
	shotList   []shotAt
}

func parse() opts {
	var o opts
	flag.IntVar(&o.seats, "seats", 2, "seats in the match: 2, 4 or 6")
	flag.IntVar(&o.bots, "bots", 0, "the last this many seats are computer players (package bot, as the lobby's 電腦補位 makes them), not scripted guests: -seats 6 -bots 5 is the practice mode")
	flag.StringVar(&o.strength, "strength", "簡單", "the computer players' 電腦強度: 簡單 or 普通")
	flag.StringVar(&o.drive, "drive", "stand", "what the other seats hold: stand, lane, duel (seat pairs fight down a lane), mid, wave (walks with its own wave), push (blue waves 中路, red stands), centre (holds a spot at 宵夜圓環), caster (fights the nearest enemy 社畜, casting on cooldown), bully (casts to put enemies into walls), centre-caster (centre, casting on cooldown), fighter (each 社畜 as its kind plays: walks 中路 with its wave, then melee close in, ranged keep at reach, supports keep by a teammate, all casting on cooldown), jungler (clears its half's camps), kiter (opens a camp and walks out of its leash until it resets), camp-caster (holds a spot at blue's 八卦馬克杯, casting on cooldown), chaos, wallhug")
	flag.StringVar(&o.self, "self", "keys", "what seat 0 holds: keys (the keyboard) or a driver: stand, lane, duel, mid, wave, push, centre, caster, bully, centre-caster, fighter, jungler, kiter, camp-caster, showcase, campshow, chaos, wallhug, walk, hq")
	flag.StringVar(&o.pick, "pick", "", "the 社畜 the scripted seats pick, in seat order, by job name or number (業務,工程師); the rest take the M2 six")
	flag.BoolVar(&o.skipPick, "skip-pick", false, "skip the pick screen: every seat gets its -pick 社畜 at once")
	flag.DurationVar(&o.pickWait, "pick-wait", 0, "seat n's script waits n times this on the pick screen before it picks (to see a pick in progress)")
	flag.IntVar(&o.speed, "speed", 1, "run the match this many times faster than real time (the host steps more ticks a frame)")
	flag.BoolVar(&o.untilOver, "until-over", false, "play the whole match to its result, then exit 0 with how long it took (-shots waits for 'result')")
	flag.StringVar(&o.scene, "scene", "", "a set scene: teamfight (every seat on 中路 and the minion cap of the whole map, 54, kept in a melee at 宵夜圓環), teamfight-worst (… with the six 社畜 of the heaviest effects, melee and ranged, at level 8 casting on cooldown), siege (a blue squad kept at red's 中路 營業所), hq (… at red's 總公司 from 15:00), door (seat 0 kept on red's 中路 door as red's waves walk out), abilities (seat 0's three abilities lined up one by one for screenshots, any of the 14 by -pick, then its kit card), camps (from 1:00 each of blue's camps idle and fought by seat 0, seat 0 pushed against the copier and the punch clock, then the big map) or campfight (the six of teamfight-worst at blue's 八卦馬克杯, casting on cooldown, the camp kept up)")
	flag.Func("marks", "with -scene abilities: the map point x,y px the four marks stand round (default 宵夜圓環's centre; a spot by a wall shows knockbacks and dashes stopping at it)", func(v string) error {
		var x, y float64
		if _, err := fmt.Sscanf(v, "%g,%g", &x, &y); err != nil {
			return errors.New("-marks wants x,y")
		}
		showAt = [2]float64{x, y}
		return nil
	})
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
	flag.StringVar(&o.shotAt, "shot-at", "", "when to take screenshots: match times (5s,12s), times into a phase (pick+3s, fight+40s, ending+7s) or result (default: the end of -run)")
	flag.IntVar(&o.detail, "detail", 0, "picture size: 1 (768x432), 2 (1536x864), 0 the screen's default")
	flag.BoolVar(&o.walls, "walls", false, "draw the Walk mask's edges in red over the 3D world (SHECHU_DEBUG=walls)")
	flag.BoolVar(&o.feet, "feet", false, "outline every foot (SHECHU_DEBUG=feet)")
	flag.Uint64Var(&o.seed, "seed", 1, "the match seed, also the drivers' seed")
	flag.StringVar(&o.dropAt, "drop", "", "pull a driven guest out and back in: seat@when/for, e.g. 1@fight+20s/12s (its link closes, a computer takes the seat over, then it dials again and plays it once more)")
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
	if err := checkBots(o); err != nil {
		return 2, err
	}
	if o.as != "host" && o.as != "guest" {
		return 2, errors.New("-as must be host or guest")
	}
	if o.speed < 1 || o.speed > 32 {
		return 2, errors.New("-speed must be 1 to 32")
	}
	sceneDefaults(&o)
	var err error
	if o.cast, err = castOf(o.pick, o.seats); err != nil {
		return 2, err
	}
	if o.shotList, err = parseTimes(o); err != nil {
		return 2, err
	}
	if o.scene == "abilities" && o.shots != "" && o.shotAt == "" {
		o.shotList = showShotList(o.cast[0]) // each ability of seat 0's 社畜, and its kit card
	}
	if o.scene == "camps" && o.shots != "" && o.shotAt == "" {
		o.shotList = campShotList() // each camp idle and fought, the presses, the big map
	}
	switch o.scene {
	case "", "teamfight", "teamfight-worst", "siege", "hq", "door", "abilities", "camps", "campfight":
	default:
		return 2, errors.New("-scene: teamfight, teamfight-worst, siege, hq, door, abilities, camps or campfight")
	}
	a, err := newApp(o, o.shotList)
	if err != nil {
		return 1, err
	}
	defer a.close()
	k := max(1, o.detail)
	ebiten.SetWindowSize(768*k, 432*k)
	ebiten.SetWindowTitle("社畜亂打 devplay")
	ebiten.SetRunnableOnUnfocused(true)
	ebiten.SetVsyncEnabled(o.vsync)
	ebiten.SetTPS(a.tps * o.speed)
	if err := ebiten.RunGame(a); err != nil && !errors.Is(err, ebiten.Termination) {
		return 1, err
	}
	return a.exit, a.err
}

// parseTimes reads -shot-at: when to take the screenshots, by default the
// end of -run (or the result with -until-over). Without -shots there are
// none, so nothing waits for them.
func parseTimes(o opts) ([]shotAt, error) {
	if o.shots == "" {
		return nil, nil
	}
	if o.shotAt == "" {
		switch {
		case o.untilOver:
			return []shotAt{{label: "result", result: true}}, nil
		case o.run > 0:
			d := o.run - time.Second/2
			return []shotAt{{label: fmt.Sprintf("%06.2fs", d.Seconds()), at: d}}, nil
		}
		return nil, nil
	}
	var out []shotAt
	for _, f := range strings.Split(o.shotAt, ",") {
		s, err := parseShot(f)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// checkBots: -bots leaves seat 0 (and seat 1 with -as guest) a person,
// and -strength is one of 電腦強度's choices.
func checkBots(o opts) error {
	people := 1
	if o.as == "guest" {
		people = 2
	}
	if o.bots < 0 || o.bots > o.seats-people {
		return fmt.Errorf("-bots must be 0 to %d with -seats %d (the shown seat is a person)", o.seats-people, o.seats)
	}
	if strengthOf(o.strength) < 0 {
		return errors.New("-strength must be 簡單 or 普通")
	}
	return nil
}
