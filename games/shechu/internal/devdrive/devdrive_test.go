package devdrive

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

func TestScriptHoldsEachStepForItsTicks(t *testing.T) {
	up, atk := rules.Input{Up: true}, rules.Input{Attack: true}
	d := Script(Step{Ticks: 2, In: up}, Step{Ticks: 0, In: atk}, Step{Ticks: 1, In: atk})
	want := []rules.Input{up, up, atk, {}, {}}
	for i, w := range want {
		if got := d.Next(nil, 0); got != w {
			t.Errorf("frame %d: %+v, want %+v", i, got, w)
		}
	}
}

func TestInputsAsksEveryDriver(t *testing.T) {
	ds := map[game.SeatID]Driver{0: Stand(), 3: Script(Step{Ticks: 5, In: rules.Input{Left: true}})}
	in := Inputs(ds, nil)
	if len(in) != 2 || !in[3].Left || in[0] != (rules.Input{}) {
		t.Errorf("Inputs = %+v", in)
	}
}

// run plays n frames of a match of drivers through gametest, as the
// framework would, and calls look after every frame. The seats are given
// their 社畜 (業務, 實習生, 客服 … in seat order), so the match goes
// straight from Gather to the Lineup.
func run(t *testing.T, ds []Driver, n int, look func(p *rules.Picture)) {
	t.Helper()
	picks := []kit.CharID{kit.CharSales, kit.CharIntern, kit.CharService, kit.CharGeneral, kit.CharMarketing, kit.CharLegal}[:len(ds)]
	runWith(t, picks, ds, n, func(p *rules.Picture, _ []rules.Event) {
		if look != nil {
			look(p)
		}
	})
}

// runWith is run with the seats' 社畜 given, and look seeing each frame's
// events too.
func runWith(t *testing.T, picks []kit.CharID, ds []Driver, n int, look func(p *rules.Picture, evs []rules.Event)) {
	t.Helper()
	names := make([]string, len(ds))
	for i := range names {
		names[i] = string(rune('a' + i))
	}
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(rules.Picks(picks...)), gametest.Setup(rules.Info.ID, names, 0))
	m := map[game.SeatID]Driver{}
	for i, d := range ds {
		m[game.SeatID(i)] = d
	}
	var p *rules.Picture
	for range n {
		evs := r.Step(Inputs(m, p))
		if err := rules.StateOf(r.Match).CheckSolid(); err != nil {
			t.Fatal(err)
		}
		pic := r.State
		p = &pic
		look(p, evs)
	}
}

func TestChaos(t *testing.T) {
	a, b, c := Chaos(1), Chaos(1), Chaos(2)
	var seen [8]bool
	same, changes, run := true, 0, 0
	prev := a.Next(nil, 0)
	_, _ = b.Next(nil, 0), c.Next(nil, 0)
	for range 3000 {
		x, y, z := a.Next(nil, 0), b.Next(nil, 0), c.Next(nil, 0)
		if x != y {
			t.Fatal("one seed, two key streams")
		}
		same = same && x == z
		run++
		if x != prev {
			if run > chaosMax {
				t.Errorf("keys held %d frames", run)
			}
			changes, run = changes+1, 0
		}
		prev = x
		for i, on := range [...]bool{x.Up, x.Down, x.Left, x.Right, x.Attack, x.Ab1, x.Ab2, x.Ab3} {
			seen[i] = seen[i] || on
		}
	}
	if same || changes < 3000/chaosMax || seen != [8]bool{true, true, true, true, true, true, true, true} {
		t.Errorf("same as another seed %v, %d changes, keys seen %v", same, changes, seen)
	}
}

// TestLaneWalksOut: both 社畜 on each lane walk away from their own base
// along the lane line.
func TestLaneWalksOut(t *testing.T) {
	w := world.Get()
	for lane := range 3 {
		l := &w.Lanes[lane]
		var first, last [2]float64
		var off [2]float64
		frames := 0
		run(t, []Driver{Lane(lane), Lane(lane)}, 25*60, func(p *rules.Picture) {
			if p.Phase != rules.PhaseFight {
				return
			}
			for i, h := range p.Heroes {
				d, o := l.Project(pxPt(h.X, h.Y))
				if frames == 0 {
					first[i] = d
				}
				last[i], off[i] = d, max(off[i], math.Abs(o))
			}
			frames++
		})
		if last[0]-first[0] < 1000 || first[1]-last[1] < 1000 {
			t.Errorf("lane %d: blue went %.0f → %.0f, red %.0f → %.0f", lane, first[0], last[0], first[1], last[1])
		}
		if off[0] > 140 || off[1] > 140 {
			t.Errorf("lane %d: strayed %.0f / %.0f px off the line", lane, off[0], off[1])
		}
	}
}

