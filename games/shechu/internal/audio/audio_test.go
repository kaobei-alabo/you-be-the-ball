package audio

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/synth"
)

// fakeVoice plays until told the sound is over (end) or stopped.
type fakeVoice struct {
	on, closed bool
	vol        float64
}

func (f *fakeVoice) Play()               { f.on = true }
func (f *fakeVoice) Pause()              { f.on = false }
func (f *fakeVoice) IsPlaying() bool     { return f.on && !f.closed }
func (f *fakeVoice) SetVolume(v float64) { f.vol = v }
func (f *fakeVoice) Close() error        { f.closed = true; return nil }

// fakePlayer is a player over fake voices, with the sounds rendered and a
// clock the test moves.
func fakePlayer(t *testing.T) (*Player, *[]*fakeVoice, *time.Time) {
	t.Helper()
	startRender()
	<-renderDone
	var made []*fakeVoice
	p := newPlayer(func([]byte) voice { v := &fakeVoice{}; made = append(made, v); return v })
	clock := time.Unix(1000, 0)
	p.now = func() time.Time { return clock }
	return p, &made, &clock
}

func TestEveryCueRenders(t *testing.T) {
	startRender()
	<-renderDone
	for _, n := range Names() {
		if len(rendered[n]) == 0 || len(rendered[n])%4 != 0 {
			t.Errorf("%s: bad PCM length %d", n, len(rendered[n]))
		}
	}
}

func TestSoundsAreSaneLevelsAndLengths(t *testing.T) {
	for n, s := range sounds {
		d := s.r.Duration()
		if d <= 0.01 || d > MaxSoundSecs {
			t.Errorf("%s: %.2f s long", n, d)
		}
		peak := 0.0
		for _, v := range synth.Render(s.r, noiseSeed) {
			peak = math.Max(peak, math.Abs(float64(v)))
		}
		if peak < 0.02 || peak > 0.97 {
			t.Errorf("%s: peak %.3f (silent or clipped)", n, peak)
		}
		if s.vol <= 0 || s.vol > 1 {
			t.Errorf("%s: level %.2f", n, s.vol)
		}
	}
}

func TestLoadBudget(t *testing.T) {
	total := 0
	for _, s := range sounds {
		total += int(math.Round(s.r.Duration() * synth.SampleRate))
	}
	if total > MaxRenderSamples {
		t.Errorf("all sounds are %d samples, budget %d", total, MaxRenderSamples)
	}
	if os.Getenv("SHECHU_BUDGET") != "1" {
		return
	}
	t0 := time.Now()
	renderAll()
	if d := time.Since(t0); d > RenderBudget {
		t.Errorf("rendering took %v, budget %v", d, RenderBudget)
	}
}

func TestRepeatGap(t *testing.T) {
	p, made, clock := fakePlayer(t)
	c := view.Cue{Name: HitMelee, Global: true}
	p.Play(c, 1)
	p.Play(c, 1)
	if len(*made) != 1 {
		t.Fatalf("a repeat inside the gap played: %d voices", len(*made))
	}
	*clock = clock.Add(RepeatGap)
	p.Play(c, 1)
	p.Play(view.Cue{Name: HitRanged}, 1)
	if len(*made) != 3 {
		t.Errorf("after the gap and another cue: %d voices, want 3", len(*made))
	}
}

func TestVoiceLimitUnderBurst(t *testing.T) {
	p, made, clock := fakePlayer(t)
	names := Names()
	for i := range 600 { // a 60-unit fight's burst: every cue, many times, little time apart
		*clock = clock.Add(time.Millisecond)
		p.Play(view.Cue{Name: names[i%len(names)], Global: i%7 == 0}, float64(i%10+1)/10)
		if n := p.Voices(); n > MaxVoices {
			t.Fatalf("%d voices after %d cues", n, i+1)
		}
	}
	if p.Voices() != MaxVoices {
		t.Errorf("%d voices, want the limit %d", p.Voices(), MaxVoices)
	}
	for _, v := range *made {
		if v.vol < 0 || v.vol > 1 {
			t.Fatalf("volume %v", v.vol)
		}
	}
	// A quiet positional cue does not push out a loud one once all are taken.
	before := len(*made)
	*clock = clock.Add(time.Second)
	p.Play(view.Cue{Name: HitMinion}, 0.01)
	if len(*made) != before {
		t.Error("a quiet cue took a voice from louder ones")
	}
}

func TestStopSilencesEverything(t *testing.T) {
	p, made, clock := fakePlayer(t)
	for i, n := range Names()[:8] {
		*clock = clock.Add(time.Duration(i) * time.Millisecond)
		p.Play(view.Cue{Name: n}, 1)
	}
	p.Stop()
	if p.Voices() != 0 {
		t.Errorf("%d voices after Stop", p.Voices())
	}
	for _, v := range *made {
		if v.IsPlaying() || !v.closed {
			t.Fatal("a voice still playing after Stop")
		}
	}
	p.Play(view.Cue{Name: HitMelee}, 1) // still usable, and the repeat memory is gone
	if p.Voices() != 1 {
		t.Error("the player does not play after Stop")
	}
}

func TestDroppedCues(t *testing.T) {
	p, made, _ := fakePlayer(t)
	p.Play(view.Cue{Name: "no_such_cue"}, 1)
	p.Play(view.Cue{Name: HitMelee}, 0)
	var nilP *Player
	nilP.Play(view.Cue{Name: HitMelee}, 1)
	nilP.Stop()
	silent := New(nil)
	silent.Play(view.Cue{Name: HitMelee}, 1)
	if len(*made) != 0 || silent.Voices() != 0 {
		t.Error("an unknown, silent or deviceless cue played")
	}
}

func TestGain(t *testing.T) {
	u := PxPerUnit
	for _, tc := range []struct {
		name string
		c    view.Cue
		want float64
	}{
		{"global far away", view.Cue{X: 100 * u, Global: true}, 1},
		{"near", view.Cue{X: 12 * u}, 1},
		{"at the far edge", view.Cue{X: 30 * u}, FarGain},
		{"halfway", view.Cue{Y: 21 * u}, 1 - (1-FarGain)/2},
		{"beyond", view.Cue{X: 31 * u}, 0},
	} {
		if g := Gain(tc.c, 0, 0); math.Abs(g-tc.want) > 1e-9 {
			t.Errorf("%s: gain %v, want %v", tc.name, g, tc.want)
		}
	}
}

// TestTheBusNeverClips: through a 600-cue burst the voices playing never
// peak together over BusMax (full hits at full gain would add up to
// several times full scale), and a global cue still gets through a full
// bus.
func TestTheBusNeverClips(t *testing.T) {
	p, _, clock := fakePlayer(t)
	names := Names()
	for i := range 600 {
		*clock = clock.Add(time.Millisecond)
		p.Play(view.Cue{Name: names[i%len(names)], Global: i%7 == 0}, 1)
		sum := 0.0
		for _, pl := range p.voices {
			sum += pl.out
		}
		if sum > BusMax+1e-9 {
			t.Fatalf("after %d cues the voices peak together at %.2f, over %.2f", i+1, sum, BusMax)
		}
	}
	n := p.Voices()
	*clock = clock.Add(time.Second)
	p.Play(view.Cue{Name: LightsOut, Global: true}, 1)
	found := false
	for _, pl := range p.voices {
		found = found || pl.global && pl.out > 0
	}
	if !found || p.Voices() == 0 {
		t.Errorf("a global cue on a full bus (%d voices) did not play", n)
	}
}
