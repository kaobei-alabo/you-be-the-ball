package rules_test

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// The whole-match tests (architecture 8.3, M6): a host and its guests in
// one process, joined by framework/realtime over TCP on 127.0.0.1 exactly
// as the party app joins them (the app's Loopback is the same listener),
// every guest drawing through its own view.Model. netplay.go would be a
// better name for the harness, but only test files may be added here.

// Picture, Input and Event as the framework is given them.
type (
	pic = rules.Picture
	in  = rules.Input
	ev  = rules.Event
)

// keeper is rules.Game with a hook on NewMatch, so the test can reach the
// host's sim behind realtime.Host and check the hard rule every frame.
type keeper struct {
	rules.Game
	m game.RealtimeMatch[pic, in, ev]
}

func (k *keeper) NewMatch(s game.MatchSetup) (game.RealtimeMatch[pic, in, ev], error) {
	m, err := k.Game.NewMatch(s)
	k.m = m
	return m, err
}

// netPlan is one whole match: how many seats, from which match clock
// (StartAt), and what each guest's link does, by host frame.
type netPlan struct {
	seats   int
	startAt time.Duration
	// Frames of the fight (0: its first), by seat: when its guest first
	// joins (missing: at once, before the line-up), when its link drops,
	// and when it joins again (missing: never).
	joinAt    map[int]int
	dropAt    map[int]int
	backAt    map[int]int
	hostLeave int // the frame of the fight the host leaves (0: never)
	maxFrames int
	views     bool // every guest draws through a view.Model
}

// counter counts the bytes a guest reads off its link.
type counter struct {
	net.Conn
	n *atomic.Int64
}

func (c counter) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.n.Add(int64(n))
	return n, err
}

// link is one guest connection (a seat has a new one after a drop).
type link struct {
	g         *realtime.Guest[pic, in, ev]
	ready     chan error
	evs       []ev // every event the link was given
	frames    int
	last      pic
	ok        bool
	over      bool
	result    []byte
	err       error
	model     *view.Model
	awaySince [6]uint32 // the tick each seat was first seen away in, or 0
}

// netRun is everything a match over the network left to check.
type netRun struct {
	plan      netPlan
	setup     game.MatchSetup
	hostPics  map[uint32][32]byte // the gob hash of the host's picture of each tick
	hostEvs   []ev
	hostFirst map[uint32]int // tick → index in hostEvs of the events of that frame
	final     pic
	result    []byte
	over      bool
	links     map[int][]*link // by seat, oldest first
	awayTicks map[int][]uint32
	frames    int
	bytes     atomic.Int64
	evCounts  []int // events the host sent each frame of the fight
	picBytes  []int // gob bytes of each frame of the fight through a persistent encoder
	solidErr  error
	mismatch  int
	fightAt   int // the host frame of the first fight picture, or -1
	endAt     int // … of the first Ending picture, or -1
	drawnAway int // frames a guest drew a 社畜 away longer than its fade
}

// fight is frame f counted from the fight's first, or a large negative
// number before the fight.
func (r *netRun) fight(f int) int {
	if r.fightAt < 0 {
		return -1 << 30
	}
	return f - r.fightAt
}

// netSetup is the MatchSetup of a match of n seats.
func netSetup(n int) game.MatchSetup {
	names := []string{"阿明", "小美", "大雄", "靜香", "胖虎", "小夫"}[:n]
	s := gametest.Setup(rules.Info.ID, names, 0)
	s.Seed = uint64(40 + n)
	return s
}

// netCast is the 社畜 of each seat: a support pair is never alone in 1v1.
var netCast = []kit.CharID{kit.CharSales, kit.CharEngineer, kit.CharIntern, kit.CharMarketing, kit.CharService, kit.CharSecretary}

