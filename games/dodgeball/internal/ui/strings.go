// Package ui holds every user-facing string of the game (Traditional
// Chinese) so wording lives in one place [spec 8].
package ui

// Title screen.
const (
	GameTitle    = "You be the ball"
	MenuStart    = "開始遊戲"
	MenuLAN      = "區域連線"
	MenuSettings = "設定"
	MenuQuit     = "離開"
	MenuHint     = "方向鍵選擇　空白鍵確認"
)

// LAN play [spec 19].
const (
	LANTitle      = "區域連線"
	LANHost       = "建立房間"
	LANEnterIP    = "輸入 IP"
	LANBack       = "返回"
	LANNoRooms    = "（還沒有找到房間）"
	LANHint       = "方向鍵選擇　空白鍵確認　ESC 返回"
	RoomTitleFmt  = "%s的房間" // 〈房主角色〉的房間
	RoomCountFmt  = "%d/%d 人"
	IPEntryTitle  = "輸入房主的 IP"
	IPEntryNote   = "例如 192.168.1.23（可加 :埠號）"
	IPEntryHint   = "Enter 連線　ESC 返回"
	Connecting    = "連線中…"
	NoticeBack    = "按空白鍵返回"
	HostIPFmt     = "房間 IP：%s"
	HostPaused    = "房主暫停中"
	ResultsLeave  = "空白鍵或 ESC：回到大廳"
	WaitingHost   = "等待房主…"
	LobbyReady    = "準備"
	LobbyUnready  = "取消準備"
	LeaveRoom     = "離開房間"
	GuestMenuHead = "選單"
	// Why a join failed or a room ended.
	RejectFull        = "房間已滿"
	RejectInMatch     = "遊戲進行中"
	RejectVersion     = "版本不同，請更新遊戲"
	RejectUnreachable = "連不上房間"
	RejectHostClosed  = "房主已關閉房間"
	RejectHostLost    = "房主已離開"
	LANHostFailed     = "無法建立房間（埠 42043 可能被占用）"
	// Guest lobby hints: Esc leaves the room instead of going back.
	HintGuestCard   = HintPickChar + "　↑↓ 移動　ESC 離開房間"
	HintGuestButton = "空白鍵 確認　↑↓ 移動　ESC 離開房間"
)

// Character-select lobby [spec 18.4].
const (
	LobbyTitle      = "選角大廳"
	LobbyHeadCount  = "總人數"
	LobbyDifficulty = "難度"
	LobbyBallSpeed  = "球速"
	LobbySlowdown   = "後期減速"
	LobbyStart      = "開始遊戲"
	LobbyBack       = "返回"
	// Lobby hints follow the focus [spec 18.4] so each says what ←→ does there.
	HintPickChar  = "←→ 換角色"
	HintCard      = HintPickChar + "　↑↓ 移動　ESC 返回"
	HintRow       = "←→ 調整數值　↑↓ 移動　ESC 返回"
	HintButton    = "空白鍵 確認　↑↓ 移動　ESC 返回"
	SeatNPC       = "電腦"
	SeatPlayerFmt = "P%d"
	SeatReady     = "準備"
	DiffEasy      = "簡單"
	DiffNormal    = "普通"
	DiffHard      = "困難"
	DiffCustom    = "自訂"
)

// Pause menu.
const (
	PauseTitle  = "暫停"
	MenuResume  = "繼續"
	MenuToTitle = "回標題"
)

// HUD and countdown.
const (
	DaysFormat = "%d 天"
	LabelGo    = "GO"
	LabelP1    = "P1"
	TagP1      = "P1"
	TagNPC     = "NPC"
)

// Cinematic.
const (
	CaptionFormat = "%s 成為了魔塔斯的狗！"
	SkipHint      = "空白鍵跳過"
	CineTitle     = "魔塔斯的狗"
	CineSubFormat = "%s 被同化了"
)

// Results screen [spec 3.4, 8.3].
const (
	ResultInnerWinTitle = "撐過 Deadline！"
	ResultOuterWinTitle = "全員被魔塔斯同化了…"
	MenuAgain           = "再玩一次"
	ColSurvivors        = "存活者"
	ColTimeline         = "出局時間軸"
	ColHits             = "擊中次數"
	NoneEntry           = "（無）"
	OutDayFormat        = "%s　剩 %d 天"
	HitsFormat          = "%s　%d 人"
	MoreFormat          = "…另有 %d 人"
)

// Settings page [spec 15.4]. Each page is a title plus paragraphs; the
// renderer wraps paragraphs to the screen width. To add a volume option
// later, append a page or a row type here without touching the scene flow.
const (
	SettingsTitle   = "設定"
	SettingsHint    = "上下鍵翻頁　空白鍵／ESC 返回"
	SettingsPageFmt = "%d / %d"
	RulesTitle      = "遊戲說明"
)

// Settings menu: volume bars, rules, back.
const (
	SettingsMusic    = "背景音樂"
	SettingsSFX      = "音效"
	SettingsRules    = "遊戲說明"
	SettingsBack     = "返回"
	SettingsMenuHint = "上下鍵選擇　左右鍵調整　ESC 返回"
)

// SettingsPage is one readable page of the settings screen.
type SettingsPage struct {
	Title string
	Body  []string
}

// SettingsPages is the ordered content of the settings screen.
var SettingsPages = []SettingsPage{
	{"規則", []string{
		"場地分成內場和外場。員工一開始都在內場，要躲開魔塔斯砸過來的球。",
		"魔塔斯把自己當成球，從外場射向員工。",
		"被擊中的員工變成「魔塔斯的狗」，移到外場，倒戈一起砸剩下的同事。",
	}},
	{"勝負", []string{
		"撐過 45 天 Deadline，員工獲勝。1 天 = 1 秒，一局最多 45 秒。",
		"內場最後一名員工被擊中，外場獲勝。",
		"兩件事同時發生時，擊中優先。",
		"球只會擊中路徑上的第一個人，躲在同事後面就能當肉盾。",
	}},
	{"內場操作", []string{
		"方向鍵：往 8 個方向移動，斜走不會比較快。",
		"不能接球、不能衝刺、不能離開內場；員工之間會互相擋住。",
		"ESC：暫停。",
	}},
	{"外場操作", []string{
		"方向鍵：沿著場邊的ㄇ字路徑移動。",
		"站著不動時正對內場；沿著場邊移動時，朝移動方向斜 45°。",
		"空白鍵：發射。發射前有短暫預備，地上會出現瞄準線。",
		"空白鍵也能跳過狗的登場動畫（第二次起）。",
	}},
}
