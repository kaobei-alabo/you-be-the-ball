// Package ui holds every user-facing string of the game (Traditional
// Chinese) so wording lives in one place [spec 8].
package ui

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
	SkipHint      = "空白鍵跳過"
	CineTitle     = "魔塔斯的狗"
	CineSubFormat = "%s 被同化了"
)

// Results screen [spec 3.4, 8.3].
const (
	ResultInnerWinTitle = "撐過 Deadline！"
	ResultOuterWinTitle = "全員被魔塔斯同化了…"
	ColSurvivors        = "存活者"
	ColTimeline         = "出局時間軸"
	ColHits             = "擊中次數"
	NoneEntry           = "（無）"
	OutDayFormat        = "%s　剩 %d 天"
	HitsFormat          = "%s　%d 人"
	MoreFormat          = "…另有 %d 人"
	ResultsLeave        = "空白鍵或 ESC：回到大廳"
)
