# 開發一款新遊戲

這份文件說明怎麼在 you-be-the-ball 上寫一款新遊戲。框架會處理找房間、入座、同步、斷線、換房主和結算；**遊戲只需要寫規則和畫面，完全碰不到網路。**

> 目前進度：介面已經定案（P4），房間層（`framework/session`）也已完成（P5）。app 外殼（P6）完成之前，可以先用 `framework/gametest` 寫測試、驗證規則，之後遊戲不用修改，就能直接放進 app。

## 一款遊戲要寫的三樣東西

| | 回合制（卡牌、棋類、問答） | 即時制（動作、運動） |
|---|---|---|
| 規則 | `game.TurnGame`：`Initial`、`Decide`、`Apply` | `game.RealtimeGame[S, I, E]`：`TPS`、`NewMatch` |
| 畫面 | `shell.TurnView`：`Update`、`Draw` | `shell.RealtimeView[S, I, E]`：`Input`、`Update`、`Draw` |
| 登記 | `shell.Turn(info, rules, newView)` | `shell.Realtime(info, rules, newView)` |

規則放在不依賴 Ebitengine 的套件裡；畫面放在另一個套件。這樣只用到規則的程式（測試、CLI）不需要圖形環境。範例：

- 回合制：`games/counter`（規則）和 `games/counter/screen`（畫面）
- 即時制：`games/dodgeball/internal/rules`（規則）和 `games/dodgeball/internal/screen`（畫面）

### 要選哪一種？

- **每一步都是一個明確的動作，而且沒人動時遊戲不會變化** → 回合制。房主檢查每一步是否合法，再把整局狀態送給每個人；房主離開時，由下一個人接手。
- **時間在走，沒人按鍵時球也會飛** → 即時制。只有房主在跑規則，每格把畫面狀態送給每個人。

## 基本資料：`game.Info`

```go
var Info = game.Info{
    ID:         "bumper",   // 固定不變，會寫進房間和戰績（英數字、- 和 _）
    Name:       "碰碰車",    // 玩家看到的名字
    Version:    "1",        // 規則或資料格式改了就要改；版本不同的玩家不能一起玩
    MinPlayers: 2,          // 電腦座位也算在內
    MaxPlayers: 8,
    Bots:       true,       // 人數不夠時，能不能用電腦補位
}
```

## 開局：`game.MatchSetup`

每一局開始時，框架會把同一份 `MatchSetup` 交給每位玩家：

- `Seats`：每個座位的 `ID`（從 0 開始；座位 0 是開局時的房主）、`Peer`（玩家的固定身份）、`Name`（暱稱）、`Bot`（是不是電腦座位）、`Look`（這個座位的角色，見下方「角色」）
- `Seed`：這局的隨機種子
- `Options`：房間裡事先選好的遊戲選項（例如難度），內容由遊戲自己定義，框架不會讀它

## 角色

玩家在房間大廳選好角色，之後每款遊戲都沿用同一個角色；同一個房間裡不會有兩個人選同一個角色。角色清單和外觀特徵放在共用的 `characters` 套件裡。

- 用 `characters.Of(seat)` 取得座位的角色 ID。電腦座位也可能帶有房間替它挑好的角色；沒有帶角色的座位，就由遊戲自己挑一個還沒人用的。
- 每款遊戲用自己的畫風畫角色，依據是 `characters.Character` 裡的外觀特徵（例如躲避球用 `cmd/avatar` 產生自己的 sprite）。
- 「這一局扮演什麼」（陣營、職業、牌組）由遊戲自己決定，不屬於角色。
- 每個人的角色都不一樣，所以房間和遊戲的人數上限都不能超過角色數量（v1 是 13 人）。

## 回合制

```go
type TurnGame interface {
    Initial() []byte                                            // 開局狀態
    Decide(state []byte, actor string, cmd []byte) ([]byte, error) // 只有房主執行：檢查 cmd，回傳 event
    Apply(state, event []byte) ([]byte, error)                   // 套用 event，回傳新狀態
}
```

**必須遵守的規則**

1. **`Apply` 必須可重現**：相同的狀態加上相同的 event，在任何電腦上都要得到一模一樣的 bytes。不能用 float、map 的迭代順序、時間或亂數。之後如果換成 Raft 同步，每個人都會自己執行 `Apply`。用 `gametest.Turn.Replay()` 檢查。
2. **亂數要在 `Decide` 裡決定，並寫進 event**：例如洗牌，房主在 `Decide` 裡洗好，把結果放進 event，`Apply` 只負責照著做。
3. **`actor` 是出手的人**：用 `MatchSetup.SeatOf(actor)` 找出他的座位，檢查是不是輪到他。

**選用介面**

- `game.Starter`：開局狀態要看座位才能決定（例如發牌）時實作它，取代 `Initial`
- `game.Finisher`：遊戲自己判斷結束，例如有人出完牌
- `game.Resulter`：戰績要保留什麼，例如名次，而不是整個最終狀態

**畫面**

```go
func New(m shell.Match, p shell.TurnPlay) (shell.TurnView, error)

type TurnView interface {
    Update() error          // 讀輸入；出手呼叫 p.Play(cmd)，結果從 p.Results() 取
    Draw(dst *ebiten.Image) // 依 p.State() 畫出來
}
```

