# you-be-the-ball-cpn 開發 Guideline

> 版本：v0.2（2026-11-25）。本文件只規範「怎麼做」，玩法細節另寫在設計文件。
> 已決定和待決的事項見第 10 節。

## 1. 專案定位

- 小型多人 2D 像素風遊戲，side project。
- 連線部分參考朋友的 repo `../you-be-the-ball`（Go，主機制房間）。
- 遊戲模式與 UI 參考 `../pokesurvivor`（瀏覽器，bullet-heaven + 像素 UI）。
- 原則：**先做出能玩的最小版本**，功能一律 YAGNI，需要時再加。

## 2. 參考 repo 的使用界線

| Repo | 可以拿來做什麼 | 不可以 |
| --- | --- | --- |
| `you-be-the-ball` | 直接依賴它的 `room` / `session` / `lan` 套件，或照它的協定設計 | 未經朋友同意就 fork 走樣。它**目前沒有 LICENSE 檔**，要先問清楚授權 |
| `pokesurvivor` | 參考玩法節奏、畫面流程、UI 版面、模組切分方式 | 複製程式碼（PolyForm **Noncommercial** 授權）；使用任何 Pokémon 素材、名稱、角色（第三方 IP） |

- 美術、音效、字型全部用自製或 CC0／明確可商用的素材，來源記在 `CREDITS.md`。
- 我們的遊戲要有自己的角色和世界觀，不做 pokesurvivor 的換皮版。

## 3. 技術選型 ✅ 已決定：Go + Ebitengine

- **語言／引擎**：Go + [Ebitengine](https://ebitengine.org/)（2D、像素風）。
- **連線**：直接使用朋友的 `room` / `session` / `lan`（libp2p）。
- **遊玩情境**：同事在公司的同一個 Wi‑Fi 下連線。2026-11-25 已用朋友的 CLI 實測過，可以連線。
- **散佈方式**：發執行檔，不需要伺服器或網址。
- 沒選瀏覽器方案的原因：要用 WebRTC 重寫連線，而且需要信令伺服器；A 方案可以直接用朋友的程式碼，區網也不需要任何伺服器。

## 4. 網路模型（沿用 `you-be-the-ball` 的設計）

- **單一寫入者**：房主（host）是唯一可以寫入的一方；所有玩家（包含房主自己）都送 command，由房主驗證後寫成 event。
- **確定性的 Apply**：遊戲狀態只透過 `Apply(state, event)` 改變。同一個 version 下，每個玩家的狀態必須完全一致。
- **隨機與時間寫進 event**：骰子結果、時間戳記由房主決定後放進 event，其他玩家不可以自己產生。
- **重試**：每個動作都帶一個 command ID，重試時沿用同一個 ID。
### 4.1 兩條通道

朋友的核心只處理「離散事件」（大約每 0.5 秒輪詢一次，每個 payload 最多 4 KiB，每間房最多 4,096 個 event），**不適合同步每一幀的移動**。遊戲類型已經確定是即時的 roguelike 躲避球，所以要分成兩條通道：

| 通道 | 承載內容 | 實作 |
| --- | --- | --- |
| **事件通道**（朋友的 event log） | 開房、開始、升級選卡、倒地、遊戲結束等低頻且必須一致的事件 | `room` / `session`，原樣使用 |
| **即時通道**（我們新增） | 角色位置、球和敵人的狀態，每秒 20–30 次 | 在同一個 libp2p host 上另開一個 protocol stream；遺失或過時的封包直接丟棄，只保留最新的 |

- 即時通道參考 pokesurvivor 的分工：**房主權威**管理球、敵人、掉落物、遊戲時鐘；**每個玩家**負責自己角色的位置，再回報給房主。
- 其他玩家的畫面要做內插（interpolation），不要直接跳到最新位置。
- 即時通道不會寫進 event log，所以**不能用 4,096 個 event 的上限**來估算遊戲長度。
- 單人模式也走同一套 `sim`，只是不開網路，房主就是自己。

## 5. 專案結構（以方案 A 為例）

> 早期構想。現在的結構見 [`docs/framework.md`](../../../docs/framework.md) 的躲避球一節：躲避球從 party app 進入，沒有自己的 `cmd/dodgeball`。

```text
cmd/dodgeball/            # 進入點：只負責組裝，不放邏輯
internal/
  sim/               # 純遊戲邏輯：state、command、event、Apply（不碰畫面和網路）
  net/               # 接朋友的 room/session，加上即時通道
  render/            # Ebitengine 繪圖、相機、精靈
  ui/                # 選單、HUD、對話框
  input/             # 鍵盤、手把對應成遊戲動作
assets/              # 圖片、音效、字型（附 CREDITS.md）
docs/                # guideline、設計文件、plans/
```

- **`sim` 不可以 import `render` 或 `net`。** 這是最重要的邊界：純邏輯才能做確定性測試，也才能讓房主和玩家跑出一樣的結果。
- 依功能分資料夾。檔案通常 200–400 行，最多 800 行；函式不超過 50 行。

## 6. 程式風格

- 狀態更新優先用回傳新值的寫法，避免在原地修改共享的 state（Apply 尤其要遵守）。
- 數值（速度、血量、出怪曲線）放在 data/config，不要寫死在邏輯裡。
- 錯誤要明確處理：網路錯誤要讓玩家看得懂，log 要保留細節，不可以默默吞掉。
- 外部輸入（網路 payload、存檔、設定檔）一律先驗證再使用。

## 7. 測試

- TDD：先寫測試、看它失敗，再實作。覆蓋率目標 80%。
- `sim` 的測試重點：同樣的 event 序列 → 同樣的 state（確定性）、非法 command 會被拒絕。
- 連線測試參考朋友 repo 的做法：用記憶體 pipe 跑房主和玩家，模擬斷線、重連、重試。
- 一律用 `go test -race ./...` 執行。

## 8. 美術與畫面

- 固定的邏輯解析度（例如 320×180 或 480×270），以整數倍放大，取樣用 nearest-neighbor，避免像素變糊。
- 參考 pokesurvivor 的畫面流程：主選單 → 房間（大廳）→ 遊戲 → 結算 → 主選單。
- UI 文字預先規劃 i18n（至少繁體中文和英文），字串不要寫死在程式碼裡。

## 9. Git 流程

- 主分支是 `main`，開發時開 `feat/…`、`fix/…` 分支。
- Commit 格式：`<type>: <description>`，type 可用 feat、fix、refactor、docs、test、chore、perf、ci。
- 不 commit 任何私鑰、invite secret 或 `~/.you-be-the-ball/` 底下的資料。

## 10. 決策紀錄與待決事項

已決定：
- 2026-11-25：技術用 Go + Ebitengine（方案 A），在公司 Wi‑Fi 實測可以連線。
- 2026-11-25：遊戲類型是即時的 roguelike 躲避球，有單人和多人模式。

待決：
1. 合作（大家一起躲）還是對戰（互丟）？這會決定「中球」由誰判定（第 4.1 節）。
2. 人數上限（朋友的核心支援 2–32 人）
3. 和朋友的 repo 怎麼整合：直接用 Go module 依賴、git submodule，還是複製一份？授權怎麼處理？
