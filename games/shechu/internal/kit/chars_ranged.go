package kit

// The five ranged 社畜 of the original ten (design.md "Ranged"): stats,
// the normal attack with its shot speed and rider, and the three ability
// rows the sim's interpreter runs (M4; rows_test.go pins each row). Shots
// home in on their target and always arrive.
var ranged = [...]Char{
	{ID: CharEngineer, Key: "engineer", Name: "工程師", Role: RoleMarksman,
		HP: 650, HPLvl: 60, Speed: 78, Regen: 2.6, RegenLvl: 0.25,
		// A green pixel bug at 360 px/s; every fourth shot adds 24 damage over 2 s.
		Atk: Attack{Name: "丟 Bug", Dmg: 54, DmgLvl: 6, Interval: 1.1, Reach: 160, ShotSpeed: 360,
			Passive: []Passive{{Every: 4, Effects: []Effect{{Op: OpDoT, Class: ClassDebuff, Base: 24, Dur: 2}}}}},
		Ab: engineerAb},
	{ID: CharAccount, Key: "accountant", Name: "會計", Role: RoleMarksman,
		HP: 630, HPLvl: 58, Speed: 76, Regen: 2.5, RegenLvl: 0.25,
		// A receipt at 340 px/s; the NT$ amount is the view's.
		Atk: Attack{Name: "甩發票", Dmg: 58, DmgLvl: 6, Interval: 1.15, Reach: 170, ShotSpeed: 340},
		Ab:  accountantAb},
	{ID: CharDesigner, Key: "designer", Name: "設計師", Role: RoleMage,
		HP: 610, HPLvl: 58, Speed: 82, Regen: 2.4, RegenLvl: 0.25,
		Atk: Attack{Name: "潑色塊", Dmg: 46, DmgLvl: 5, Interval: 1.0, Reach: 150, ShotSpeed: 300},
		Ab:  designerAb},
	{ID: CharHR, Key: "hr", Name: "人資", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 700, HPLvl: 62, Speed: 85, Regen: 2.8, RegenLvl: 0.3,
		// design.md gives the memo no speed: HRShotSpeed (config.go).
		Atk: Attack{Name: "發公文", Dmg: 34, DmgLvl: 3, Interval: 1.0, Reach: 130, ShotSpeed: HRShotSpeed},
		// Allied 社畜 within 80 px of her (herself too) regain 4 (+0.5/level) HP/s.
		Aura: &Effect{Op: OpHeal, Who: WhoAllyHeroes, R: 80, Base: 4, Lvl: 0.5},
		Ab:   hrAb},
	{ID: CharPM, Key: "pm", Name: "專案經理", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 700, HPLvl: 70, Speed: 85, Regen: 2.8, RegenLvl: 0.3,
		// A sticky note at 320 px/s; the third in a row on the same target slows it 20% for 1 s.
		Atk: Attack{Name: "貼便利貼", Dmg: 46, DmgLvl: 6, Interval: 1.0, Reach: 130, ShotSpeed: 320,
			Passive: []Passive{{Every: 3, Row: true, Effects: []Effect{{Op: OpSlow, Class: ClassSlow, Pct: 0.20, Dur: 1}}}}},
		Ab: pmAb},
}

// 工程師: a line of code through every enemy toward the nearest one (along
// the facing with none); the nearest enemy 社畜 silenced and hurt; and the
// all-nighter that shortens the attack interval and lengthens the reach for
// 7 s, followed by 爆肝, 2 s of 30% less speed.
var engineerAb = [3]Ability{
	{Name: "緊急上線", CD: 7, Aim: AimEnemy, Range: LineRange, Miss: MissFacing, Area: Area{Kind: AreaLine, L: 200, W: 20},
		Hits: []Effect{{Op: OpDamage, Who: WhoEnemies, Base: 60, Lvl: 13}}},
	{Name: "已讀不回", CD: 11, Aim: AimEnemyHero, Range: 170, Miss: MissRefuse,
		Hits: []Effect{{Op: OpSilence, Class: ClassControl, Dur: 1.6}, {Op: OpDamage, Base: 40, Lvl: 6}}},
	{Name: "通宵加班", CD: 40, Aim: AimSelf,
		Self: []Effect{
			{Op: OpAtkInterval, Class: ClassBuff, Who: WhoSelf, Pct: 0.55, Dur: 7}, // interval −45%
			{Op: OpReach, Class: ClassBuff, Who: WhoSelf, Base: 30, Dur: 7},
			{Op: OpSlow, Class: ClassSlow, Who: WhoSelf, Pct: 0.30, Dur: 2, Delay: 7, Burnout: true}, // 爆肝, once the buff ends
		}},
}

