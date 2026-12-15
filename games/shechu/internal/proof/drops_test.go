package proof

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// Players dropping and coming back through the framework's calls, with
// the hard rule checked on the host and on every picture; and the golden
// 2v2 replay (architecture 8.3), which pins the whole rules, drops
// included, to a hash per GOARCH.

var update = flag.Bool("update", false, "rewrite the golden replay files")

// randomDrops drops seats 1..n-1 (the host never drops) at random and
// brings them back: about every 10 s a seat goes, for about 5 s, now and
// then long enough for the short-handed bonus or a forfeit.
func randomDrops(seed uint64, n int) func(int) (away, back []game.SeatID) {
	r := rand.New(rand.NewPCG(seed, 0x64726f70))
	gone := make([]bool, n)
	return func(int) (away, back []game.SeatID) {
		for i := 1; i < n; i++ {
			switch {
			case !gone[i] && r.IntN(10*sim.TPS) == 0:
				gone[i] = true
				away = append(away, game.SeatID(i))
			case gone[i] && r.IntN(5*sim.TPS) == 0:
				gone[i] = false
				back = append(back, game.SeatID(i))
			}
		}
		return away, back
	}
}

// TestSoakWithDrops: 2v2 and 3v3 with the mixed drivers and random drops
// and returns: no 社畜 in a solid on the host or in any picture, whether
// it is leaving for its meeting, sitting in it or coming back. 60 s per
// format under -short, 10 minutes otherwise; a forfeit ends one early.
func TestSoakWithDrops(t *testing.T) {
	ticks := 10 * 60 * sim.TPS
	if testing.Short() {
		ticks = 60 * sim.TPS
	}
	for _, seats := range []int{4, 6} {
		seed := uint64(40 + seats)
		rep := Run(t, RunConfig{Seats: seats, Picks: CastOf(seed, seats), Seed: seed, Ticks: ticks,
			Drivers: mixed(seed), Drops: randomDrops(seed, seats)})
		t.Logf("%d seats: %d ticks, result %s", seats, len(rep.Hashes), rep.Result)
	}
}

// replay is the golden replay's input file: the run's set-up and every
// seat's keys, one byte a frame (rules.Input's eight keys as bits), and
// the drops as frame numbers.
type replay struct {
	Seats  int      `json:"seats"`
	Seed   uint64   `json:"seed"`
	Start  int      `json:"start_seconds"`
	Picks  []int    `json:"picks"`
	Keys   []string `json:"keys"` // by seat, hex
	Away   [][2]int `json:"away"` // {frame, seat}
	Back   [][2]int `json:"back"`
	Frames int      `json:"frames"`
}

// golden is what the replay must come to on one GOARCH.
type golden struct {
	Hash   string `json:"hash"`
	Result string `json:"result"`
	Frames int    `json:"frames"`
}

// recorder is a driver whose keys are written down as they are given.
type recorder struct {
	d    devdrive.Driver
	keys []byte
}

func (r *recorder) Next(p *rules.Picture, me game.SeatID) rules.Input {
	in := r.d.Next(p, me)
	r.keys = append(r.keys, keyByte(in))
	return in
}

// player plays back recorded keys, one byte a frame.
type player struct {
	keys []byte
	i    int
}

func (p *player) Next(*rules.Picture, game.SeatID) rules.Input {
	var b byte
	if p.i < len(p.keys) {
		b = p.keys[p.i]
	}
	p.i++
	return keyInput(b)
}

func keyByte(in rules.Input) byte {
	var b byte
	for i, k := range []bool{in.Up, in.Down, in.Left, in.Right, in.Attack, in.Ab1, in.Ab2, in.Ab3} {
		if k {
			b |= 1 << i
		}
	}
	return b
}

func keyInput(b byte) rules.Input {
	k := func(i int) bool { return b&(1<<i) != 0 }
	return rules.Input{Up: k(0), Down: k(1), Left: k(2), Right: k(3), Attack: k(4), Ab1: k(5), Ab2: k(6), Ab3: k(7)}
}