`p.Play(cmd)` 會**立刻返回**，不會卡住畫面。框架會自動處理網路重送，同一步不會被算兩次。結果之後會出現在 `p.Results()`：成功的話是第幾步，失敗的話是 `Decide` 回傳的錯誤，可以直接顯示給玩家。

## 即時制

```go
type RealtimeGame[S any, I comparable, E any] interface {
    TPS() int // 每秒幾格
    NewMatch(setup game.MatchSetup) (game.RealtimeMatch[S, I, E], error)
}

type RealtimeMatch[S any, I comparable, E any] interface {
    Step(inputs map[game.SeatID]I) (S, []E) // 前進一格
    Away(seat game.SeatID)                  // 玩家暫時斷線
    Back(seat game.SeatID)                  // 玩家回來了
    Over() (done bool, result []byte)       // 結束了嗎？戰績保留什麼
}
```

- **`S`** 是玩家看到的一切，每格都會送給所有人
- **`I`** 是一個座位在一格裡的輸入，通常是「目前按著哪些鍵」，必須是 `comparable`
- **`E`** 是一次性的事件，例如音效或特效。玩家漏收畫面時，事件會併到下一次送達，**不會遺失**

**必須遵守的規則**

1. **規則只在房主那台執行**，所以可以使用 float 和時間。
2. **`S`、`I`、`E` 用 `encoding/gob` 傳送**。如果欄位是 interface，要用 `gob.Register` 登記具體型別。
3. **電腦座位由遊戲自己控制**：`NewMatch` 裡替 `Bot` 座位建立 AI，`Step` 時讓它們行動。
4. **`Away` 時建議交給 AI 代打**，`Back` 時再交還。
5. **按一下就觸發的動作要看「按下的瞬間」**：例如「上一格沒按、這一格有按」。框架保證玩家的每一個輸入都會依序交給 `Step`，快速點一下也不會被吃掉。
6. **房主離開時，這局就結束**，由框架處理，遊戲不用寫。

**畫面**

```go
func New(m shell.Match) (shell.RealtimeView[S, I, E], error)

type RealtimeView[S any, I comparable, E any] interface {
    Input() I                  // 每格讀一次自己的輸入
    Update(state S, events []E) // 收到要顯示的狀態和事件：播音效、更新特效
    Draw(dst *ebiten.Image)     // 畫出最後收到的狀態
}
```

客人端的畫面會由框架**自動平滑處理**，遊戲不用管網路的抖動。

## 選單和按鍵

- **ESC 保留給框架**：任何遊戲中按 ESC，都會打開對局選單（繼續、離開對局）。**遊戲不能使用 ESC。**
- **結束 app** 依照作業系統的慣例（Mac 是 ⌘Q，Windows 是 Alt+F4 或關閉視窗）
- 遊戲可以在選單裡加項目：畫面實作 `shell.Menu` 的 `MenuItems()`。`HostOnly: true` 的項目只有房主看得到
- 選單打開時，框架**不會**呼叫 `Input()` 或回合制的 `Update()`

## 暫停（即時制）

暫停由框架負責，遊戲不用寫：

| 情況 | 打開選單時 | 暫停全場 |
|---|---|---|
| 對局裡只有你一個真人 | 自動暫停，關掉選單就恢復 | — |
| 多人 | 遊戲繼續進行 | 只有房主能從選單選「暫停全場」，也只有房主能「取消暫停」 |

- 暫停時框架不呼叫 `Step`，每個人的畫面上會蓋一層「房主暫停中」（房主自己看到「暫停中」）
- 恢復時全場一起倒數 3 秒（`realtime.ResumeSeconds`），倒數完才繼續
- 暫停期間按的鍵會被丟掉，恢復後不會補播；還按著的鍵在恢復後仍然算按著
- 回合制不需要暫停：沒人出手時遊戲本來就不會動

## 結算

規則透過 `Over()`（即時制）或 `Finisher` 加 `Resulter`（回合制）告訴框架「結束了，結果是什麼」。框架會存戰績，並顯示結算畫面。想自己畫結算畫面的話，畫面可以實作 `shell.ResultView` 的 `DrawResult(dst, result)`。

## 測試：`framework/gametest`

不開畫面、不連網路，直接跑規則：

```go
// 回合制
g := gametest.NewTurn(t, cards.Game{}, gametest.Setup("cards", []string{"mia", "ziv", "ban"}, 0))
seq, err := g.Play(1, []byte("red-7"))
done, result := g.Over()
g.Replay() // 確認可重現

// 即時制（完整的例子見 games/dodgeball/internal/rules/rules_test.go）
r := gametest.NewRealtime[State, Input, Event](t, bumper.Game{}, gametest.Setup("bumper", []string{"mia"}, 3))
r.Step(map[game.SeatID]Input{0: {Up: true}})
r.Match.Away(0) // 模擬斷線
result := r.RunUntilOver(60*60, nil)
```

## 登記

```go
// 在 app 啟動時（P6 的 cmd/app）
shell.Register(screen.Game()) // screen.Game() 回傳 shell.Turn(...) 或 shell.Realtime(...)
```

登記之後，遊戲就會出現在房間的遊戲清單裡。

## 框架會幫你處理的事

找房間、加入、身份、入座、輸入依序送達、畫面平滑、斷線保留座位、換房主（回合制）、ESC 選單、戰績和結算。遊戲**不需要**、也**不應該**自己處理網路。
