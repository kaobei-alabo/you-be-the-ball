package music

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	stepsPerBar = 16
	// Drum velocities for the pattern characters X / x / o.
	velLoud, velMid, velSoft = 1.0, 0.75, 0.45
)

// MelodyTrack is one melody line: one string per bar, "A4:4 C5:2 -:2"
// (note:length in sixteenths, "-" = rest).
type MelodyTrack struct {
	Inst string
	Vel  float64
	Bars []string
}

// Part is a pattern-driven line generated from the chords.
type Part struct {
	Inst    string
	Octave  int
	UseBass bool // R plays the slash-chord bass instead of the root
	Vel     float64
	Pattern string // 16 chars: R F O T 0-5 C - .
}

// Drum is one drum voice with a 16-char pattern (X loud, x mid, o soft, .).
type Drum struct {
	Inst    string
	Pattern string
}

// Song is a piece as data.
type Song struct {
	Name   string
	BPM    float64
	Swing  float64 // delay of off-beat eighths as a fraction of a step
	Chords []string
	Melody []MelodyTrack
	Parts  []Part
	Drums  []Drum
}

// Event is one note or drum hit at a step.
type Event struct {
	Inst string
	Freq float64 // Hz (unused for drums)
	Len  int     // length in steps
	Vel  float64
	Drum bool
}

// Compiled is a song flattened to per-step events.
type Compiled struct {
	Steps  int
	Events [][]Event
	BPM    float64
	Swing  float64
}

// StepSeconds is the duration of one sixteenth.
func (c *Compiled) StepSeconds() float64 { return 60 / c.BPM / 4 }

// Frames is the loop length in samples.
func (c *Compiled) Frames() int {
	return int(math.Round(float64(c.Steps) * c.StepSeconds() * SampleRate))
}

func chordTone(c Chord, i, base int) int {
	third := 4
	if c.Minor {
		third = 3
	}
	return base + c.Root + [...]int{0, third, 7, 12, 12 + third, 19}[i]
}

// Compile validates a song and flattens it to events.
func Compile(s Song) (*Compiled, error) {
	if s.BPM <= 0 {
		return nil, fmt.Errorf("music: song %q: bpm must be positive", s.Name)
	}
	if len(s.Chords) == 0 {
		return nil, fmt.Errorf("music: song %q: no chords", s.Name)
	}
	chords := make([]Chord, len(s.Chords))
	for i, name := range s.Chords {
		c, err := ParseChord(name)
		if err != nil {
			return nil, fmt.Errorf("music: song %q: %w", s.Name, err)
		}
		chords[i] = c
	}
	steps := len(chords) * stepsPerBar
	c := &Compiled{Steps: steps, Events: make([][]Event, steps), BPM: s.BPM, Swing: s.Swing}
	for _, tr := range s.Melody {
		if err := c.addMelody(tr); err != nil {
			return nil, fmt.Errorf("music: song %q: %w", s.Name, err)
		}
	}
	for b, ch := range chords {
		for _, p := range s.Parts {
			if err := c.addPart(b, ch, p); err != nil {
				return nil, fmt.Errorf("music: song %q: %w", s.Name, err)
			}
		}
		for _, d := range s.Drums {
			if err := c.addDrum(b, d); err != nil {
				return nil, fmt.Errorf("music: song %q: %w", s.Name, err)
			}
		}
	}
	return c, nil
}

func (c *Compiled) addMelody(tr MelodyTrack) error {
	for bi, bar := range tr.Bars {
		pos := 0
		for _, tok := range strings.Fields(bar) {
			name, lenStr, ok := strings.Cut(tok, ":")
			if !ok {
				return fmt.Errorf("melody token %q: want note:length", tok)
			}
			n, err := strconv.Atoi(lenStr)
			if err != nil || n <= 0 {
				return fmt.Errorf("melody token %q: bad length", tok)
			}
			if name != "-" {
				midi, err := ParseNote(name)
				if err != nil {
					return err
				}
				c.add((bi*stepsPerBar+pos)%c.Steps, Event{Inst: tr.Inst, Freq: MidiFreq(midi), Len: n, Vel: tr.Vel})
			}
			pos += n
		}
		if pos != stepsPerBar {
			return fmt.Errorf("melody bar %d %q: %d sixteenths, want %d", bi, bar, pos, stepsPerBar)
		}
	}
	return nil
}

func (c *Compiled) add(step int, e Event) { c.Events[step] = append(c.Events[step], e) }

func (c *Compiled) addPart(bar int, ch Chord, p Part) error {
	if len(p.Pattern) != stepsPerBar {
		return fmt.Errorf("part %s: pattern %q must be %d chars", p.Inst, p.Pattern, stepsPerBar)
	}
	base := 12 * (p.Octave + 1)
	third := 4
	if ch.Minor {
		third = 3
	}
	for s := 0; s < stepsPerBar; s++ {
		ch1 := p.Pattern[s]
		if ch1 == '.' || ch1 == '-' {
			continue
		}
		n := 1
		for s+n < stepsPerBar && p.Pattern[s+n] == '-' {
			n++
		}
		step := bar*stepsPerBar + s
		emit := func(midi int) {
			c.add(step, Event{Inst: p.Inst, Freq: MidiFreq(midi), Len: n, Vel: p.Vel})
		}
		switch {
		case ch1 == 'R' && p.UseBass:
			emit(base + ch.Bass)
		case ch1 == 'R':
			emit(base + ch.Root)
		case ch1 == 'F':
			emit(base + ch.Root + 7)
		case ch1 == 'O':
			emit(base + ch.Root + 12)
		case ch1 == 'T':
			emit(base + ch.Root + third)
		case ch1 == 'C':
			for i := 0; i < 3; i++ {
				emit(chordTone(ch, i, base))
			}
		case ch1 >= '0' && ch1 <= '5':
			emit(chordTone(ch, int(ch1-'0'), base))
		default:
			return fmt.Errorf("part %s: bad pattern char %q", p.Inst, ch1)
		}
	}
	return nil
}

func (c *Compiled) addDrum(bar int, d Drum) error {
	if len(d.Pattern) != stepsPerBar {
		return fmt.Errorf("drum %s: pattern %q must be %d chars", d.Inst, d.Pattern, stepsPerBar)
	}
	for s := 0; s < stepsPerBar; s++ {
		var v float64
		switch d.Pattern[s] {
		case '.':
			continue
		case 'X':
			v = velLoud
		case 'x':
			v = velMid
		case 'o':
			v = velSoft
		default:
			return fmt.Errorf("drum %s: bad pattern char %q", d.Inst, d.Pattern[s])
		}
		c.add(bar*stepsPerBar+s, Event{Inst: d.Inst, Vel: v, Drum: true, Len: 1})
	}
	return nil
}
