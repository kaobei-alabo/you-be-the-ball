package party

// What the app's screens say.
const (
	AppTitle = "You be the ball"

	HomeCreate   = "建立房間"
	HomeNearby   = "附近的房間"
	HomeInvite   = "貼上邀請碼"
	HomeSettings = "設定"

	NameTitle = "你的暱稱"
	NameHint  = "輸入暱稱"

	NearbyTitle    = "附近的房間"
	NearbyNone     = "還沒找到房間……"
	NearbyRowFmt   = "%s的房間"
	NearbyCountFmt = "%d/%d 人"
	NearbyFull     = "已滿"
	NearbyVersion  = "版本不同"
	NearbyPlaying  = "對局中"

	InviteTitle = "貼上邀請碼"
	InvitePaste = "⌘V／Ctrl+V 貼上"

	SettingsTitle = "設定"
	SettingsName  = "暱稱"
	SettingsMusic = "音樂"
	SettingsSFX   = "音效"

	Joining = "連線中……"

	LobbyTitleFmt   = "%s的房間"
	LobbyMembersFmt = "成員 %d/%d"
	LobbyChar       = "選角色"
	LobbyGame       = "遊戲"
	LobbyNoGame     = "（未選）"
	LobbyPick       = "參加者"
	LobbyPickAll    = "最早加入的"
	LobbyBots       = "電腦補位"
	LobbyKick       = "踢人"
	LobbyStart      = "開始"
	LobbyEnd        = "結束對局"
	LobbyInvite     = "複製邀請碼"
	LobbyLeave      = "離開房間"
	LobbyWaiting    = "等房主開始"
	LobbyPlayingFmt = "對局進行中：%s"

	TagHost    = "房主"
	TagAway    = "斷線中"
	TagPlaying = "對局中"
	TagMe      = "你"

	CharTaken = "有人選了"

	PickPlays = "參加"

	Copied          = "邀請碼已複製"
	CopyFailed      = "無法複製，請手動分享"
	SwappedFmt      = "你想選的%s有人用了，先換成%s"
	LeaveConfirm    = "再按一次 ESC 離開房間"
	ErrJoinFmt      = "進不去：%s"
	ErrStartFmt     = "還不能開始：%s"
	KickedNotice    = "你被房主請出房間了"
	RoomEndedNotice = "房間已經沒有人了"
	MatchLostNotice = "跟房主的連線中斷，重新連線中……"
)

// Hint actions.
const (
	DoChoose  = "選擇"
	DoConfirm = "確定"
	DoBack    = "返回"
	DoAdjust  = "調整"
	DoToggle  = "勾選"
	DoDone    = "完成"
	DoPaste   = "貼上"
	DoMembers = "成員"
)
