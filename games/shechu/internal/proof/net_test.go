package proof

import (
	"bytes"
	"context"
	"encoding/gob"
	"net"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Matches over real TCP on 127.0.0.1, the way the app runs them (the
// realtime host and guests, the wire's gob, the framework calling Away
// when a guest's link drops and Back when it claims its seat again).

type (
	pic   = rules.Picture
	guest = realtime.Guest[rules.Picture, rules.Input, rules.Event]
)

// kept is the rules with the host's match kept, so a test can check the
// host state behind the wire (CheckSolid, the end).
type kept struct {
	rules.Game
	m game.RealtimeMatch[pic, rules.Input, rules.Event]
}

func (k *kept) NewMatch(s game.MatchSetup) (game.RealtimeMatch[pic, rules.Input, rules.Event], error) {
	m, err := k.Game.NewMatch(s)
	k.m = m
	return m, err
}

// netMatch is a host on 127.0.0.1 and its guests (nil while away).
type netMatch struct {
	t     *testing.T
	setup game.MatchSetup
	g     *kept
	h     *realtime.Host[pic, rules.Input, rules.Event]
	addr  string
	gs    []*guest
	shown []pic // the picture each guest shows (0: the host's)
	frame int
	host  map[uint32][]byte // every host picture as gob, by tick
}

var wireOpts = realtime.Options{Version: realtime.Wire(rules.Info)}

// startNet hosts an n-seat match of these rules and joins every guest.
func startNet(t *testing.T, n int, opts ...rules.Option) *netMatch {
	setup := gametest.Setup(rules.Info.ID, seatNames(n), 0)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	m := &netMatch{t: t, setup: setup, g: &kept{Game: rules.New(opts...)}, addr: ln.Addr().String(),
		gs: make([]*guest, n), shown: make([]pic, n), host: map[uint32][]byte{}}
	if m.h, err = realtime.NewHost(ln, game.RealtimeGame[pic, rules.Input, rules.Event](m.g), setup, wireOpts); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.close)
	for i := 1; i < n; i++ {
		m.join(i)
	}
	return m
}

// join connects seat's guest, the host framing meanwhile (it welcomes
// guests as it plays).
func (m *netMatch) join(seat int) {
	c, err := net.Dial("tcp", m.addr)
	if err != nil {
		m.t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		g, err := realtime.Join[pic, rules.Input, rules.Event](ctx, c, m.setup, m.setup.Seats[seat].Peer, wireOpts)
		m.gs[seat] = g
		done <- err
	}()
	for {
		select {
		case err := <-done:
			if err != nil {
				m.t.Fatal(err)
			}
			return
		default:
			m.step(nil)
			time.Sleep(200 * time.Microsecond)
		}
	}
}

// drop closes seat's link, as a player whose Wi-Fi went.
func (m *netMatch) drop(seat int) {
	_ = m.gs[seat].Close()
	m.gs[seat] = nil
}

// step is one frame: the host's (with the hard rule checked on its
// state) and every connected guest's, inputs from ds (nil: none held). It
// reports whether the host is over and each guest's result once over.
func (m *netMatch) step(ds map[game.SeatID]devdrive.Driver) (bool, [][]byte) {
	m.t.Helper()
	in := func(seat int) rules.Input {
		if d := ds[game.SeatID(seat)]; d != nil {
			return d.Next(&m.shown[seat], game.SeatID(seat))
		}
		return rules.Input{}
	}
	p, _, over, res := m.h.Frame(in(0))
	m.shown[0] = p
	m.frame++
	m.host[p.Tick] = gobOf(m.t, p)
	if s := rules.StateOf(m.g.m); s != nil {
		if err := s.CheckSolid(); err != nil {
			m.t.Fatalf("host frame %d: %v", m.frame, err)
		}
	}
	results := make([][]byte, len(m.gs))
	results[0] = res
	for i, g := range m.gs {
		if g == nil {
			continue
		}
		gp, _, ok, gover, gres, err := g.Frame(in(i))
		if err != nil {
			m.t.Fatalf("guest %d: %v", i, err)
		}
		if ok {
			m.shown[i] = gp
		}
		if gover {
			results[i] = gres
		}
	}
	return over, results
}

func (m *netMatch) close() {
	for _, g := range m.gs {
		if g != nil {
			_ = g.Close()
		}
	}
	_ = m.h.Close()
}

// state is the host's sim state.
func (m *netMatch) state() *sim.State { return rules.StateOf(m.g.m) }

// TestA2v2OverTheNetwork: a 2v2 from 19:00 to 大樓熄燈 over TCP with lane
// and chaos drivers: the hard rule on the host every frame, every guest
// shows exactly the picture the host made for that tick, and all four end
// with the same result. Guest 2 drops at frame 1200: its 社畜 shows 去開會
// within 3.5 s; it comes back 3 s later and shows in play again.
func TestA2v2OverTheNetwork(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a match over TCP")
	}
	m := startNet(t, 4, rules.StartAt(19*time.Minute), rules.Picks(Cast(4)...))
	ds := map[game.SeatID]devdrive.Driver{0: devdrive.Lane(1), 1: devdrive.Chaos(1), 2: devdrive.Lane(0), 3: devdrive.Chaos(3)}
	dropAt, awaySeen, backAt, backSeen := 1200, 0, 0, 0
	deadline := time.Now().Add(2 * time.Minute)
	var results [][]byte
	for {
		if time.Now().After(deadline) {
			t.Fatalf("no end in 2 minutes (frame %d)", m.frame)
		}
		over, res := m.step(ds)
		for i := 1; i < 4; i++ {
			if m.gs[i] != nil && m.shown[i].Tick > 0 && !bytes.Equal(gobOf(t, m.shown[i]), m.host[m.shown[i].Tick]) {
				t.Fatalf("frame %d: guest %d's picture of tick %d is not the host's", m.frame, i, m.shown[i].Tick)
			}
		}
		away := m.shown[0].Heroes[2].Flags&rules.HeroAway != 0
		switch {
		case m.frame == dropAt:
			m.drop(2)
		case m.frame > dropAt && awaySeen == 0 && away:
			awaySeen, backAt = m.frame, m.frame+3*sim.TPS
		case m.frame == backAt:
			m.join(2)
		case backAt > 0 && m.frame > backAt && backSeen == 0 && !away:
			backSeen = m.frame
		}
		if over && res[1] != nil && res[2] != nil && res[3] != nil {
			results = res
			break
		}
		time.Sleep(50 * time.Microsecond)
	}
	if awaySeen == 0 || awaySeen-dropAt > 210 || backSeen == 0 || backSeen-backAt > 210 {
		t.Errorf("dropped at frame %d, 去開會 seen at %d; back at %d, seen at %d", dropAt, awaySeen, backAt, backSeen)
	}
	for i := 1; i < 4; i++ {
		if string(results[i]) != string(results[0]) || len(results[0]) == 0 {
			t.Errorf("guest %d's result %s, the host's %s", i, results[i], results[0])
		}
	}
	t.Logf("%d frames; 去開會 %d frames after the drop, back %d frames after rejoining; %s",
		m.frame, awaySeen-dropAt, backSeen-backAt, results[0])
}

