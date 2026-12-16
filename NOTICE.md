# Licences and notices

The project's own code is under the MIT License: see [`LICENSE`](LICENSE).

## Files under the PolyForm Noncommercial License 1.0.0

These files are ported from [pokesurvivor](https://github.com/JPTER78/pokesurvivor)
and stay under the [PolyForm Noncommercial License 1.0.0](LICENSES/PolyForm-Noncommercial-1.0.0.md),
not the MIT License:

- `shell/sound/synth/synth.go`, `recipes.go`, `synth_test.go` (sound-effect recipes and envelope constants)
- `shell/sound/music/note.go`, `song.go`, `inst.go`, `render.go`, `songs.go` (the songs, sequencer rules and instruments)
- `games/dodgeball/internal/art/courtgen/hash.go`, `sprite.go` (the court's hash and the sprite `outline` routine)

Required Notice: Copyright 2026 JPTER78 (https://github.com/JPTER78/pokesurvivor)

What was ported is described in [`shell/sound/CREDITS.md`](shell/sound/CREDITS.md)
and [`games/dodgeball/CREDITS.md`](games/dodgeball/CREDITS.md).

## What this means for the app

The party app and its games are built with these files (every build plays the
music). Because the app is built with them, the app may be used and shared
only as the PolyForm Noncommercial License 1.0.0 allows: for noncommercial
purposes, as that licence defines them. To use the rest of the code
commercially, replace every file listed above with code, songs and sounds you
may use that way.

## Fonts

The Fusion Pixel Font in `shell/ui/fonts` is under the SIL Open Font License 1.1
([`shell/ui/fonts/OFL.txt`](shell/ui/fonts/OFL.txt)). The licences of the fonts
it is built from are in [`shell/ui/fonts/LICENSES/`](shell/ui/fonts/LICENSES/).

## Go modules

Third-party Go modules keep their own licences. The packaged app carries the
licence files of every module compiled into it, and of Go itself, in
`Contents/Resources/licenses`. [`games/shechu/CREDITS.md`](games/shechu/CREDITS.md)
lists the modules 社畜亂打 adds.

github.com/libp2p/go-yamux/v5 v5.1.0 is under the Mozilla Public License 2.0;
its source code is at https://github.com/libp2p/go-yamux/tree/v5.1.0 and in the
Go module proxy (proxy.golang.org).
