package synth

import (
	"math"
	"testing"
)

func allRecipes() map[string]Recipe {
	return map[string]Recipe{
		"select": Select, "confirm": Confirm, "ball": Ball, "hurt": Hurt, "boss": Boss,
		"shake": Shake, "levelup": LevelUp, "gameover": GameOver, "click": Click,
		"back": Back, "pause": Pause, "cinematic": Cinematic,
	}
}

func TestRenderAllRecipes(t *testing.T) {
	for name, r := range allRecipes() {
		s := Render(r, 1)
		if len(s) == 0 {
			t.Fatalf("%s: empty", name)
		}
		peak := 0.0
		for i, v := range s {
			f := float64(v)
			if math.IsNaN(f) || math.IsInf(f, 0) || f < -1 || f > 1 {
				t.Fatalf("%s: sample %d out of range: %v", name, i, v)
			}
			peak = math.Max(peak, math.Abs(f))
		}
		if peak < 0.02 {
			t.Errorf("%s: too quiet, peak %v", name, peak)
		}
		want := r.Duration()
		got := float64(len(s)) / SampleRate
		if math.Abs(got-want) > 0.01 {
			t.Errorf("%s: duration %.3f want %.3f", name, got, want)
		}
	}
}

func TestDeterministic(t *testing.T) {
	for name, r := range allRecipes() {
		a, b := Render(r, 7), Render(r, 7)
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("%s: differs at %d", name, i)
			}
		}
	}
	a, b := Render(Hurt, 1), Render(Hurt, 2)
	same := true
	for i := range a {
		if a[i] != b[i] {
			same = false
			break
		}
	}
	if same {
		t.Error("different seeds should change noise")
	}
}

// zcr counts zero crossings in s[from:to].
func zcr(s []float32, from, to int) int {
	n := 0
	for i := from + 1; i < to; i++ {
		if (s[i-1] < 0) != (s[i] < 0) {
			n++
		}
	}
	return n
}

func TestSweepDirection(t *testing.T) {
	down := Render(Recipe{Layers: []Layer{{Wave: Square, F0: 880, F1: 520, Dur: 0.2, Vol: 0.5}}}, 1)
	n := len(down)
	if a, b := zcr(down, 0, n/4), zcr(down, 3*n/4, n); a <= b {
		t.Errorf("down sweep zcr start %d end %d", a, b)
	}
	up := Render(Recipe{Layers: []Layer{{Wave: Sine, F0: 300, F1: 900, Dur: 0.2, Vol: 0.5}}}, 1)
	n = len(up)
	if a, b := zcr(up, 0, n/4), zcr(up, 3*n/4, n); a >= b {
		t.Errorf("up sweep zcr start %d end %d", a, b)
	}
}

func TestArpLayers(t *testing.T) {
	l := Arp(Triangle, []float64{784, 988, 1319}, 0.05, 0.12, 0.09)
	if len(l) != 3 {
		t.Fatalf("notes %d", len(l))
	}
	for i, x := range l {
		if math.Abs(x.At-0.05*float64(i)) > 1e-9 || x.F0 != x.F1 || x.Dur != 0.12 {
			t.Errorf("note %d: %+v", i, x)
		}
	}
	if d := (Recipe{Layers: l}).Duration(); math.Abs(d-0.22) > 1e-9 {
		t.Errorf("duration %v", d)
	}
	if len(GameOver.Layers) != 4 || len(LevelUp.Layers) != 7 || len(Pause.Layers) != 2 {
		t.Error("arp note counts differ from pokesurvivor")
	}
	if len(Boss.Layers) != 4 {
		t.Error("boss = 3 saws + kick")
	}
}

func TestNoiseLayerIsFilteredAndDecays(t *testing.T) {
	r := Recipe{Layers: []Layer{{Kind: Noise, Filter: Lowpass, F0: 900, F1: 900, Dur: 0.4, Vol: 0.5, Q: 1}}}
	s := Render(r, 3)
	e := func(a, b int) (x float64) {
		for _, v := range s[a:b] {
			x += float64(v) * float64(v)
		}
		return
	}
	n := len(s)
	if e(0, n/4) <= e(3*n/4, n)*10 {
		t.Error("noise should decay")
	}
	if zcr(s, 0, n/4) > n/16 {
		t.Errorf("not low-passed: zcr %d", zcr(s, 0, n/4))
	}
}

func TestHighpassAndBandpassNoise(t *testing.T) {
	for _, f := range []Filter{Highpass, Bandpass} {
		s := Render(Recipe{Layers: []Layer{{Kind: Noise, Filter: f, F0: 3000, F1: 3000, Dur: 0.1, Vol: 0.5, Q: 1}}}, 1)
		if len(s) == 0 {
			t.Fatal("empty")
		}
	}
}

func TestEmptyRecipe(t *testing.T) {
	if s := Render(Recipe{}, 1); len(s) != 0 {
		t.Error("empty recipe should render nothing")
	}
}

func TestPCM(t *testing.T) {
	b := PCM([]float32{0, 1, -1, 2, -2, 0.5})
	if len(b) != 6*4 {
		t.Fatalf("len %d", len(b))
	}
	i16 := func(o int) int16 { return int16(uint16(b[o]) | uint16(b[o+1])<<8) }
	want := []int16{0, 32767, -32767, 32767, -32767, 16383}
	for i, w := range want {
		l, r := i16(i*4), i16(i*4+2)
		if l != w || r != w {
			t.Errorf("sample %d: %d,%d want %d", i, l, r, w)
		}
	}
	if len(PCM(nil)) != 0 {
		t.Error("nil")
	}
}

func TestWaveShapes(t *testing.T) {
	for _, w := range []Wave{Sine, Square, Triangle, Sawtooth} {
		for p := 0.0; p < 1; p += 0.01 {
			if v := waveAt(w, p); v < -1 || v > 1 {
				t.Errorf("wave %d out of range", w)
			}
		}
	}
	if v := waveAt(Triangle, 0.25); math.Abs(v-1) > 1e-9 {
		t.Errorf("triangle peak %v", v)
	}
	if waveAt(Square, 0.25) != 1 || waveAt(Square, 0.75) != -1 {
		t.Error("square")
	}
	if waveAt(Wave(99), 0.3) != 0 {
		t.Error("unknown wave")
	}
}