// playNet plays plan through realtime and returns what happened.
func playNet(t *testing.T, plan netPlan) *netRun {
	t.Helper()
	setup := netSetup(plan.seats)
	opts := []rules.Option{rules.Picks(netCast[:plan.seats]...)}
	if plan.startAt > 0 {
		opts = append(opts, rules.StartAt(plan.startAt))
	}
	k := &keeper{Game: rules.New(opts...)}
	o := realtime.Options{Version: realtime.Wire(rules.Info)}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h, err := realtime.NewHost[pic, in, ev](ln, k, setup, o)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	run := &netRun{plan: plan, setup: setup, hostPics: map[uint32][32]byte{}, hostFirst: map[uint32]int{},
		links: map[int][]*link{}, awayTicks: map[int][]uint32{}, fightAt: -1, endAt: -1}
	drivers := netDrivers(plan.seats)
	var meter gobMeter
	hostLeft := false
	for f := 0; f < plan.maxFrames; f++ {
		run.frames = f
		for seat := 1; seat < plan.seats; seat++ {
			run.linkEvents(t, h.Addr().String(), o, seat, f)
		}
		if plan.hostLeave > 0 && run.fight(f) == plan.hostLeave {
			h.Close()
			hostLeft = true
		}
		if !hostLeft {
			run.hostFrame(t, h, k, drivers, &meter)
		}
		done := run.over || hostLeft
		for seat := 1; seat < plan.seats; seat++ {
			l := run.current(seat)
			if l == nil || l.ready != nil || l.err != nil { // not joined yet, or gone
				continue
			}
			run.guestFrame(t, l, seat, drivers[game.SeatID(seat)])
			done = done && (l.over || l.err != nil)
		}
		if done && f > 0 {
			break
		}
		time.Sleep(150 * time.Microsecond) // let the links' goroutines carry the frames
	}
	for _, ls := range run.links {
		for _, l := range ls {
			if l.ready != nil {
				if err := <-l.ready; err != nil {
					continue
				}
			}
			l.g.Close()
		}
	}
	return run
}

// netDrivers is every seat's driver: down the lanes, one in three at random.
func netDrivers(n int) map[game.SeatID]devdrive.Driver {
	ds := map[game.SeatID]devdrive.Driver{}
	for i := range n {
		if i%3 == 2 {
			ds[game.SeatID(i)] = devdrive.Chaos(uint64(i + 1))
		} else {
			ds[game.SeatID(i)] = devdrive.Lane(i % 3)
		}
	}
	return ds
}

// current is the seat's newest link, or nil.
func (r *netRun) current(seat int) *link {
	ls := r.links[seat]
	if len(ls) == 0 {
		return nil
	}
	return ls[len(ls)-1]
}

// linkEvents joins, drops and joins again at the plan's frames.
func (r *netRun) linkEvents(t *testing.T, addr string, o realtime.Options, seat, f int) {
	t.Helper()
	rel := r.fight(f)
	if at, ok := r.plan.dropAt[seat]; ok && rel == at {
		if l := r.current(seat); l != nil && l.ready == nil && l.err == nil {
			l.g.Close()
			l.err = net.ErrClosed
		}
	}
	at, late := r.plan.joinAt[seat]
	join := late && rel == at || !late && f == 0
	if at, ok := r.plan.backAt[seat]; ok && rel == at {
		join = true
	}
	if join {
		r.links[seat] = append(r.links[seat], r.dial(t, addr, o, seat))
	}
	if l := r.current(seat); l != nil && l.ready != nil {
		select {
		case err := <-l.ready:
			if err != nil {
				t.Fatalf("seat %d could not join: %v", seat, err)
			}
			l.ready = nil
		default:
		}
	}
}

// dial starts a guest's Join; it completes while the host plays.
func (r *netRun) dial(t *testing.T, addr string, o realtime.Options, seat int) *link {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	l := &link{ready: make(chan error, 1)}
	if r.plan.views {
		teams := rules.TeamsOf(r.setup)
		l.model = view.NewModel(game.SeatID(seat), teams, world.Get(), worldgen.HeightGrid{}, view.Config{Detail: 1})
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		g, err := realtime.Join[pic, in, ev](ctx, counter{c, &r.bytes}, r.setup, r.setup.Seats[seat].Peer, o)
		l.g = g
		l.ready <- err
	}()
	return l
}
