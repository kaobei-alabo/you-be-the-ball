# you-be-the-ball

A Go prototype for small, player-hosted game rooms on a LAN. One player creates a room and starts it once everyone is connected. From then on every player can move at any time, and every player keeps an identical copy of the game in memory. One player, the host, only puts the moves into one order: moves made at the same time are agreed on together, and when two conflict under the game's rules, the one that reached the host first wins. If the host drops out of a game of three or more, another player takes over. The bundled counter is a test game, not part of the library.

## Party app

One app for the whole party: open a room or find one nearby, pick a character, and the host chooses the game and who plays. Players on the same LAN find each other by themselves; an invite (copied in the room, pasted on the home screen) works where they do not.

```sh
go run ./cmd/party                    # you
go run ./cmd/party -profile second    # a second player on the same computer
```

Keys are the same in every game: arrows or WASD move, Space or Enter confirms, X or Backspace cancels, any other letter is the game's own, ESC goes back (in a match it opens the menu), hold Tab in a match to see who is in the room, F11 for full screen.

## Offline demo

From the project root. The project needs Go 1.26; an older Go downloads it automatically, along with the modules, on first use:

```sh
go run ./cmd/demo
go test -race ./...
```

The demo runs three players (Alice hosts, Bob, Carol) in one process over 127.0.0.1. Alice is cut off, Bob or Carol takes over, and Bob's retried move returns its original receipt. It ends with `All players: counter=2 v4 finished; host changed from Alice to Bob` (or `Carol`).

## LAN quick start

Build the CLI:

```sh
go build -o bin/you-be-the-ball ./cmd/you-be-the-ball
```

Run each player in their own terminal or on their own machine. The binary is self-contained, so you can copy it to another machine with the same OS and architecture.

```sh
# Alice: host a room for three and leave it running. It prints an `Invite:` token.
./bin/you-be-the-ball host -players 3

# Bob and Carol: optionally look for open rooms, then join with the token.
./bin/you-be-the-ball find
./bin/you-be-the-ball join 'TOKEN'
```

Then type these commands into the running processes, in order:

| Where | Type | Expect |
| --- | --- | --- |
| Alice | `status`, then `start` | `phase=lobby online=3/3 …`, then `Started`. Only the host can start. Everyone prints `* game started`. |
| Bob | `inc bob-1` | `committed bob-1 at v2`. |
| Alice | `offline` | `Offline`, and a second later `* paused: no host reachable`. Within about a second Bob and Carol print `* host is now …`: `me` on the new host, the last 8 characters of its peer ID on the other. |
| Carol | `inc carol-1` | `committed carol-1 at v3`. |
| Bob | `inc bob-1` | `committed bob-1 at v2` again: the retry returns the original receipt. |
| Alice | `online`, then `status` | `* host is now …`, then `version=3 counter=2`, like the others. |
| Bob | `invite` | `Invite: …`, a token for a player whose program restarted (see Quitting). |
| New host | `finish` | `Finished`. Every player prints `* game finished; record saved to …`. `quit` exits; then `replay` lists the game and `replay -profile host ROOM_ID` plays it back (see Replays). |

With two players only the creator hosts. If the guest goes offline, the host keeps playing and the guest catches up when it returns. If the host goes offline, the guest's moves fail and `status` shows `paused` until the host is back. If the host quits, the game ends for both: each records it as `interrupted`, and the guest prints `* room closed` (a guest that is offline at that moment stays paused until it quits too). A guest whose program restarted can rejoin (see Quitting); the creator cannot: once its program has closed, the game is over.