// TestGoldenReplay2v2: the recorded 2v2 (from 18:40 to 大樓熄燈 and the
// Ending, about 96 s; seat 3 drops and comes back, seat 1 leaves for
// good, so 去開會 and the short-handed bonus are in it) replayed from its
// keys ends on the committed hash and result for this GOARCH. After a
// deliberate rules change: go test -run Golden -update (and with
// GOARCH=amd64 under Rosetta); the keys file is kept (delete it to
// record new keys).
func TestGoldenReplay2v2(t *testing.T) {
	if raceOn {
		t.Skip("the golden hash is for builds without -race (they fuse multiply-adds differently)")
	}
	in := filepath.Join("testdata", "replay_2v2.json")
	out := filepath.Join("testdata", "replay_2v2."+runtime.GOARCH+".golden")
	var r replay
	if _, err := os.Stat(in); *update && os.IsNotExist(err) {
		r = recordReplay(t) // the keys are recorded once; -update keeps them
		writeJSON(t, in, r)
	} else {
		readJSON(t, in, &r)
	}
	rep := playReplay(t, r)
	got := golden{Hash: fmt.Sprintf("%016x", rep.Hashes[len(rep.Hashes)-1]), Result: string(rep.Result), Frames: len(rep.Hashes)}
	if *update {
		writeJSON(t, out, got)
		return
	}
	var want golden
	readJSON(t, out, &want)
	if got != want {
		t.Fatalf("the replay came to\n%+v\nwant\n%+v", got, want)
	}
}

// recordReplay plays the 2v2 with the mixed drivers and writes down their
// keys.
func recordReplay(t *testing.T) replay {
	r := replay{Seats: 4, Seed: 22, Start: 18*60 + 40, Frames: 7000,
		Away: [][2]int{{1500, 3}, {2400, 1}}, Back: [][2]int{{1800, 3}}}
	recs := make([]*recorder, r.Seats)
	for i := range recs {
		recs[i] = &recorder{d: mixed(r.Seed)(game.SeatID(i))}
	}
	c := replayConfig(r)
	c.Drivers = func(s game.SeatID) devdrive.Driver { return recs[s] }
	Run(t, c)
	for _, rc := range recs {
		r.Keys = append(r.Keys, hex.EncodeToString(rc.keys))
	}
	for _, c := range Cast(r.Seats) {
		r.Picks = append(r.Picks, int(c))
	}
	return r
}

// playReplay runs r from its recorded keys.
func playReplay(t *testing.T, r replay) Report {
	c := replayConfig(r)
	ps := make([]*player, r.Seats)
	for i := range ps {
		b, err := hex.DecodeString(r.Keys[i])
		if err != nil {
			t.Fatal(err)
		}
		ps[i] = &player{keys: b}
	}
	c.Drivers = func(s game.SeatID) devdrive.Driver { return ps[s] }
	return Run(t, c)
}

// replayConfig is the run of r, without its drivers.
func replayConfig(r replay) RunConfig {
	drops := func(frame int) (away, back []game.SeatID) {
		for _, a := range r.Away {
			if a[0] == frame {
				away = append(away, game.SeatID(a[1]))
			}
		}
		for _, b := range r.Back {
			if b[0] == frame {
				back = append(back, game.SeatID(b[1]))
			}
		}
		return away, back
	}
	return RunConfig{Seats: r.Seats, Seed: r.Seed, Ticks: r.Frames, Picks: Cast(r.Seats),
		Start: time.Duration(r.Start) * time.Second, Drops: drops}
}

func writeJSON(t *testing.T, path string, v any) {
	b, err := json.MarshalIndent(v, "", "\t")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0o755)
	}
	if err == nil {
		err = os.WriteFile(path, append(b, '\n'), 0o644)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func readJSON(t *testing.T, path string, v any) {
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		t.Fatalf("%s: %v (write it with -update)", path, err)
	}
}