// gobOf is p as gob, alone (type description included), so two pictures
// compare as the wire sees them (an empty slice and nil are one).
func gobOf(t testing.TB, p pic) []byte {
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(p); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// TestAWholeTeamAwayForfeits: both red players of a 2v2 drop a second into
// the fight and never come back; red forfeits 15 s (plus the moment the
// host takes to see the links go) after, and the host and the blue guest
// get the same forfeit result.
func TestAWholeTeamAwayForfeits(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a match over TCP")
	}
	m := startNet(t, 4, rules.Picks(Cast(4)...))
	var dropClock int32 = -1
	deadline := time.Now().Add(2 * time.Minute)
	var results [][]byte
	for {
		if time.Now().After(deadline) {
			t.Fatalf("no end in 2 minutes (frame %d)", m.frame)
		}
		over, res := m.step(nil)
		s := m.state()
		if dropClock < 0 && s.Phase == sim.PhaseFight && s.Clock == sim.TPS {
			dropClock = s.Clock
			m.drop(1)
			m.drop(3)
		}
		if over && res[2] != nil {
			results = res
			break
		}
		time.Sleep(50 * time.Microsecond)
	}
	s := m.state()
	took := s.End.Clock - dropClock
	if s.End.Reason != sim.EndForfeit || s.End.Loser != world.TeamRed || took < sim.Ticks(sim.ForfeitAfter) || took > sim.Ticks(sim.ForfeitAfter)+sim.TPS {
		t.Fatalf("end %+v, %d ticks after the drop", s.End, took)
	}
	if e := m.shown[2].End; e>>2 != rules.EndForfeit || e&3 != uint8(world.TeamRed) {
		t.Errorf("the blue guest's picture ends with %d", e)
	}
	r, err := rules.DecodeResult(results[0])
	if err != nil || r.Reason != "forfeit" || r.Winner != "blue" || string(results[2]) != string(results[0]) {
		t.Fatalf("result %+v (%v); guest 2's %s", r, err, results[2])
	}
	t.Logf("forfeit %d ticks after the drop: %s", took, results[0])
}