- **One machine:** give every player its own profile and pass `-listen /ip4/127.0.0.1/tcp/0` (and `-mdns=false` to the host), for example `join -profile carol -listen /ip4/127.0.0.1/tcp/0 'TOKEN'`.
- **Nothing found:** `find` browses for 8 seconds and lists only public lobbies that are not full. Otherwise paste the host's invite. The host listens on TCP 42042 by default; the other players on a random port.
- **Private rooms:** `host -private` is not advertised and needs the full invite, which carries a secret. Share it only with intended players.
- **Quitting and coming back:** with three or more players, a host that quits hands over to another player first. Nobody new can take a seat once the game has started, but a player who quit, or whose program restarted, comes back with `join -profile <the profile it played with>` (`host` for the creator by default) and the invite of a player whose program is still running: the original one while the creator's first program runs, otherwise a fresh one from any player's `invite` command (a player's invite goes stale when its program restarts). It prints `Rejoined at v…`. This needs a host, so most of the other players must be online, and it does not apply to the creator of a two-player game.

## Where game data is stored

By default, everything the CLI writes goes under `.you-be-the-ball` in your home directory (`%USERPROFILE%\.you-be-the-ball` on Windows), not in the project or the directory you launch from.

```text
~/.you-be-the-ball/
  config.json                 # optional defaults
  host/identity.key           # this player's peer identity
  host/games/<roomID>.json    # result of a game this player was in
  host/games/<roomID>.moves   # its moves, for replays
  join/identity.key
  find/identity.key           # LAN browser identity
```

- **Profiles:** `host`, `join` and `find` each use the folder named after them, created on first use. The CLI prints `Data directory:` at startup. `-profile NAME` uses `~/.you-be-the-ball/NAME/` instead, for a second room or player on one machine. Run only one process per profile: in a started game a second one takes the seat from the first, which stops counting and shows `paused`, while the second may fail to rejoin. If another player is offline then, the game pauses for everyone until that player is back. To recover, stop both and rejoin once.
- **The result:** every player writes `games/<roomID>.json` in its own profile once, when the game finishes or expires, or with status `interrupted` when that player quits mid-game. It holds `Status`, `Version` (the number of steps: the start, each move, and the finish or expiry if there was one), `Players` and `Result`, the game's final state or what the game keeps of it, such as the score. `jq '{Status, Version, Players}' ~/.you-be-the-ball/host/games/*.json` shows the outcome and `jq -r '.Result | @base64d'` the result. It is kept until you delete it.
- **The moves:** while playing, every player appends each move to `games/<roomID>.moves`: its version, the mover's peer ID, the command ID and the game's event. Treat the file as the game's private history. Writing is buffered, so a crash loses at most about the last second. Neither file holds an invite secret.
- **How long moves are kept:** 3 days after the file was last written; it is then removed the next time the program runs for that profile. `"keep_moves":"24h"` in `config.json` changes that (Go durations: `h`, `m`, `s`; no `d`). `"0"` writes none and removes the existing ones, except of a game that may still be going. `-keep-moves` on `host` or `join` overrides it for that run only.
- **Gaps:** a player that was not running, or was offline for more than about 1,024 moves, is brought up to date without the moves it missed, so its own file lacks them. Players who stayed connected have them all. A replay stops at a gap, or at a missing end, and says so.
- **Replays:** `replay` lists the games with moves, newest first, with when they were last played and their status; `replay ROOM_ID` (or a `.moves` file) plays one back; the count excludes the finish or expiry. Without `-profile` or `-dir` it looks in every profile.

  ```text
  $ ./bin/you-be-the-ball replay -profile alice 2e7329a529397f75b85cba0a4f426881
  Room 2e7329a529397f75b85cba0a4f426881, players x6Fw2Zwr PY2K6YGD dLSbgmcD
  v2 dLSbgmcD b1 counter=1
  v3 PY2K6YGD c1 counter=2
  v4 x6Fw2Zwr a1 counter=3
  v5 PY2K6YGD c2 counter=4
  v6 dLSbgmcD b2 counter=5
  v7 finish
  5 moves replayed
  ```
- **Keep `identity.key` private.** It is the player's private key and stays across games. Delete a profile folder to start fresh.
- **Expiry:** a room lasts 72 hours from creation, or less with `host -ttl 10m`. After that no moves are accepted and the game is recorded as `expired`.

To change the defaults, create `~/.you-be-the-ball/config.json` with only the fields you need:

```json
{"host_listen":"/ip4/0.0.0.0/tcp/42043", "players":2, "private":true}
```

`peer_listen`, `mdns` and `keep_moves` are also supported. Flags override the config file.

`-dir PATH` uses that folder instead of a profile. To keep the identity in a `.p2p-NAME` folder from an older build, stop that process and run `migrate PATH/.p2p-NAME` before you first use profile `NAME`. It moves the folder (same filesystem only) to `~/.you-be-the-ball/NAME` and never overwrites an existing profile. An old `room.json` in it is not used.

## What changed for players

- Every player, not only the host, must accept incoming connections: allow the program through your firewall, or give it a fixed port with `-listen /ip4/0.0.0.0/tcp/PORT` (or `peer_listen`) and open that port.
- Builds from before this change cannot join; they are told to upgrade.

## Layout

`framework/` is what every game builds on and imports no game; `games/` holds the games, each in its own folder. CI checks that `framework/` imports nothing from `games/` or Ebitengine, and each game keeps its code under its own `internal/`, so games cannot import each other.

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
| `shell` | Where a game meets the app: `shell.Register`, the match `Scene` (the ESC menu, pausing, the end) over the room's links. |
| `shell/ui` | What every screen draws with: the pixel fonts (with Chinese), the palette, text, panels, lists, text fields, the cast standing and in portrait, and the keys every game shares (ESC, Tab and F11 are the app's; arrows/WASD, Space/Enter, X/Backspace mean the same everywhere; other letters, by physical key, are a game's own through `Letter`/`HoldsLetter`). |
| `shell/sound` | The one audio output, the app's music and effects volumes, and the music: one song at a time for the whole program (`PlayMusic`), the app's outside matches, a game's in its own. Its songs and effect recipes are PolyForm Noncommercial (`shell/sound/CREDITS.md`). |
| `shell/party` | The party app's screens: home, rooms nearby, invites, settings, the room's lobby (everyone on a stage in their character; the game and its options, who plays and the computer; a character picker) and its matches. |
| `characters` | The cast every game shares: a player picks one in the room's lobby and keeps it from game to game; a seat carries it in `Seat.Look`. `Extras` are shared characters nobody picks (dodgeball's boss). `characters/avatar` draws them, and the two dogs, as pixel art from their traits (standing and the portrait; a game draws more poses with it); `characters/sprites` holds the cast drawn ahead of time (`go run ./characters/cmd/sprites`). No Ebitengine. |
| `shell` | Where a game meets the app: `Register`, the screen interfaces, and the `Scene` that runs a match with the ESC menu every game shares. A real-time view that implements `Detailed` (such as a 3D scene) draws on a screen twice 768x432; the app's menu, notices and Tab cards stay 768x432, scaled up crisply (`Overlay`). |
| `games/counter` | The test game, with one option (a target to count to); `games/counter/screen` is its screen. |
| `games/dodgeball` | The dodgeball game (see below). |
| `games/shechu` | 社畜亂打, a 3D lane-pushing team game (see below). |
| `cmd/party` | The party app: rooms on the LAN, every registered game. `-profile` picks another identity, to play two on one computer. |
| `cmd/you-be-the-ball` | The CLI. `cmd/demo` is the offline demo. |

