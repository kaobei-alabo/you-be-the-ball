// Package music is a pure-Go port of pokesurvivor's music engine: songs as
// data (chords, melody bars, 16-step patterns, drums) compiled to events and
// rendered offline to PCM loops. It has no ebiten dependency.
//
// LICENCE NOTICE: the song data (songs.go), the compile rules and the
// instrument designs are ported from pokesurvivor's js/data/music.js and
// js/core/audio.js, Copyright 2026 JPTER78
// (https://github.com/JPTER78/pokesurvivor), licensed under the PolyForm
// Noncommercial License 1.0.0. The app and its games must therefore stay
// non-commercial. See shell/sound/CREDITS.md.
package music

import (
	"fmt"
	"math"
	"strconv"
)

// SampleRate is the render rate in Hz (matches the effect synth).
const SampleRate = 48000

var semitone = map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}

// accidental returns the semitone shift of s[i] ('#' or 'b') and whether it
// was one.
func accidental(s string, i int) (int, bool) {
	if i < len(s) {
		switch s[i] {
		case '#':
			return 1, true
		case 'b':
			return -1, true
		}
	}
	return 0, false
}

// ParseNote converts "A4", "C#5", "Bb4" to a MIDI note number (C4 = 60).
func ParseNote(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("music: empty note")
	}
	base, ok := semitone[s[0]]
	if !ok {
		return 0, fmt.Errorf("music: bad note %q", s)
	}
	acc, hasAcc := accidental(s, 1)
	i := 1
	if hasAcc {
		i = 2
	}
	oct, err := strconv.Atoi(s[i:])
	if err != nil || s[i:] == "" {
		return 0, fmt.Errorf("music: bad octave in note %q", s)
	}
	return 12*(oct+1) + base + acc, nil
}

// MidiFreq is the frequency in Hz of a MIDI note.
func MidiFreq(m int) float64 { return 440 * math.Pow(2, float64(m-69)/12) }

// Chord is a parsed chord symbol; pitch classes are 0..11.
type Chord struct {
	Root  int
	Minor bool
	Bass  int // differs from Root for slash chords such as C/E
}

func pitchClass(s string, i int) (pc, next int, err error) {
	if i >= len(s) {
		return 0, i, fmt.Errorf("missing note name")
	}
	base, ok := semitone[s[i]]
	if !ok {
		return 0, i, fmt.Errorf("bad note name %q", s[i])
	}
	acc, hasAcc := accidental(s, i+1)
	next = i + 1
	if hasAcc {
		next++
	}
	return (base + acc + 12) % 12, next, nil
}

// ParseChord parses "F", "Dm", "C/E", "F#m", "Dm/F".
func ParseChord(s string) (Chord, error) {
	root, i, err := pitchClass(s, 0)
	if err != nil {
		return Chord{}, fmt.Errorf("music: chord %q: %w", s, err)
	}
	c := Chord{Root: root, Bass: root}
	if i < len(s) && s[i] == 'm' {
		c.Minor = true
		i++
	}
	if i < len(s) && s[i] == '/' {
		bass, j, err := pitchClass(s, i+1)
		if err != nil {
			return Chord{}, fmt.Errorf("music: chord %q: %w", s, err)
		}
		c.Bass = bass
		i = j
	}
	if i != len(s) {
		return Chord{}, fmt.Errorf("music: chord %q: trailing %q", s, s[i:])
	}
	return c, nil
}
