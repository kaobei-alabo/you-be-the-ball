package music

import (
	"math"
	"testing"
)

func TestParseNote(t *testing.T) {
	cases := map[string]int{"A4": 69, "C4": 60, "C#5": 73, "Bb4": 70, "F#5": 78, "C-1": 0}
	for s, want := range cases {
		got, err := ParseNote(s)
		if err != nil || got != want {
			t.Errorf("ParseNote(%q) = %d, %v; want %d", s, got, err, want)
		}
	}
	for _, bad := range []string{"", "H4", "A", "A#", "4", "Ab"} {
		if _, err := ParseNote(bad); err == nil {
			t.Errorf("ParseNote(%q) should fail", bad)
		}
	}
}

func TestMidiFreq(t *testing.T) {
	if f := MidiFreq(69); math.Abs(f-440) > 1e-9 {
		t.Fatalf("A4 = %v", f)
	}
	if f := MidiFreq(81); math.Abs(f-880) > 1e-9 {
		t.Fatalf("A5 = %v", f)
	}
}

func TestParseChord(t *testing.T) {
	cases := map[string]Chord{
		"F":    {Root: 5, Bass: 5},
		"Dm":   {Root: 2, Minor: true, Bass: 2},
		"C/E":  {Root: 0, Bass: 4},
		"Bb":   {Root: 10, Bass: 10},
		"F#m":  {Root: 6, Minor: true, Bass: 6},
		"Dm/F": {Root: 2, Minor: true, Bass: 5},
	}
	for s, want := range cases {
		got, err := ParseChord(s)
		if err != nil || got != want {
			t.Errorf("ParseChord(%q) = %+v, %v; want %+v", s, got, err, want)
		}
	}
	for _, bad := range []string{"", "H", "Cx", "C/"} {
		if _, err := ParseChord(bad); err == nil {
			t.Errorf("ParseChord(%q) should fail", bad)
		}
	}
}

func testSong() Song {
	return Song{
		Name: "t", BPM: 120, Swing: 0.2,
		Chords: []string{"C", "Am/C"},
		Melody: []MelodyTrack{{Inst: "flute", Vel: 1, Bars: []string{"A4:4 C5:2 -:2 G4:8", "E4:16"}}},
		Parts: []Part{
			{Inst: "bass", Octave: 2, UseBass: true, Vel: 1, Pattern: "R--F--O-R--F--T-"},
			{Inst: "pad", Octave: 3, Vel: 1, Pattern: "C---------------"},
			{Inst: "bell", Octave: 4, Vel: 1, Pattern: "0.1.2.3.4.5....."},
		},
		Drums: []Drum{{Inst: "kick", Pattern: "X.......x......o"}},
	}
}

func TestCompileEvents(t *testing.T) {
	c, err := Compile(testSong())
	if err != nil {
		t.Fatal(err)
	}
	if c.Steps != 32 {
		t.Fatalf("steps = %d", c.Steps)
	}
	count := func(step int, inst string) (n int, e Event) {
		for _, ev := range c.Events[step] {
			if ev.Inst == inst {
				n++
				e = ev
			}
		}
		return
	}
	if n, e := count(0, "flute"); n != 1 || e.Len != 4 || math.Abs(e.Freq-440) > 1e-9 {
		t.Errorf("melody step 0: n=%d %+v", n, e)
	}
	if n, e := count(4, "flute"); n != 1 || e.Len != 2 {
		t.Errorf("melody step 4: n=%d %+v", n, e)
	}
	if n, _ := count(6, "flute"); n != 0 {
		t.Error("rest should not produce a note")
	}
	// bass R, held over '--' -> len 3, root C2
	if n, e := count(0, "bass"); n != 1 || e.Len != 3 || math.Abs(e.Freq-MidiFreq(36)) > 1e-6 {
		t.Errorf("bass step 0: n=%d %+v", n, e)
	}
	// second bar chord Am/C with useBass: R is the slash bass C
	if _, e := count(16, "bass"); math.Abs(e.Freq-MidiFreq(36)) > 1e-6 {
		t.Errorf("slash-chord bass should be C: %+v", e)
	}
	// F = root + 7 (second bar, step 19 -> A2+7)
	if _, e := count(19, "bass"); math.Abs(e.Freq-MidiFreq(45+7)) > 1e-6 {
		t.Errorf("fifth: %+v", e)
	}
	// pad 'C' emits three chord tones
	if n, _ := count(16, "pad"); n != 3 {
		t.Errorf("pad chord tones = %d", n)
	}
	// bell digit 1 on Am = minor third above A4-octave base
	if _, e := count(18, "bell"); math.Abs(e.Freq-MidiFreq(12*5+9+3)) > 1e-6 {
		t.Errorf("bell third: %+v", e)
	}
	vel := func(step int) float64 { _, e := count(step, "kick"); return e.Vel }
	if !(vel(0) == 1 && vel(8) == 0.75 && vel(15) == 0.45) {
		t.Errorf("drum vel = %v %v %v", vel(0), vel(8), vel(15))
	}
}