// TestWallHugPresses: a WallHug 社畜 spends much of its time with its foot
// against closed ground, and gets around rather than sticking in one spot.
func TestWallHugPresses(t *testing.T) {
	m := &world.Get().Masks[world.LayerWalk]
	f := world.FootOf(world.KindHero)
	for seed := range uint64(3) {
		touching, frames := 0, 0
		places := map[[2]int16]bool{}
		run(t, []Driver{WallHug(seed), WallHug(seed + 100)}, 90*60, func(p *rules.Picture) {
			if p.Phase != rules.PhaseFight {
				return
			}
			h := p.Heroes[0]
			b := f.Box(pxPt(h.X, h.Y))
			grown := world.Box{X0: b.X0 - world.Sub, Y0: b.Y0 - world.Sub, X1: b.X1 + world.Sub, Y1: b.Y1 + world.Sub}
			if !m.FreeBox(grown) {
				touching++
			}
			places[[2]int16{h.X / 32, h.Y / 32}] = true
			frames++
		})
		t.Logf("seed %d: against an edge %d of %d frames, %d places", seed, touching, frames, len(places))
		if touching < frames/4 || len(places) < 60 {
			t.Errorf("seed %d: against an edge %d of %d frames, %d places", seed, touching, frames, len(places))
		}
	}
}

// TestPickerLocks: against a grid that moves the cursor on each press,
// the Picker reaches its 社畜 and locks it.
func TestPickerLocks(t *testing.T) {
	for i, want := range []kit.CharID{0, 6, 7, 13, kit.CharLegal} {
		d := Picker(want)
		p := &rules.Picture{Phase: rules.PhasePick, Pick: []rules.PickPic{{Cursor: int8(3*i - 1)}}} // -1: no cursor yet
		var prev rules.Input
		for range 100 {
			in := d.Next(p, 0)
			c := &p.Pick[0]
			press := func(now, before bool) bool { return now && !before }
			switch {
			case c.Cursor < 0 && (press(in.Right, prev.Right) || press(in.Left, prev.Left) || press(in.Down, prev.Down) ||
				press(in.Up, prev.Up) || press(in.Attack, prev.Attack)):
				c.Cursor = 0 // the first press only shows the cursor (sim's pick rule)
			case press(in.Right, prev.Right):
				c.Cursor++
			case press(in.Left, prev.Left):
				c.Cursor--
			case press(in.Down, prev.Down):
				c.Cursor += pickCols
			case press(in.Up, prev.Up):
				c.Cursor -= pickCols
			case press(in.Attack, prev.Attack):
				c.Locked, c.Char = true, c.Cursor
			}
			prev = in
		}
		if c := p.Pick[0]; !c.Locked || c.Char != int8(want) {
			t.Errorf("want %d: %+v", want, c)
		}
	}
	if (Picker(1)).Next(&rules.Picture{Phase: rules.PhaseFight}, 0) != (rules.Input{}) {
		t.Error("Picker holds keys outside the Pick phase")
	}
}

func TestDir(t *testing.T) {
	for d := range 8 {
		in := Dir(d)
		k := 0
		for _, on := range []bool{in.Up, in.Down, in.Left, in.Right} {
			if on {
				k++
			}
		}
		if want := 1 + d%2; k != want {
			t.Errorf("Dir(%d) = %+v", d, in)
		}
	}
	if Dir(-1) != (rules.Input{}) || Dir(8) != (rules.Input{}) {
		t.Error("no direction holds an arrow")
	}
}

// TestDuelFights: two Duels on 中路 meet and fight until one of them dies;
// the hard rule is checked after every frame (run does).
func TestDuelFights(t *testing.T) {
	died := false
	minHP := [2]int16{1 << 14, 1 << 14}
	run(t, []Driver{Duel(1, 1), Duel(1, 0)}, 70*60, func(p *rules.Picture) {
		if p.Phase != rules.PhaseFight {
			return
		}
		for i, h := range p.Heroes {
			minHP[i] = min(minHP[i], h.HP)
			died = died || h.Flags&rules.HeroDead != 0
		}
	})
	if !died {
		t.Errorf("nobody died; lowest health %v", minHP)
	}
}
