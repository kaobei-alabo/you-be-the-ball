# Credits

## Art & fonts

- **Font: Fusion Pixel Font** (12px and 8px, proportional, Traditional Chinese `zh_hant` builds; release 2026.11.10)
  - Author: TakWolf, Copyright (c) 2022
  - Licence: SIL Open Font License 1.1 (full text in `shell/ui/fonts/OFL.txt`; licences of the fonts it is derived from — Ark Pixel, Cubic 11, Galmuri, BoutiqueBitmap7x7, Misaki, Miseki Bitmap — in `shell/ui/fonts/LICENSES/`)
  - Source: https://github.com/TakWolf/fusion-pixel-font
  - Titles use the 12px font drawn at exactly 2× (24 px, `art.TitleFace`); no other font file is involved.
- **Character and dog sprites, crown, collar**: hand-authored pixel parts (the shared layer, `characters/avatar`) assembled by `cmd/avatar` from per-character traits in `characters/characters.json` (the shared cast) and `characters/extras.json` (the boss); no photo pixels are used.
- **Office court, desks, furniture and props**: procedurally generated in this repo
  (`internal/art/courtgen`); every sprite (monitors, screens, keyboards, chairs,
  plants, sofas, shelves…) is drawn in code here. The look is inspired by
  Gather Town's office art (32 px tiles, soft palette); none of its tiles or
  images are used or copied.
  The court painter follows the tile-painting technique of
  [pokesurvivor](https://github.com/JPTER78/pokesurvivor) (`js/world/tiles.js`:
  tone ramps, 8-neighbour autotiling), and ports its
  deterministic hash (`js/core/util.js`) and sprite `outline` routine to Go
  (`internal/art/courtgen/hash.go`, `sprite.go`). No pokesurvivor images are used.
  - Required Notice: Copyright 2026 JPTER78 (https://github.com/JPTER78/pokesurvivor)
  - Licence: [PolyForm Noncommercial License 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0/)

## Audio

All sound effects are synthesised at run time in Go (`internal/audio/synth`);
there are no audio files. The sound recipes (waveforms, frequencies, durations,
volumes and envelopes) are ported from the sound-effect code of
[pokesurvivor](https://github.com/JPTER78/pokesurvivor) (`js/core/audio.js`).

The background music is also generated at run time, by a Go port of
pokesurvivor's music engine (`internal/audio/music`): the song data
(chords, melodies, patterns and drums of the "village" menu theme and the
"forest" match theme, from `js/data/music.js`), the sequencer rules (swing,
chord/pattern compilation) and the instrument designs (flute, bell, pluck,
bass, pad, drums, from `js/core/audio.js`). Songs are rendered to PCM loops in
memory; no music files are shipped.

Required Notice: Copyright 2026 JPTER78 (https://github.com/JPTER78/pokesurvivor)

Licence: [PolyForm Noncommercial License 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0/)

Because of this licence, this game must stay non-commercial: no charging for
it and no advertising.