`framework/game` and `framework/consensus/room` use only the standard library. To write a game, see [`docs/developing-a-game.md`](docs/developing-a-game.md).

## Guarantees and limits

- **Retries:** use a fresh command ID for each action and retry it with the same ID. A move that failed with `no host reachable` may still have counted; retrying returns its original receipt instead of counting twice. The automatic retries inside one `inc` (or `lan.Player.Submit`) are covered at any move rate. A retry by hand is recognised until that player has made 1,024 further moves; after that the ID counts as a new move. Once the game is over a retry gets `game is over` (`room expired` after expiry). IDs are scoped to the player and room.
- **Moving:** every player can move at any time; the host checks every move that has reached it against the game's rules, in arrival order (of two conflicting moves the first counts, the other gets the game's error), and has the players agree on all of them in one round instead of one round each. With 5 ms of simulated network delay each way, 8 players moving at once made about 320 moves per second with one move in flight each (1,100 with four each), against about 90 when the host agreed on one move at a time; a move made alone takes as long as before.
- **Agreement:** a move counts once a majority of the players hold it (with two players: once the host does). Only one order of moves can count: a host cut off from most of the players cannot commit anything. Every player sees the same state at the same version; a player can lag by a few milliseconds, or by up to about a second after being offline. A move returns once the mover's own copy holds it (or at most a second after it counted).
- **Hosts:** hosting is a role in agreeing on the order, not a turn: the host's own moves go into the same order as everyone else's. The creator hosts first. If the host drops out, the remaining players pick a random successor. With two players only the creator can host.
- **Limits:** 2–32 players, 4 KiB per game payload, any number of moves. There is no internet lobby, NAT traversal, relay or anti-cheat. This is not frame-by-frame action networking.