func TestCompileErrors(t *testing.T) {
	bad := []func(*Song){
		func(s *Song) { s.BPM = 0 },
		func(s *Song) { s.Chords = nil },
		func(s *Song) { s.Chords[0] = "Q" },
		func(s *Song) { s.Melody[0].Bars[0] = "A4:4" },
		func(s *Song) { s.Melody[0].Bars[0] = "Z9:16" },
		func(s *Song) { s.Melody[0].Bars[0] = "A4:x C5:16" },
		func(s *Song) { s.Parts[0].Pattern = "RR" },
		func(s *Song) { s.Parts[0].Pattern = "R?R-R--R--R--R--" },
		func(s *Song) { s.Drums[0].Pattern = "X" },
		func(s *Song) { s.Drums[0].Pattern = "X..............?" },
	}
	for i, mut := range bad {
		s := testSong()
		s.Chords = append([]string(nil), s.Chords...)
		s.Melody = []MelodyTrack{{Inst: "flute", Vel: 1, Bars: append([]string(nil), s.Melody[0].Bars...)}}
		s.Parts = append([]Part(nil), s.Parts...)
		s.Drums = append([]Drum(nil), s.Drums...)
		mut(&s)
		if _, err := Compile(s); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestLoopFrames(t *testing.T) {
	c, _ := Compile(testSong())
	// 32 steps at 120 bpm = 32 * 0.125 s = 4 s
	if got := c.Frames(); got != 4*SampleRate {
		t.Fatalf("frames = %d", got)
	}
	for _, name := range Names() {
		s, _ := Lookup(name)
		c, err := Compile(s)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := int(math.Round(float64(len(s.Chords)*16) * 60 / s.BPM / 4 * SampleRate))
		if c.Frames() != want {
			t.Errorf("%s frames %d want %d", name, c.Frames(), want)
		}
	}
}

func TestRenderThemes(t *testing.T) {
	for _, name := range Names() {
		s, _ := Lookup(name)
		a, err := RenderSong(s, 1)
		if err != nil {
			t.Fatal(err)
		}
		c, _ := Compile(s)
		if len(a) != c.Frames() {
			t.Fatalf("%s: len %d want %d", name, len(a), c.Frames())
		}
		peak, sum := 0.0, 0.0
		for _, v := range a {
			f := float64(v)
			if math.IsNaN(f) || math.IsInf(f, 0) || f < -1 || f > 1 {
				t.Fatalf("%s: bad sample %v", name, v)
			}
			peak = math.Max(peak, math.Abs(f))
			sum += f * f
		}
		rms := math.Sqrt(sum / float64(len(a)))
		if peak < 0.2 || rms < 0.02 {
			t.Errorf("%s too quiet: peak %.3f rms %.4f", name, peak, rms)
		}
		if d := math.Abs(float64(a[0] - a[len(a)-1])); d > 0.1 {
			t.Errorf("%s: seam jump %.3f", name, d)
		}
		b, _ := RenderSong(s, 1)
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("%s: not deterministic at %d", name, i)
			}
		}
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, ok := Lookup("nope"); ok {
		t.Fatal("unexpected")
	}
}

func TestRenderErrors(t *testing.T) {
	s := testSong()
	s.Parts[0].Inst = "kazoo"
	if _, err := RenderSong(s, 1); err == nil {
		t.Fatal("expected error for unknown instrument")
	}
	s = testSong()
	s.BPM = 0
	if _, err := RenderSong(s, 1); err == nil {
		t.Fatal("expected error for bad bpm")
	}
}

func TestRenderAllInstruments(t *testing.T) {
	s := Song{Name: "all", BPM: 120, Chords: []string{"C"},
		Melody: []MelodyTrack{{Inst: "lead", Vel: 1, Bars: []string{"C5:16"}}},
		Parts:  []Part{{Inst: "flute", Octave: 4, Vel: 1, Pattern: "0..............."}},
		Drums: []Drum{
			{Inst: "snare", Pattern: "X..............."},
			{Inst: "hat", Pattern: "..x............."},
			{Inst: "shaker", Pattern: "....o..........."},
		},
	}
	if _, err := RenderSong(s, 1); err != nil {
		t.Fatal(err)
	}
}
