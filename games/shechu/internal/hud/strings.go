package hud

// Every string the HUD shows (zh-Hant, as said in Taiwan).
const (
	StrLoading  = "載入中"
	StrMeeting  = "去開會"
	StrYouHere  = "你在這裡"
	StrBuilding = "施工中"
	StrLowPower = "畫面太吃力，已改為省電畫質（Esc 選單可改回）"
	StrMVP      = "本月最佳員工"
	StrBlueTeam = "慣老闆科技"
	StrRedTeam  = "大餅文化傳媒"

	StrYou        = "你"
	StrGather     = "等大家到齊"
	StrCountdown  = "準備上工"
	StrGo         = "開工！"
	StrFight      = "上班中"
	StrEnding     = "下班"
	StrLoadWorld  = "正在蓋大樓…"
	StrLoadUpload = "正在搬進顯示卡…"
	StrDraw       = "平手"
	StrWinFmt     = "%s 獲勝"
	StrResultSub  = "按空白鍵繼續"
	StrResultWait = "辛苦了，準備下班…"
	StrMinutesFmt = "%02d:%02d"
	StrHPFmt      = "%d / %d"
	StrDetailHigh = "畫質：精細"
	StrDetailLow  = "畫質：省電"
	StrNoResult   = "結果讀不出來"
	StrLoadFailed = "畫面載入失敗"
	StrLoadHint   = "比賽仍在進行，請按 Esc 離開後重開"

	// The clock and the late-game rules (map.md section 8).
	StrTrainWarnFmt = "末班捷運 倒數 %d:%02d"
	StrLastTrain    = "末班捷運"
	StrLightWarnFmt = "熄燈倒數 %d:%02d"
	StrLightsOut    = "大樓熄燈"
	StrLightsSub    = "比各家大樓剩下的血量定勝負"

	// The bottom bar.
	StrXPFmt   = "經驗 %d%%"
	StrXPMax   = "經驗 已滿級"
	StrRespawn = "復活倒數"

	// The Ending and the result card.
	StrHQDownFmt     = "%s總部 倒了！"
	StrForfeitFmt    = "%s 全員去開會，棄權"
	StrEndHQFmt      = "攻下%s總部"
	StrEndLights     = "大樓熄燈，比大樓血量"
	StrEndForfeitFmt = "%s 棄權"
	StrEndDraw       = "大樓熄燈，不分勝負"
	StrColPlayer     = "玩家"
	StrColChar       = "社畜"
	StrColKills      = "擊殺"
	StrColAssists    = "助攻"
	StrColDeaths     = "陣亡"
	StrColLevel      = "等級"
	StrNoMVP         = "本月從缺"
	StrMVPLineFmt    = "擊殺 %d．助攻 %d"

	// The pick screen.
	StrPickTitle   = "選一位社畜"
	StrSeconds     = "秒"
	StrMelee       = "近戰"
	StrRanged      = "遠程"
	StrNeedMate    = "需要隊友"
	StrPicking     = "選擇中…"
	StrHoverFmt    = "看 %s"
	StrHintMove    = "移動"
	StrHintLock    = "確定"
	StrPickedMine  = "已選"
	StrPickInfoFmt = "血量 %d　攻擊 %d　射程 %d　移速 %d"
	StrSideCDFmt   = "%d 秒"
	StrPickHover   = "用方向鍵看看每位社畜"
	StrLineupTitle = "今日出勤"
	StrVersus      = "VS"
	StrLineupHint  = "人都到齊了，準備開工"
	// How hard the computer players play (SetPractice): the room's
	// strength, and the teammates' when they play another.
	StrPracticeFmt     = "電腦強度：%s"
	StrPracticeMateFmt = "對手電腦：%s　隊友電腦：%s"
	// A computer playing a dropped person's seat (screen's stand-in
	// notices): the line when it takes over and when the person is back,
	// and the mark before the seat's name on the pick screen's team
	// panels, the line-up and the result card while it plays.
	StrStandInFmt     = "%s 斷線，電腦代打"
	StrStandInBackFmt = "%s 回來了"
	StrStandInMark    = "（代打）"
	StrCountHint      = "看清楚你在地圖的哪裡"
	StrCountKeys      = "方向鍵移動　空白鍵普攻　J K L 放技能"
)

// The ability slots, the status row and the kit card (M3).
const (
	StrNoTarget   = "沒有目標"
	StrLockedFmt  = "%d級開放"
	StrSecFmt     = "%d"
	StrTenthFmt   = "%.1f"
	StrCardHint   = "放開 X 回到戰場"
	StrCardCDFmt  = "冷卻 %d 秒"
	StrCardAttack = "普攻"
	StrCardKeyFmt = "%s／%s"
	StrStatusRow  = "狀態"
	StrRecast     = "回到標記" // 限時動態: the press is the return
	StrFreeCast   = "免冷卻"  // 幫您排開行程: the next ability 1 or 2 costs no cooldown
)

// The roles as the kit card names them (kit.Role order).
var StrRoles = [...]string{"坦克", "鬥士", "刺客", "射手", "法師", "輔助"}

// slotShort is the short form an ability slot shows when the full name
// does not fit its 12 px line (the kit card, X held, shows the full one):
// the 8 px font cannot carry Chinese names legibly.
var slotShort = map[string]string{
	"很高興為您服務":   "為您服務",
	"本通電話將會錄音":  "通話錄音",
	"可以再跳一點嗎":   "再跳一點",
	"來我辦公室一下":   "來辦公室",
	"幫您排開行程":    "排開行程",
	"改稿第 27 版":  "改稿27版",
	"Logo 再大一點": "Logo 再大",
}

// The orientation cues and the big map (M5, map.md section 10).
const (
	StrDistFmt     = "%dm"  // an enemy arrow's distance (1 unit, 32 px, is a metre)
	StrFlag        = "查"    // 稽核's 列管 on an arrow
	StrMapTitle    = "爆肝特區" // the big map's title
	StrLegendAlly  = "隊友"
	StrLegendEnemy = "對手"
	StrCampUp      = "野怪"
	StrCampFight   = "交戰中"
	StrCampGone    = "清空"
	StrLaneTop     = "上路 責任制路"
	StrLaneMid     = "中路 爆肝大道"
	StrLaneBot     = "下路 共體時艱路"
	StrMarket      = "宵夜街"
)

// StrCampShort are the camps' short names on the big map (world.CampKind
// order).
var StrCampShort = [...]string{"影印機", "馬克杯", "開會", "打卡鐘"}
