package rules

import (
	"bytes"
	"encoding/gob"
	"reflect"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// wireFrame is a replica of framework/realtime's frame: what the host
// sends each frame, through one persistent gob encoder per guest.
type wireFrame struct {
	State  Picture
	Events []Event
	Over   bool
	Result []byte
	Hold   struct {
		Paused    bool
		Countdown int
	}
}

// Size budgets of architecture 5.5, in bytes of gob per frame.
const (
	typicalFrameBytes = 1250
	worstFrameBytes   = 1700
)

// TestFrameSizeAndRoundTrip: every frame of a 6-seat walking match goes
// through one persistent encoder and decoder, comes out equal, and stays
// within the typical budget (M1's picture has heroes only, so it is far
// below; the worst-case budget is proof's, with every cap full).
func TestFrameSizeAndRoundTrip(t *testing.T) {
	r := start(t, New(), players(6))
	var buf bytes.Buffer
	enc, dec := gob.NewEncoder(&buf), gob.NewDecoder(&buf)
	maxB, total, n := 0, 0, 0
	for frame := range 20 * sim.TPS {
		in := map[game.SeatID]Input{}
		for i := range 6 {
			in[game.SeatID(i)] = dirInput((frame/50 + 2*i) % 8)
		}
		evs := r.Step(in)
		f := wireFrame{State: r.State, Events: evs}
		buf.Reset()
		if err := enc.Encode(f); err != nil {
			t.Fatal(err)
		}
		size := buf.Len()
		var got wireFrame
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(normal(got), normal(f)) {
			t.Fatalf("frame %d does not round-trip:\n%+v\n%+v", frame, got, f)
		}
		if frame == 0 {
			continue // the first frame carries the type descriptions, once per link
		}
		maxB, total, n = max(maxB, size), total+size, n+1
	}
	t.Logf("6 seats walking: mean %d B, max %d B a frame; %.2f Mbit/s to 5 guests at %d TPS",
		total/n, maxB, float64(total/n*8*5*sim.TPS)/1e6, sim.TPS)
	if maxB > typicalFrameBytes {
		t.Errorf("a frame is %d B, over the %d B budget", maxB, typicalFrameBytes)
	}
}

// normal makes empty slices nil, as gob decodes them.
func normal(f wireFrame) wireFrame {
	if len(f.Events) == 0 {
		f.Events = nil
	}
	if len(f.State.Heroes) == 0 {
		f.State.Heroes = nil
	}
	return f
}

func TestPackedRecordsRoundTrip(t *testing.T) {
	units := []UnitRec{
		{ID: 64, X: 0, Y: 0, HPFrac: 255, Team: world.TeamBlue, Kind: world.KindDispatch, Warp: 3, Fade: true, Act: 7, Status: 31},
		{ID: 65535, X: 2559, Y: 1439, HPFrac: 1, Team: world.TeamRed, Kind: world.KindTemp},
		{ID: 40, X: 1280, Y: 720, Team: world.TeamNeutral, Kind: world.KindClock, Warp: 1, Act: 2, Status: 9},
		{ID: 33, X: 4095, Y: 4095, Kind: world.KindCopier},
	}
	var p Picture
	for _, u := range units {
		p.Minions = AppendUnit(p.Minions, u)
		p.Creatures = AppendUnit(p.Creatures, u)
	}
	if p.NMinions() != len(units) || p.NCreatures() != len(units) || len(p.Minions) != 8*len(units) {
		t.Fatalf("%d records in %d bytes", p.NMinions(), len(p.Minions))
	}
	for i, u := range units {
		if got := p.Minion(i); got != u {
			t.Errorf("minion %d: %+v, want %+v", i, got, u)
		}
		if got := p.Creature(i); got != u {
			t.Errorf("creature %d: %+v, want %+v", i, got, u)
		}
	}
	if got := p.Minion(0); AppendUnit(nil, UnitRec{X: -5, Y: 5000, Kind: world.KindMug})[2] != 0 || got.X != 0 {
		t.Error("positions are not clamped")
	}
	bs := []BldRec{
		{HP: 65535, Locked: true, Dark: true, ShotT: 9},
		{HP: 1, Fallen: true, Protected: true, HitRecent: true, ShotT: 255},
		{},
	}
	for _, b := range bs {
		p.Bldg = AppendBldg(p.Bldg, b)
	}
	for i, b := range bs {
		if got := p.Building(i); got != b {
			t.Errorf("building %d: %+v, want %+v", i, got, b)
		}
	}
	if got := (&Picture{}).Building(13); got.HP != 65535 || got.Locked || got.Fallen {
		t.Errorf("no records: %+v, want a whole building", got)
	}
}

func TestWalkStepIsSims(t *testing.T) {
	for d := int8(-1); d < 8; d++ {
		if WalkStep(d, 94) != sim.WalkStep(d, 94) {
			t.Errorf("dir %d differs", d)
		}
	}
}
