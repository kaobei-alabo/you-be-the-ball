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
  - Licence: [PolyForm Noncommercial License 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0/), for `hash.go` and `sprite.go` only; the rest of the game's code is under the MIT License ([`LICENSE`](../../LICENSE)). See [`NOTICE.md`](../../NOTICE.md).

## Audio

Dodgeball's sound effects are synthesised at run time from recipes in
`shell/sound/synth`, and its match music is "forest" from
`shell/sound/music`; there are no audio files. Both are ported from
[pokesurvivor](https://github.com/JPTER78/pokesurvivor) (PolyForm
Noncommercial 1.0.0): the notice, the licence and what it means for the app
are in [`shell/sound/CREDITS.md`](../../shell/sound/CREDITS.md). In short,
because the app is built with these files (and with `hash.go` and `sprite.go`
above), the app may be used and shared only as the PolyForm Noncommercial License 1.0.0 allows: for noncommercial purposes, as that licence defines them.
