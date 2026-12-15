package kit

// The five ranged 社畜 of the original ten (design.md "Ranged"): stats,
// the normal attack with its shot speed and rider. Shots home in on their
// target and always arrive.
var ranged = [...]Char{
	{ID: CharEngineer, Key: "engineer", Name: "工程師", Role: RoleMarksman,
		HP: 650, HPLvl: 60, Speed: 78, Regen: 2.6, RegenLvl: 0.25,
		// A green pixel bug at 360 px/s; every fourth shot adds 24 damage over 2 s.
		Atk: Attack{Name: "丟 Bug", Dmg: 54, DmgLvl: 6, Interval: 1.0, Reach: 160, ShotSpeed: 360,
			Passive: []Passive{{Every: 4, Effects: []Effect{{Op: OpDoT, Class: ClassDebuff, Base: 24, Dur: 2}}}}},
		Ab: abilities("緊急上線", 7, "已讀不回", 11, "通宵加班", 40)},
	{ID: CharAccount, Key: "accountant", Name: "會計", Role: RoleMarksman,
		HP: 630, HPLvl: 58, Speed: 76, Regen: 2.5, RegenLvl: 0.25,
		// A receipt at 340 px/s; the NT$ amount is the view's.
		Atk: Attack{Name: "甩發票", Dmg: 58, DmgLvl: 6, Interval: 1.15, Reach: 170, ShotSpeed: 340},
		Ab:  abilities("退件", 8, "對帳中勿擾", 13, "查帳", 40)},
	{ID: CharDesigner, Key: "designer", Name: "設計師", Role: RoleMage,
		HP: 610, HPLvl: 58, Speed: 82, Regen: 2.4, RegenLvl: 0.25,
		Atk: Attack{Name: "潑色塊", Dmg: 46, DmgLvl: 5, Interval: 1.0, Reach: 150, ShotSpeed: 300},
		Ab:  abilities("可以再跳一點嗎", 7, "改稿第 27 版", 11, "Logo 再大一點", 42)},
	{ID: CharHR, Key: "hr", Name: "人資", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 700, HPLvl: 62, Speed: 85, Regen: 2.8, RegenLvl: 0.3,
		// design.md gives the memo no speed: HRShotSpeed (config.go).
		Atk: Attack{Name: "發公文", Dmg: 34, DmgLvl: 3, Interval: 1.0, Reach: 130, ShotSpeed: HRShotSpeed},
		// Allied 社畜 within 80 px of her (herself too) regain 4 (+0.5/level) HP/s.
		Aura: &Effect{Op: OpHeal, Who: WhoAllyHeroes, R: 80, Base: 4, Lvl: 0.5},
		Ab:   abilities("員工關懷", 9, "來我辦公室一下", 12, "尾牙紅包", 40)},
	{ID: CharPM, Key: "pm", Name: "專案經理", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 700, HPLvl: 70, Speed: 85, Regen: 2.8, RegenLvl: 0.3,
		// A sticky note at 320 px/s; the third in a row on the same target slows it 20% for 1 s.
		Atk: Attack{Name: "貼便利貼", Dmg: 40, DmgLvl: 4, Interval: 1.0, Reach: 130, ShotSpeed: 320,
			Passive: []Passive{{Every: 3, Row: true, Effects: []Effect{{Op: OpSlow, Class: ClassSlow, Pct: 0.20, Dur: 1}}}}},
		Ab: abilities("改需求", 9, "站立會議", 12, "死線提前", 45)},
}