// 會計: a 「退」 stamp that hurts and knocks the nearest enemy back away
// from her; a ledger mat at her feet on which each of her attacks also
// hits a second enemy near the target; and the audit that marks every
// enemy 社畜 round her to take 25% more from everything and bleed.
var accountantAb = [3]Ability{
	{Name: "退件", CD: 8, Aim: AimEnemy, Range: 170, Miss: MissRefuse,
		Hits: []Effect{{Op: OpDamage, Base: 80, Lvl: 12}, {Op: OpKnockback, Class: ClassDisplace, Base: 70}}},
	{Name: "對帳中勿擾", CD: 13, Aim: AimSelf, Zone: &Zone{R: 70, Dur: 5, OwnerOn: true,
		Tick: []Effect{{Op: OpExtraTarget, Class: ClassBuff, Who: WhoSelf, R: 60}}}},
	{Name: "查帳", CD: 40, Aim: AimSelf, Area: Area{Kind: AreaCircleAtSelf, R: 180},
		Hits: []Effect{
			{Op: OpMark, Class: ClassDebuff, Who: WhoEnemyHeroes, Pct: 0.25, Dur: 5},
			{Op: OpDoT, Class: ClassDebuff, Who: WhoEnemyHeroes, Base: 100, Lvl: 20, Dur: 5}, // 20 (+4) a second
		}},
}

// 設計師: a burst on the nearest enemy that splashes half on those round
// it; a revision zone on the nearest enemy whose blows grow each second;
// and the logo that drops on the nearest enemy 社畜 and grows for a second
// before it lands on everyone under it.
var designerAb = [3]Ability{
	{Name: "可以再跳一點嗎", CD: 7, Aim: AimEnemy, Range: 180, Miss: MissRefuse, Area: Area{Kind: AreaCircleAtTarget, R: 40},
		Hits: []Effect{
			{Op: OpDamage, Who: WhoTarget, Base: 85, Lvl: 13},
			{Op: OpDamage, Who: WhoOthers, Base: 85, Lvl: 13, Pct: 0.5},
		}},
	{Name: "改稿第 27 版", CD: 11, Aim: AimEnemy, Range: 170, Miss: MissRefuse,
		Zone: &Zone{R: 70, Dur: 4, Every: 1, Ramp: []float64{15, 25, 35, 45},
			Tick: []Effect{{Op: OpDamage, Who: WhoEnemies, Lvl: 3}}}},
	{Name: "Logo 再大一點", CD: 42, Aim: AimEnemyHero, Range: 190, Miss: MissRefuse,
		Deliver: Deliver{Kind: DeliverGrow, Delay: 1, R0: 40}, Area: Area{Kind: AreaCircleAtTarget, R: 120},
		Hits: []Effect{{Op: OpDamage, Who: WhoEnemies, Base: 220, Lvl: 35}}},
}

// 人資: a heal for the nearest hurt ally (herself with none); a call to her
// office that roots the nearest enemy 社畜 after a quarter second; and the
// year-end red envelopes that heal and speed every allied 社畜 round her
// and fully heal the allied minions.
var hrAb = [3]Ability{
	{Name: "員工關懷", CD: 9, Aim: AimAllyHeal, Range: 150, Miss: MissSelf,
		Hits: []Effect{{Op: OpHeal, Base: 120, Lvl: 16}}},
	{Name: "來我辦公室一下", CD: 12, Aim: AimEnemyHero, Range: 140, Miss: MissRefuse, WindUp: 0.25,
		Hits: []Effect{{Op: OpRoot, Class: ClassControl, Dur: 1.5}, {Op: OpDamage, Base: 40, Lvl: 6}}},
	{Name: "尾牙紅包", CD: 40, Aim: AimSelf, Area: Area{Kind: AreaCircleAtSelf, R: 160},
		Hits: []Effect{
			{Op: OpHeal, Who: WhoAllyHeroes, Base: 160, Lvl: 22},
			{Op: OpHaste, Class: ClassBuff, Who: WhoAllyHeroes, Pct: 0.30, Dur: 3},
			{Op: OpHealFull, Who: WhoAllyMinions},
		}},
}

// 專案經理: a change request that hurts the nearest enemy 社畜 and pushes
// its cooldowns (+2.5 s on each running, at most once per 4 s on one
// target, and 1.5 s on each ready one); a stand-up that speeds the nearest
// ally (herself with none) and its attacks; and the deadline pulled in that
// cuts every allied 社畜's cooldowns and speeds them, wherever they are.
var pmAb = [3]Ability{
	{Name: "改需求", CD: 9, Aim: AimEnemyHero, Range: 160, Miss: MissRefuse,
		Hits: []Effect{
			{Op: OpDamage, Base: 55, Lvl: 9},
			{Op: OpCDAdd, Value: 2.5, Once: 4}, // first, so a ready ability is not given both
			{Op: OpCDSet, Value: 1.5},
		}},
	{Name: "站立會議", CD: 12, Aim: AimAllyBuff, Range: 160, Miss: MissSelf,
		Hits: []Effect{
			{Op: OpHaste, Class: ClassBuff, Pct: 0.30, Dur: 4},
			{Op: OpAtkInterval, Class: ClassBuff, Pct: 1 / 1.25, Dur: 4}, // 25% faster
		}},
	{Name: "死線提前", CD: 45, Aim: AimSelf, Area: Area{Kind: AreaAllAllies},
		Hits: []Effect{
			{Op: OpCDCutPct, Who: WhoAllyHeroes, Slot: 0, Pct: 0.60},
			{Op: OpCDCutPct, Who: WhoAllyHeroes, Slot: 1, Pct: 0.60},
			{Op: OpCDCutPct, Who: WhoAllyHeroes, Slot: 2, Pct: 0.25},
			{Op: OpHaste, Class: ClassBuff, Who: WhoAllyHeroes, Pct: 0.20, Dur: 5},
		}},
}
