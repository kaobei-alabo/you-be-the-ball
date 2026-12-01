# LAN play contract (spec §19)

Three parts. A and B are built in parallel; C wires them together afterwards.

| Part | Packages | Owner |
| --- | --- | --- |
| A. netplay | `internal/netplay`, `internal/sim/rng.go` (gob only) | agent-netplay |
| B. screens | `internal/scene`, `internal/render`, `internal/ui`, `internal/view` | agent-lan-ui |
| C. wiring | `internal/game` | main session |

Nobody edits another part's packages. `room/`, `lan/`, `game/`, `cmd/you-be-the-ball` (the friend's code) are never touched.

## A. `internal/netplay`

The API is `internal/netplay/netplay.go`. Its exported signatures are fixed. Replace `stub.go` with the implementation.

- Wire: one `encoding/gob` Encoder and Decoder per TCP direction. The first message each way is `hello{Version string}`. Then guest → host sends `toHost{Lobby *LobbyCmd; Input *sim.Input; Leave bool}`. Host → guest sends `toGuest{Welcome *welcome{Player}; Reject Reason; Update *Update; Closed Reason}`. These types are unexported, and their exact shape is up to A.
- `sim.Event` is an interface: `gob.Register` every concrete `sim.Ev*` type in an `init`.
- `sim.State` contains `sim.RNG{pcg rand.PCG}`, and gob cannot encode an unexported field. Add `GobEncode`/`GobDecode` on `*RNG` in `internal/sim/rng.go`, using `rand.PCG.MarshalBinary`/`UnmarshalBinary`, plus a round-trip test. That is the only `sim` change allowed.
- Host writer per guest: a mailbox holding the newest Update. If an update is still pending, the new one replaces its Screen, Lobby and Match.State/Chars/Seats, and **appends** its Events after the pending events. Writes have a deadline of `Timeout`.
- Host reader per guest: no message for `Timeout` → close, report `MsgLeave`. EOF or an error → `MsgLeave`. `MsgJoin` is reported only after a valid hello. A wrong version gets `Reject(ReasonVersion)` from netplay itself, and is not reported.
- A guest stays in the joining state until `Welcome`/`Reject`. Messages from a guest before `Welcome` are dropped.
- Guest: `Dial` waits for Welcome or Reject. It is bounded by ctx and by `Timeout`. Inputs are sent on change and every `Heartbeat`. When no Update arrives for `Timeout`, `Err()` becomes `RejectError{ReasonHostLost}`. When the host closes, `Err()` becomes `RejectError{ReasonHostClosed}`. `Updates()` keeps at most 120 updates. When it overflows, it drops the oldest but moves their Events into the next one kept.
- Discovery: `Host` sends one UDP datagram per second to `HostConfig.Broadcast` (default `255.255.255.255:42043`; `"-"` = off). The datagram is gob or JSON of `{Magic "ybtb", Version, Announce, TCPPort}`. The browser uses the sender IP + TCPPort as `Room.Addr`, ignores another Magic or Version, and drops rooms silent for longer than `Timeout`.
- `LocalIPv4`: the first up, non-loopback IPv4 of a private range (prefer 192.168/10/172.16-31), else any non-loopback IPv4.
- Tests (`go test -race ./internal/netplay`) run on loopback with port 0 and `Broadcast` aimed at the browser's `127.0.0.1:<port>`. Cover at least:
  - handshake and Welcome
  - version Reject
  - Reject(Full) surfaces as `RejectError` from Dial
  - lobby commands and inputs reach `Poll` in order
  - a slow guest gets the newest state with no lost events
  - guest Close → MsgLeave
  - a silent guest times out (inject a short timeout through an unexported knob)
  - host Close → `ReasonHostClosed`
  - host vanishing → `ReasonHostLost`
  - browser sees, then forgets, a room
  - a `sim.State` from `sim.New` round-trips through gob equal (`reflect.DeepEqual`)

## B. Screens

### scene (`internal/scene`, pure, table-driven tests)

- `Flow` gains these fields. `goTo`/`goToAt` keep `Role` and `Vol`, and clear `Text`/`Notice` unless stated otherwise.
  - `Role Role`, where `RoleSolo` (zero) / `RoleHost` / `RoleGuest`.
  - `Rooms int`, the row count of the LAN list, set by the owner every frame through `f.WithRooms(n) Flow`. The cursor is clamped when n shrinks.
  - `Text string`, the IP being typed.
  - `Notice string`, the message on SceneNotice, supplied by the owner.
- `Keys` gains `Text []rune` (typed characters; the IP entry keeps only `0-9 . :`, max 21) and `Backspace bool`.
- Title: 區域連線 is enabled. Confirm → `SceneLAN`, `Out{Cmd: CmdLANOpen}`.
- New scenes:
  - `SceneLAN`. Cursor 0 = 建立房間, 1..Rooms = room rows, Rooms+1 = 輸入 IP, Rooms+2 = 返回.
    - Confirm 建立房間 → `Out{Cmd: CmdLANHost}`, and the flow stays.
    - Confirm room i → `Out{Cmd: CmdLANJoin, Index: i}` (0-based row).
    - Confirm 輸入 IP → `SceneIPEntry`.
    - Confirm 返回, or Esc → SceneTitle with the cursor on 區域連線, `Out{Cmd: CmdLANExit}`.
  - `SceneIPEntry`. Typing edits Text. Confirm with a non-empty Text → `Out{Cmd: CmdLANJoinIP, Text: f.Text}`. The Confirm key here is Enter or Space (the owner maps Enter to Confirm in readKeys). Esc → SceneLAN.
  - `SceneConnecting`: no input.
  - `SceneNotice`: any Confirm or Esc → SceneLAN.
  - `SceneGuestMenu`: the guest's Esc overlay during play, with items 繼續 / 離開房間. Esc or 繼續 → ScenePlay. 離開房間 → SceneLAN, `CmdLANLeave`.
