# You be the ball

A party app for players on the same local network. One player opens a room, friends nearby join it, and the host picks a game to play together.

<img src="docs/images/lobby.png" width="768" alt="A room lobby: six players stand on the stage in their characters, with 躲避球 and its options chosen">

## Download and play

The first release runs on Apple Silicon Macs (M1 or later) with macOS 12 Monterey or later. Every player needs their own Mac with the app, on the same Wi-Fi or wired network.

1. Download `you-be-the-ball-<version>-macos-arm64.zip` from the [latest release](https://github.com/kaobei-alabo/you-be-the-ball/releases/latest) and unzip it.
2. Move `You be the ball.app` to Applications.
3. The app is not signed with an Apple Developer ID, so the first launch takes extra steps. After that it opens like any other app.
   - Double-click the app. macOS says it could not verify it; click Done.
   - Open System Settings > Privacy & Security, scroll down to Security and click Open Anyway (the button stays for about an hour after you tried to open the app). Enter your login password, then click Open.
   - On macOS 12 to 14 you can instead Control-click the app, choose Open, then click Open again. On macOS 12 the Open Anyway button is in System Preferences > Security & Privacy > General.
   - Or, in Terminal: `xattr -dr com.apple.quarantine "/Applications/You be the ball.app"`
4. When macOS asks whether the app may find devices on your local network, or accept incoming connections, click Allow. Without it, the app cannot find or reach the other players. You can change it later in System Settings > Privacy & Security > Local Network.

Everyone in a room must run the same version. A room from another version shows 版本不同.

## Playing together

- **建立房間** opens a room. You are its host (房主).
- **附近的房間** lists rooms on the same network; pick one to join.
- **貼上邀請碼** joins with an invite, for when a room does not show up nearby. In the room, **複製邀請碼** copies yours to share.
- In the room the host picks the game on the **遊戲** row, its options below it, who plays on **參加者**, and how many computer players fill seats on **電腦補位**. **開始** starts the match. Everyone picks a character with **選角色**.
- If the host leaves, another player takes over the room. A 躲避球 or 社畜亂打 match in progress ends when its host leaves.

Keys are the same everywhere: arrows or WASD move, Space or Enter confirms, X or Backspace cancels, and other letters are a game's own. ESC goes back (in a match it opens the menu), hold Tab in a match to see who is in the room, and F11 switches full screen.

## The games

### 躲避球

<img src="docs/images/dodgeball-1.png" width="400" alt="躲避球 on day 43: the boss flies as the ball and hits an employee on the M carpet"> <img src="docs/images/dodgeball-2.png" width="400" alt="The 魔塔斯的狗 cut-in: two white dogs in a golden ring as the hit employee joins the boss">

Office dodgeball. The boss, 魔塔斯, launches himself as the ball, and every employee he hits becomes one of his dogs and joins the outfield. The employees win if someone is still standing at the 45-day deadline.

- **Players:** 2 to 13, computer players included.
- **Keys:** arrows or WASD move; in the outfield, Space launches you.
- **Alone:** open a room, choose 躲避球, set 電腦補位 and start.
- **Rules:** [`games/dodgeball/docs/spec.md`](games/dodgeball/docs/spec.md) (Chinese).

### 社畜亂打

<img src="docs/images/shechu-1.png" width="400" alt="A 社畜亂打 fight: the blue 設計師 casts 改稿第 27 版 on red minions at a night-time crossroads"> <img src="docs/images/shechu-2.png" width="400" alt="The 社畜亂打 pick screen with all 14 社畜 and both teams' picks">
<img src="docs/images/shechu-3.png" width="400" alt="Holding X in 社畜亂打: the 工程師's kit card beside the big map of 爆肝特區">

A 3D team game in the style of lane-pushing games. Two companies' office workers (社畜) push minion waves down three streets of a night-time office district to bring down the other company's headquarters. Everyone picks a 社畜 inside the match.

- **Players:** 2, 4 or 6 (1v1, 2v2 or 3v3). Seats can be computer players, and a computer player takes over two seconds after anyone drops out, until they return.
- **Keys:** arrows or WASD move, Space attacks, J K L (or Q E R) are the three abilities, and holding X shows your kit card and the big map. Attacks and abilities aim at the nearest target.
- **Alone:** open a room, choose 社畜亂打, set 電腦補位 to 5 and start a 3v3. 電腦強度 makes the computer 簡單 or 普通.
- **Rules:** [`games/shechu/docs/spec.md`](games/shechu/docs/spec.md) (Chinese).

### 計數器 (counter)

<img src="docs/images/counter.png" width="400" alt="The 計數器 test game at 7 of 10">

A test game for two or more players: Space adds one to a shared count.

## Build from source

You need Go 1.26 (an older Go downloads it on first use). From the project root:

```sh
go run ./cmd/party                    # you
go run ./cmd/party -profile second    # a second player on the same computer
go test -short ./...                  # the tests; -short skips the long AI matches
```

A source build has the version `dev`, so it plays only with other `dev` builds, not with a release.

## For developers

`framework/` is what every game builds on: rooms, the network and keeping players in step. `shell/` is the app around the games: its screens, keys and sound. `characters/` is the cast every game shares, and `games/` holds the games, each in its own folder. It is written in Go with [Ebitengine](https://ebitengine.org); 社畜亂打 is drawn in 3D with Tetra3D.

- [`docs/developing-a-game.md`](docs/developing-a-game.md): how to write a game (Chinese).
- [`docs/framework.md`](docs/framework.md): the packages, and each game's code, tools and tests.
- [`docs/cli.md`](docs/cli.md): the command-line tool, where data is stored, and the room core's guarantees and limits.
- [`DESIGN.md`](DESIGN.md): the design and the original proposal.
- [`docs/releasing.md`](docs/releasing.md): how a release is built.

## Licence

The project's own code is under the MIT License ([`LICENSE`](LICENSE)). The exception: most of the music and sound-effect code (`shell/sound/music`, `shell/sound/synth`) and two files of dodgeball's court art are ported from [pokesurvivor](https://github.com/JPTER78/pokesurvivor) and stay under the PolyForm Noncommercial License 1.0.0. [`NOTICE.md`](NOTICE.md) lists them with their Required Notice.

Because the app is built with those files, the app may be used and shared only as the PolyForm Noncommercial License 1.0.0 allows: for noncommercial purposes, as that licence defines them. The fonts are under the SIL Open Font License 1.1, and Go modules keep their own licences. What each part uses is in [`shell/sound/CREDITS.md`](shell/sound/CREDITS.md), [`games/dodgeball/CREDITS.md`](games/dodgeball/CREDITS.md) and [`games/shechu/CREDITS.md`](games/shechu/CREDITS.md).
