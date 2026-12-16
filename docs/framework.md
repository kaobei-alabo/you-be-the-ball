# Code layout

`framework/` is what every game builds on and imports no game; `games/` holds the games, each in its own folder. CI checks that `framework/` imports nothing from `games/`, `shell/` or Ebitengine, and each game keeps its code under its own `internal/`, so games cannot import each other.

To write a game, see [`developing-a-game.md`](developing-a-game.md) (Chinese). The command-line tool and the room core's guarantees are in [`cli.md`](cli.md); the design in [`DESIGN.md`](../DESIGN.md).

## Packages

| Package | Responsibility |
| --- | --- |
| `framework/game` | The `Game` interface: `Initial`, `Decide` and deterministic `Apply`; optionally `Finisher` (the game ends itself) and `Resulter` (what a record keeps, such as the score). `Info.PlayerStep` asks for a seat count in steps (2: an even number, for two even teams; `Info.Fits` checks a count). `Info.Options` declares the choices a room offers before a match, as data; a game's rules may link them with `Adjuster`. To add a game to the CLI, implement `game.Game` and point `play` in `cmd/you-be-the-ball/repl.go` at it. |
| `framework/consensus/room` | The lobby (admission, private invites, start), the started game's state and its pure `Apply`, retry receipts, expiry, records, moves files and their replay. No network IO. |
| `framework/consensus/lan` | The lobby protocol and Raft replication (hashicorp/raft) of the game after the start, on a `framework/node`. Parked for v1 [spec D13]. |
| `framework/node` | This program on the network: a lasting libp2p identity per profile, links whose other end is authenticated (`PeerOf`), mDNS discovery, invites, and blocking a peer. |
| `framework/session` | The party room: members in the order they joined, a character each (a taken one is swapped for the first free), at most one per character, kicking, the game, its options (the host's, kept through a change of host) and who plays, computer seats, starting a match (refused with `ErrPlayerStep` when the count cannot be split as the game asks; the lobby says 「要雙數」 before the host tries). The room is itself a turn-based game on `framework/turn`, so when the host leaves, the first to join who is still here takes over; a member whose link drops keeps their place for 10 seconds. `Browse` lists rooms nearby. |
| `framework/play` | A host-authoritative link over any `net.Conn` (TCP or libp2p): commands, updates merged for slow guests, timeouts, and one guest input per frame in order. The dodgeball's LAN play runs on it. |
| `framework/turn` | A turn-based game kept in step without Raft: the host decides each move and sends everyone the whole game. A `Member` outlives its host: the next in order hosts from the copy every member has, and steps go on from the same version. Like `lan.Player`, it implements `game.Sync`. |
| `framework/realtime` | Runs a `game.RealtimeGame` between a host and guests over `framework/play`: seats (over libp2p only the player's own, which they take back on a new link), Away and Back, pausing, the end, and the guest's pacing. |
| `framework/gametest` | Runs a game's rules in a Go test: no screen, no network; checks that a turn game replays. |
| `framework/home` | Profiles and `config.json` under `~/.you-be-the-ball`. |
| `shell` | Where a game meets the app: `shell.Register`, the screen interfaces, and the match `Scene` (the ESC menu every game shares, pausing, the end) over the room's links. A real-time view that implements `Detailed` (such as a 3D scene) draws on a screen twice 768x432; the app's menu, notices and Tab cards stay 768x432, scaled up crisply (`Overlay`). |
| `shell/ui` | What every screen draws with: the pixel fonts (with Chinese), the palette, text, panels, lists, text fields, the cast standing and in portrait, and the keys every game shares (ESC, Tab and F11 are the app's; arrows/WASD, Space/Enter, X/Backspace mean the same everywhere; other letters, by physical key, are a game's own through `Letter`/`HoldsLetter`). |
| `shell/sound` | The one audio output, the app's music and effects volumes, and the music: one song at a time for the whole program (`PlayMusic`), the app's outside matches, a game's in its own. Its songs and effect recipes are PolyForm Noncommercial (`shell/sound/CREDITS.md`; the files are listed in [`NOTICE.md`](../NOTICE.md)). |
| `shell/party` | The party app's screens: home, rooms nearby, invites, settings, the room's lobby (everyone on a stage in their character; the game and its options, who plays and the computer; a character picker) and its matches. |
| `characters` | The cast every game shares: a player picks one in the room's lobby and keeps it from game to game; a seat carries it in `Seat.Look`. `Extras` are shared characters nobody picks (dodgeball's boss). `characters/avatar` draws them, and the two dogs, as pixel art from their traits (standing and the portrait; a game draws more poses with it); `characters/sprites` holds the cast drawn ahead of time (`go run ./characters/cmd/sprites`). No Ebitengine. |
| `games/counter` | The test game, with one option (a target to count to); `games/counter/screen` is its screen. |
| `games/dodgeball` | The dodgeball game (see below). |
| `games/shechu` | 社畜亂打, a 3D lane-pushing team game (see below). |
| `cmd/party` | The party app: rooms on the LAN, every registered game. `-profile` picks another identity, to play two on one computer. `Version` is the app's version: only players with the same one play together. It is `dev` in a source build; a release build sets it with `-ldflags "-X main.Version=…"` (see [`releasing.md`](releasing.md)). |
| `cmd/you-be-the-ball` | The CLI. `cmd/demo` is the offline demo. |

`framework/game` and `framework/consensus/room` use only the standard library.

## 躲避球 (games/dodgeball)

Rules and design notes are in [`games/dodgeball/docs/spec.md`](../games/dodgeball/docs/spec.md) (Chinese), coding conventions in [`games/dodgeball/docs/guideline.md`](../games/dodgeball/docs/guideline.md), and asset/audio licences in [`games/dodgeball/CREDITS.md`](../games/dodgeball/CREDITS.md). It has no app of its own: it runs in the party app like any game. Its room options are 難度, 球速 and 減速; everyone plays the character they have in the room.

- **Code:** game packages live under `games/dodgeball/internal/` (`sim` is the deterministic rules at 60 TPS, `ai`, `render`, `view`, `art`, `audio`, …). `rules` and `screen` are dodgeball on the framework's interfaces (`game.RealtimeGame` and `shell.RealtimeView`), and `games/dodgeball.Game` is what the party app registers; its sounds go through the app's audio output (`shell/sound`).
- **Tools** in `games/dodgeball/cmd/`: `avatar` regenerates dodgeball's sprite sheets in `assets/sprites` with the shared drawing layer (`characters/avatar`), from the cast (`characters/characters.json`) and the boss, a shared extra (`characters/extras.json`); `balance` plays AI-vs-AI matches to tune difficulty; `courtpreview` renders the court.
- **Licence note:** the sound effects and music (`shell/sound/synth`, `shell/sound/music`) and two court files (`internal/art/courtgen/hash.go`, `sprite.go`) are ported from a project under the PolyForm Noncommercial License 1.0.0, so the app and its games may be used and shared only as that licence allows (for noncommercial purposes, as it defines them); see `shell/sound/CREDITS.md` and [`NOTICE.md`](../NOTICE.md). The rest of the code is under the MIT License ([`LICENSE`](../LICENSE)).
- **Tests:** `go test -short ./...` skips the game's long AI matches. `go test -race ./...` also runs the game's sprite, audio and AI suites, which are slow under `-race`. Run on a busy machine, the `lan` timing tests (e.g. `TestThirtyTwoPlayersMoveAtOnce`) can then miss their deadlines; they pass when run alone (`go test -race ./framework/...`).

## 社畜亂打 (games/shechu)

Rules are in [`games/shechu/docs/spec.md`](../games/shechu/docs/spec.md) (Chinese), the design and code plan in [`design.md`](../games/shechu/docs/design.md) and [`architecture.md`](../games/shechu/docs/architecture.md), the map in [`map.md`](../games/shechu/docs/map.md), and licences in [`games/shechu/CREDITS.md`](../games/shechu/CREDITS.md). It is drawn in 3D with [Tetra3D](https://github.com/solarlune/tetra3d) on a picture larger than the app's 768x432, and made for Apple Silicon Macs. The room picks it like any game; the game splits the teams itself and everyone picks a 社畜 inside the match.

- **Code:** game packages live under `games/shechu/internal/`. The rules side (`world`, `phys`, `kit`, `sim`, `rules`, `view`, `worldgen`, `models`, `devdrive`, `proof`, `bot`) imports no Ebitengine or Tetra3D, and CI checks that; `scene3d`, `hud`, `audio` and `screen` draw and play it.
- **Tools** in `games/shechu/cmd/`, never registered in the app: `devplay` plays a match on one machine without the app: you are seat 0, and the other seats are real network guests in the same process pressing scripted keys (add `-bots 5` to make them computer players instead); `mapcheck` checks the map; `shechu3d` looks at the generated 3D world and models outside a match.

  ```sh
  go run ./games/shechu/cmd/devplay -seats 6 -drive lane -pick 業務
  ```
- **Tests:** CI runs the rules side under `-race -short`; `-short` keeps the long walks and soaks short.