- Transitions the owner calls:
  - `Connecting()` → SceneConnecting.
  - `HostLobby()` → SceneLobby, RoleHost.
  - `GuestLobby()` → SceneLobby, RoleGuest, focus on the card.
  - `ShowNotice(msg)` → SceneNotice, RoleSolo.
  - `Follow(s Scene)`, for guests only: s is SceneLobby / ScenePlay / SceneResults. It is a no-op when the flow is already there. While in SceneGuestMenu, Follow(ScenePlay) keeps the menu.
- `Running()` is true only for ScenePlay when Role != RoleGuest. A guest never steps the sim.
- Lobby:
  - RoleSolo is unchanged.
  - RoleHost is the same as solo, except Esc/返回 → SceneLAN with `CmdLANLeave`.
  - RoleGuest has its own focus set: `GuestCard`, `GuestReady`, `GuestLeave`.
    - ←→ on the card → `CmdLobbyAdjust`.
    - Confirm 準備 → `CmdLobbyReady` (the owner toggles).
    - Confirm 離開房間, or Esc → SceneLAN, `CmdLANLeave`.
- Pause, RoleHost: 回標題 → SceneTitle, `CmdLANLeave`. A guest's Esc in play → SceneGuestMenu. A guest never enters ScenePause.
- Results:
  - RoleHost: 再玩一次 → lobby (unchanged). 回標題 → SceneTitle + `CmdLANLeave`.
  - RoleGuest: one item, 離開房間 → SceneLAN + `CmdLANLeave`.
- `Out` gains `Index int` and `Text string`.
- New Cmds: `CmdLANOpen`, `CmdLANExit`, `CmdLANHost`, `CmdLANJoin`, `CmdLANJoinIP`, `CmdLANLeave`, `CmdLobbyReady`.

### render / ui / view

- `render.View` gains these fields:
  - `Me sim.ActorID`: the local player's actor. It is gold-labelled, and the bottom roster highlights it. Solo/host set it to `State.P1`.
  - `Tags []Tag` with `Tag{Actor sim.ActorID; Label string}`: the "P1", "P2"… head labels. When the slice is empty, render falls back to "P1" on State.P1. Others' labels are white, Me's is gold.
  - `Rooms []RoomRow` with `RoomRow{Title, Count string; Joinable bool}`: the SceneLAN rows. Non-joinable rows are greyed.
  - `HostIP string`: when set on SceneLobby, show 「房間 IP：…」 under the settings.
  - `HostPaused bool`: a guest on ScenePlay draws a 「房主暫停中」 overlay.
  - `MyPlayer lobby.PlayerNo`: which seat card is "mine" in the lobby. 0 means `lobby.Host`.
- The guest lobby shows the setting rows read-only (dim, no arrows), and the buttons 準備／取消準備 and 離開房間. The host lobby is the current lobby plus HostIP.
- New screens: SceneLAN list, SceneIPEntry (a text box with a caret), SceneConnecting (「連線中…」), SceneNotice (the message plus 「按空白鍵返回」), and SceneGuestMenu (the world plus a small panel). Guest results: the results plus 「等待房主…」 and the single 離開房間 button.
- All new Chinese text lives in `internal/ui/strings.go`: the menu items, the 「〈名字〉的房間」 format, the reject reasons (房間已滿 / 遊戲進行中 / 版本不同，請更新遊戲 / 連不上房間 / 房主已關閉房間 / 房主已離開), 房主暫停中, 等待房主…, 房間 IP：, 準備 / 取消準備 / 離開房間, 連線中….
- Debug scenes: add `-debug=lan` (the list with two fake rooms) and `-debug=guestlobby` if the existing debug mechanism lives in your packages. Otherwise leave a note for C.

## C. Wiring (`internal/game`, after A and B merge)

- Host:
  - `CmdLANHost` → `netplay.Listen`, then `HostLobby`.
  - Each frame: Poll.
    - Join → `lobby.Join`. On error, Reject(Full). If not in the lobby, Reject(InMatch).
    - Leave → `lobby.Leave`, and in a match that actor's controller becomes AI.
    - Lobby cmds → Cycle/SetReady.
    - Input → that actor's `netController`.
  - Broadcast once per Update tick, then SetAnnounce.
- Guest:
  - Dial in a goroutine, then `GuestLobby`.
  - Each frame: Updates → `Follow`, the latest lobby/state, and events into Fx and sound.
  - Send the keyboard input. An `Err` → ShowNotice.
- Snapshot pacing (which buffered update to show) is a small, separate function in `internal/game`.
