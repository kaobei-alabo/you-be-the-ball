# Credits: `shell/sound`

`shell/sound/synth` (sound effects) and `shell/sound/music` (the songs the
app and its games play) are ports from
[pokesurvivor](https://github.com/JPTER78/pokesurvivor):

- **Sound effects** (`synth`): the recipes (waveforms, frequencies,
  durations, volumes and envelopes) from `js/core/audio.js`, synthesised at
  run time in Go.
- **Music** (`music`): the song data (chords, melodies, patterns and drums of
  "village", the app's song outside matches, and "forest", dodgeball's
  matches) from `js/data/music.js`, the sequencer rules (swing, chord and
  pattern compilation) and the instrument designs (flute, bell, pluck, bass,
  pad, drums) from `js/core/audio.js`. Songs are rendered to PCM loops in
  memory; no audio files are shipped.

Required Notice: Copyright 2026 JPTER78 (https://github.com/JPTER78/pokesurvivor)

Licence: [PolyForm Noncommercial License 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0/)
(full text in [`LICENSES/PolyForm-Noncommercial-1.0.0.md`](../../LICENSES/PolyForm-Noncommercial-1.0.0.md)).
The files under it are listed in [`NOTICE.md`](../../NOTICE.md); the rest of
the repository is under the MIT License ([`LICENSE`](../../LICENSE)).

## What this means

Every program built with `shell/sound` plays this music. Because the party
app and every game in it are built with these files, **the app may be used and
shared only as the PolyForm Noncommercial License 1.0.0 allows**: for
noncommercial purposes, as that licence defines them.

To use the framework commercially, replace `shell/sound/music` and
`shell/sound/synth` with songs and sounds you may use that way, and remove
dodgeball (its effects use `synth`'s recipes). Nothing else in `shell/sound`
comes from pokesurvivor: the music player (`music.go`) and the volumes are
this repo's own.
