package view

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// recorded is one host tick of a recorded match: its picture, its events
// and the keys every seat held.
type recorded struct {
	pic rules.Picture
	evs []rules.Event
	in  map[game.SeatID]rules.Input
}

// recordedCast is the 社畜 of the recorded matches by seat: given, so the
// recording skips the Pick phase and starts at the line-up (a recording
// that spends its time in Pick draws nobody).
var recordedCast = []kit.CharID{kit.CharSales, kit.CharIntern, kit.CharService, kit.CharGeneral, kit.CharMarketing, kit.CharEngineer}

// recordMatch plays a 6-seat match on the real map through gametest (the
// host's calls), wall huggers and random keys mixed, for ticks ticks, from
// the line-up on (the 社畜 are given).
func recordMatch(t testing.TB, seed uint64, ticks int) (game.MatchSetup, []recorded) {
	t.Helper()
	names := []string{"a", "b", "c", "d", "e", "f"}
	setup := gametest.Setup(rules.Info.ID, names, 0)
	setup.Seed = seed
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(rules.Picks(recordedCast...)), setup)
	ds := map[game.SeatID]devdrive.Driver{}
	for i := range names {
		if i%2 == 0 {
			ds[game.SeatID(i)] = devdrive.WallHug(seed*31 + uint64(i))
		} else {
			ds[game.SeatID(i)] = devdrive.Chaos(seed*31 + uint64(i))
		}
	}
	var p *rules.Picture
	out := make([]recorded, 0, ticks)
	for range ticks {
		in := devdrive.Inputs(ds, p)
		evs := r.Step(in)
		pic := r.State
		p = &pic
		out = append(out, recorded{pic: pic, evs: evs, in: in})
	}
	return setup, out
}

// TestRecordedRunsStayFree (architecture 3.7, layer 5): a recorded 6-seat
// match replayed through each seat's real Model on the real map, with 0,
// 1 or 2 pictures arriving per Update, some skipped, and two Draws per
// Update (120 Hz),
// never draws a point inside a solid (DrawnCount) and never meets a
// pictured point inside one (GuardCount's badStates). The recording runs
// past the first waves' meeting (0:31 of fight), so 社畜 and minions are
// drawn, and the test fails if either never was.
func TestRecordedRunsStayFree(t *testing.T) {
	realWalls(t) // skips while the real map is not built
	secs := 120
	if testing.Short() {
		secs = 50 // the 3 s line-up, the 3-2-1, then 44 s of fight
	}
	fb0, bad0 := GuardCount()
	d0 := DrawnCount()
	var drawn drawnKinds
	for _, seed := range []uint64{1, 2} {
		setup, run := recordMatch(t, seed, secs*int(tps))
		teams := rules.TeamsOf(setup)
		for seat := range len(setup.Seats) {
			m := NewModel(game.SeatID(seat), teams, world.Get(), worldgen.HeightGrid{}, Config{Detail: 1})
			replay(m, game.SeatID(seat), run, rand.New(rand.NewPCG(seed, uint64(seat))), &drawn)
		}
	}
	t.Logf("drawn: %d 社畜, %d minions", drawn.heroes, drawn.minions)
	if drawn.heroes == 0 || drawn.minions == 0 {
		t.Errorf("drew %d 社畜 and %d minions: the recording proves nothing", drawn.heroes, drawn.minions)
	}
	fb, bad := GuardCount()
	t.Logf("%d lerps fell back to a pictured point", fb-fb0)
	if bad != bad0 {
		t.Errorf("%d pictured points inside a solid", bad-bad0)
	}
	if d := DrawnCount(); d != d0 {
		t.Errorf("%d drawn points inside a solid", d-d0)
	}
}

// replay feeds run to m as a guest gets it: per 60 Hz Update 0, 1 or 2
// pictures (seeded, never falling more than 4 behind), a third of them
// superseded by the next before they are read, the seat's own held keys,
// and two Frames per Update.
func replay(m *Model, me game.SeatID, run []recorded, r *rand.Rand, drawn *drawnKinds) {
	const frame = time.Second / 60
	next := 0
	for u := 0; next < len(run); u++ {
		now := time.Duration(u) * frame
		k := r.IntN(3) // 0, 1 or 2
		if behind := u - next; behind > 4 {
			k = 2
		} else if behind < -2 {
			k = 0
		}
		for ; k > 0 && next < len(run); k-- {
			if r.IntN(3) == 0 && next+1 < len(run) {
				next++ // a picture superseded before it was read: lerps span 2-3 ticks
			}
			m.Push(run[next].pic, run[next].evs, now)
			next++
		}
		in := run[max(next-1, 0)].in[me]
		m.Held(DirOf(in.Up, in.Down, in.Left, in.Right), false)
		drawn.count(m.Frame(now))
		drawn.count(m.Frame(now + frame/2))
	}
}

// drawnKinds counts the drawn 社畜 and minions of a replay.
type drawnKinds struct{ heroes, minions int }

func (d *drawnKinds) count(f *Frame) {
	for i := range f.Units {
		switch f.Units[i].Kind {
		case world.KindHero:
			d.heroes++
		case world.KindDispatch, world.KindTemp:
			d.minions++
		}
	}
}
