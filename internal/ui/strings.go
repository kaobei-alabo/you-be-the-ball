// Package ui holds every user-facing string of the game (Traditional
// Chinese) so wording lives in one place [spec 8].
package ui

// Title screen.
const (
	GameTitle     = "You be the ball"
	TitleSubtitle = "魔塔斯把自己當成球砸向員工"
	MenuStart     = "開始"
	MenuQuit      = "離開"
	MenuHint      = "方向鍵選擇　空白鍵確認"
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
)

// Results screen [spec 3.4, 8.3].
const (
	ResultInnerWinTitle = "撐過 Deadline！"
	ResultOuterWinTitle = "全員被魔塔斯同化了…"
	MenuAgain           = "再一局"
	ColSurvivors        = "存活者"
	ColTimeline         = "出局時間軸"
	ColHits             = "擊中次數"
	NoneEntry           = "（無）"
	OutDayFormat        = "%s　剩 %d 天"
	HitsFormat          = "%s　%d 人"
	MoreFormat          = "…另有 %d 人"
)
