package music

// Songs ported from pokesurvivor js/data/music.js (composed for that game,
// not Nintendo music), Copyright 2026 JPTER78
// (https://github.com/JPTER78/pokesurvivor), PolyForm Noncommercial 1.0.0.

var village = Song{
	Name: "village", BPM: 100, Swing: 0.18,
	Chords: []string{"F", "C/E", "Dm", "Bb", "F", "C", "Bb", "C",
		"Bb", "C", "Am", "Dm", "Gm", "C", "F", "F"},
	Melody: []MelodyTrack{{Inst: "flute", Vel: 1, Bars: []string{
		"A4:4 C5:2 A4:2 G4:4 F4:4", "G4:6 A4:2 C5:4 -:4", "D5:4 C5:2 A4:2 F4:4 A4:4", "G4:12 -:4",
		"A4:4 C5:2 F5:2 E5:4 D5:4", "C5:6 A4:2 G4:4 E4:4", "F4:4 G4:2 A4:2 D5:4 C5:4", "C5:12 -:4",
		"D5:2 D5:2 F5:4 D5:4 Bb4:4", "C5:2 C5:2 E5:4 G5:4 E5:4", "A5:6 G5:2 E5:4 C5:4", "D5:8 C5:4 A4:4",
		"Bb4:4 D5:4 G5:4 F5:2 D5:2", "E5:4 G5:2 E5:2 C5:4 Bb4:4", "A4:4 C5:4 F5:6 E5:2", "F5:12 -:4"}}},
	Parts: []Part{
		{Inst: "bass", Octave: 2, UseBass: true, Vel: 0.9, Pattern: "R--F--O-R--F--T-"},
		{Inst: "bell", Octave: 4, Vel: 0.5, Pattern: "0.1.2.1.3.2.1.2."},
		{Inst: "pad", Octave: 3, Vel: 0.9, Pattern: "C---------------"},
	},
	Drums: []Drum{
		{Inst: "kick", Pattern: "x.......x......."},
		{Inst: "snare", Pattern: "....o.......o..."},
		{Inst: "shaker", Pattern: "o.x.o.x.o.x.o.x."},
	},
}

var forest = Song{
	Name: "forest", BPM: 122,
	Chords: []string{"Dm", "C", "Bb", "A", "Dm", "C", "Bb", "A",
		"Bb", "C", "Dm", "Dm", "Bb", "C", "A", "A"},
	Melody: []MelodyTrack{{Inst: "flute", Vel: 1, Bars: []string{
		"D5:3 E5:1 F5:4 A5:4 G5:2 F5:2", "E5:6 D5:2 C5:4 E5:4", "F5:4 D5:4 Bb4:4 D5:4", "C#5:8 E5:4 A4:4",
		"D5:2 F5:2 A5:4 D6:4 C6:2 A5:2", "G5:4 E5:4 C5:4 E5:4", "F5:3 G5:1 F5:4 D5:4 Bb4:4", "A4:4 C#5:4 E5:4 A5:4",
		"D5:8 F5:8", "E5:8 G5:8", "A5:12 F5:4", "D5:16",
		"F5:4 E5:4 D5:4 C5:4", "E5:4 D5:4 C5:4 G4:4", "A4:8 C#5:8", "E5:16"}}},
	Parts: []Part{
		{Inst: "bass", Octave: 2, Vel: 0.9, Pattern: "R.R.R.R.F.F.O.F."},
		{Inst: "pluck", Octave: 4, Vel: 0.6, Pattern: "0.2.1.2.3.2.1.2."},
		{Inst: "pad", Octave: 3, Vel: 0.6, Pattern: "C-------C-------"},
	},
	Drums: []Drum{
		{Inst: "kick", Pattern: "X.....x.X......."},
		{Inst: "snare", Pattern: "....X.......X..."},
		{Inst: "hat", Pattern: "x.o.x.o.x.o.x.o."},
	},
}

// The songs' names.
const (
	// Village is calm: the app plays it on every screen but a match's.
	Village = "village"
	// Forest is D minor at 122 bpm, a driving groove with a 16-bar loop
	// (about 31 s): dodgeball's matches.
	Forest = "forest"
)

var songs = map[string]Song{Village: village, Forest: forest}

// Names lists the available songs in a stable order.
func Names() []string { return []string{Village, Forest} }

// Lookup returns the named song.
func Lookup(name string) (Song, bool) {
	s, ok := songs[name]
	return s, ok
}