`DESIGN.md` describes the current design and the original proposal.

## Dodgeball game

`games/dodgeball` is an office dodgeball game in Go + [Ebitengine](https://ebitengine.org) where the boss launches himself as the ball, and every employee he hits joins the outfield. In the party app (`go run ./cmd/party`) a room chooses it like any game: its difficulty and speeds are the room's options, the computer fills the seats asked for, and everyone plays the character they have in the room. It has no app of its own: alone, a room is you and the computer. Rules and design notes are in [`games/dodgeball/docs/spec.md`](games/dodgeball/docs/spec.md) (Chinese), coding conventions in [`games/dodgeball/docs/guideline.md`](games/dodgeball/docs/guideline.md), and asset/audio licences in [`games/dodgeball/CREDITS.md`](games/dodgeball/CREDITS.md).

```sh
go run ./cmd/party      # 躲避球 is one of the room's games
go test -short ./...    # the game's long AI matches are skipped with -short
```

- **Code:** game packages live under `games/dodgeball/internal/` (`sim` is the deterministic rules at 60 TPS, `ai`, `render`, `view`, `art`, `audio`, …). `rules` and `screen` are dodgeball on the framework's interfaces (`game.RealtimeGame` and `shell.RealtimeView`), and `games/dodgeball.Game` is what the party app registers; its sounds go through the app's audio output (`shell/sound`). Its tools are in `games/dodgeball/cmd/`: `avatar` regenerates dodgeball's sprite sheets in `assets/sprites` with the shared drawing layer (`characters/avatar`), from the cast (`characters/characters.json`) and the boss, a shared extra (`characters/extras.json`); `balance` plays AI-vs-AI matches to tune difficulty; `courtpreview` renders the court.
- **Licence note:** the sound effects and music (`shell/sound/synth`, `shell/sound/music`) are ported from a PolyForm Noncommercial project, so the app and its games must stay non-commercial; see `shell/sound/CREDITS.md`.
- **Tests:** `go test -race ./...` also runs the game's sprite, audio and AI suites, which are slow under `-race`. Run on a busy machine, the `lan` timing tests (e.g. `TestThirtyTwoPlayersMoveAtOnce`) can then miss their deadlines; they pass when run alone (`go test -race ./framework/...`).

## 社畜亂打

`games/shechu` is 社畜亂打, a team game in the style of lane-pushing games: two companies' office workers (社畜) push minion waves down three streets of a night-time office district and try to bring down the other company's headquarters. It is for 2, 4 or 6 seats (1v1, 2v2 or 3v3, an even number), and seats can be computer players: to practise alone, open a room by yourself, choose 社畜亂打, set 電腦補位 to 5 and start a 3v3 with five computer players (the room option 電腦強度 makes them 簡單 or 普通). If someone drops out during a match, a computer player takes over their 社畜 two seconds later and hands it back when they reconnect. It is drawn in 3D with [Tetra3D](https://github.com/solarlune/tetra3d) on a picture larger than the app's 768x432, and made for Apple Silicon Macs. The room picks it like any game; the game splits the teams itself and everyone picks a 社畜 inside the match. Arrows or WASD move, Space attacks, J K L (or Q E R) are the three abilities, and holding X shows your kit card and the big map; abilities and attacks always aim at the nearest target. Rules are in [`games/shechu/docs/spec.md`](games/shechu/docs/spec.md) (Chinese) and licences in [`games/shechu/CREDITS.md`](games/shechu/CREDITS.md). To try a match on one machine without the app, run the developer tool: you are seat 0, and the other seats are real network guests in the same process pressing scripted keys (add `-bots 5` to make them computer players instead):

```sh
go run ./games/shechu/cmd/devplay -seats 6 -drive lane -pick 業務
```
