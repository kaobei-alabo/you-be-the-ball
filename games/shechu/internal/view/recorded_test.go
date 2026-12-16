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
// that spends its time in Pick draws nobody). It holds the 秘書 and the
// 行銷, so the decoy and the 限時動態 return (both warps) are drawn by the
// real Smoother under the guard counters.
var recordedCast = []kit.CharID{kit.CharSales, kit.CharIntern, kit.CharService, kit.CharSecretary, kit.CharMarketing, kit.CharEngineer}

// recordedCasters are the seats driven by devdrive.Caster on 中路 (seed
// 1 mod 3), so the 秘書, the 行銷 and a foe meet and cast everything; the
// others hug walls or press at random. recordedLevel is the level every
// 社畜 starts the fight at, so ability 3 (the decoy) is open at once.
var recordedCasters = map[int]bool{0: true, 3: true, 4: true}

const recordedLevel = 3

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
		switch {
		case recordedCasters[i]:
			ds[game.SeatID(i)] = devdrive.Caster(3*(seed*31+uint64(i)) + 1)
		case i%2 == 0:
			ds[game.SeatID(i)] = devdrive.WallHug(seed*31 + uint64(i))
		default:
			ds[game.SeatID(i)] = devdrive.Chaos(seed*31 + uint64(i))
		}
	}
	var p *rules.Picture
	out := make([]recorded, 0, ticks)
	levelled := false
	for range ticks {
		if s := rules.StateOf(r.Match); !levelled && s.Phase == rules.PhaseFight {
			for i := range s.NHeroes {
				s.Heroes[i].XP, s.Heroes[i].Level = float64(kit.XPCum[recordedLevel-1]), recordedLevel
			}
			levelled = true
		}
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
	t.Logf("drawn: %d 社畜, %d minions, %d decoys; %d returns", drawn.heroes, drawn.minions, drawn.decoys, drawn.returns)
	if drawn.heroes == 0 || drawn.minions == 0 || drawn.decoys == 0 || drawn.returns == 0 {
		t.Errorf("drew %d 社畜, %d minions, %d decoys and %d returns: the recording proves nothing",
			drawn.heroes, drawn.minions, drawn.decoys, drawn.returns)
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
			drawn.returns += countEv(run[next].evs, rules.EvRecast)
			next++
		}
		in := run[max(next-1, 0)].in[me]
		m.Held(DirOf(in.Up, in.Down, in.Left, in.Right), false)
		drawn.count(m.Frame(now))
		drawn.count(m.Frame(now + frame/2))
	}
}

// drawnKinds counts the drawn 社畜, minions and decoys of a replay, and
// the 限時動態 returns it was sent.
type drawnKinds struct{ heroes, minions, decoys, returns int }

// countEv is how many events of kind k evs holds.
func countEv(evs []rules.Event, k rules.EvKind) int {
	n := 0
	for _, e := range evs {
		if e.K == k {
			n++
		}
	}
	return n
}

func (d *drawnKinds) count(f *Frame) {
	for i := range f.Units {
		switch f.Units[i].Kind {
		case world.KindHero:
			d.heroes++
		case world.KindDispatch, world.KindTemp:
			d.minions++
		case world.KindDecoy:
			d.decoys++
		}
	}
}
