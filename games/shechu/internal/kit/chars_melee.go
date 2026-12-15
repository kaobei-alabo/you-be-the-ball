package kit

// The five melee 社畜 of the original ten (design.md "Melee"; 稽核, the
// sixth, is in chars_added.go): stats, the normal attack and its rider,
// and the three ability rows the sim's interpreter runs (M3; rows_test.go
// pins each row's operations).
var melee = [...]Char{
	{ID: CharManager, Key: "manager", Name: "主管", Role: RoleTank, Melee: true, NeedsTeammate: true,
		HP: 1100, HPLvl: 120, Speed: 72, Regen: 6.0, RegenLvl: 0.6,
		// 拍肩 is weak on purpose: no rider.
		Atk: Attack{Name: "拍肩", Dmg: 40, DmgLvl: 4, Interval: 1.2, Reach: 36},
		Ab:  managerAb},
	{ID: CharService, Key: "service", Name: "客服", Role: RoleTank, Melee: true,
		HP: 1000, HPLvl: 100, Speed: 80, Regen: 5.5, RegenLvl: 0.5,
		Atk: Attack{Name: "話筒敲", Dmg: 42, DmgLvl: 4, Interval: 1.1, Reach: 44},
		Ab:  serviceAb},
	{ID: CharSales, Key: "sales", Name: "業務", Role: RoleFighter, Melee: true,
		HP: 900, HPLvl: 85, Speed: 94, Regen: 4.5, RegenLvl: 0.45,
		// Every third hit also flicks a business card for +20 (+3/level).
		Atk: Attack{Name: "公事包揮擊", Dmg: 52, DmgLvl: 5, Interval: 0.9, Reach: 36,
			Passive: []Passive{{Every: 3, Effects: []Effect{{Op: OpDamage, Base: 20, Lvl: 3}}}}},
		Ab: salesAb},
	{ID: CharGeneral, Key: "general", Name: "總務", Role: RoleFighter, Melee: true,
		HP: 980, HPLvl: 95, Speed: 78, Regen: 5.0, RegenLvl: 0.5,
		// +30% to minions.
		Atk: Attack{Name: "借過借過", Dmg: 52, DmgLvl: 5, Interval: 1.15, Reach: 36,
			Passive: []Passive{{If: CondMinion, Effects: []Effect{{Op: OpDamage, Pct: 0.30}}}}},
		Ab: generalAb},
	{ID: CharIntern, Key: "intern", Name: "實習生", Role: RoleAssassin, Melee: true,
		HP: 640, HPLvl: 62, Speed: 100, Regen: 3.2, RegenLvl: 0.3,
		Atk: Attack{Name: "吸管戳", Dmg: 56, DmgLvl: 6, Interval: 0.8, Reach: 34},
		Ab:  internAb},
}

// abilities is the three ability rows of a 社畜 with their names and
// cooldowns only, for the 社畜 whose rows come with M4 (the HUD shows the
// names; the sim refuses unwritten rows at no cost, Ability.Written).
func abilities(n1 string, cd1 Sec, n2 string, cd2 Sec, n3 string, cd3 Sec) [3]Ability {
	return [3]Ability{{Name: n1, CD: cd1}, {Name: n2, CD: cd2}, {Name: n3, CD: cd3}}
}

// 主管: a shield for the nearest ally (else himself); 3 s of 35% less
// damage while half of each direct hit flies back as a frying pan; and the
// meeting that pulls every enemy round him in, stuns them and steadies his
// allies.
var managerAb = [3]Ability{
	{Name: "畫大餅", CD: 10, Aim: AimAllyBuff, Range: 160, Miss: MissSelf,
		Hits: []Effect{{Op: OpShield, Class: ClassShield, Base: 150, Lvl: 25, Dur: 4}}},
	{Name: "甩鍋", CD: 14, Aim: AimSelf,
		Self: []Effect{
			{Op: OpDmgTaken, Class: ClassBuff, Who: WhoSelf, Pct: -0.35, Dur: 3},
			{Op: OpReflect, Class: ClassBuff, Who: WhoSelf, Pct: 0.5, R: 130, Dur: 3},
		}},
	{Name: "臨時開會", CD: 40, Aim: AimSelf, Area: Area{Kind: AreaCircleAtSelf, R: 120},
		Hits: []Effect{
			{Op: OpPull, Class: ClassDisplace, Who: WhoEnemies, Base: 70},
			{Op: OpStun, Class: ClassControl, Who: WhoEnemies, Dur: 1.0},
			{Op: OpDmgTaken, Class: ClassBuff, Who: WhoAllyHeroes, Pct: -0.15, Dur: 3},
		}},
}

// 客服: taunts the enemy 社畜 round her (and turns the minions on her);
// swaps places with the nearest enemy after a short wind-up; and the
// recorded call that follows her, weakening every enemy in it and
// stunning the 社畜 still inside at the end.
var serviceAb = [3]Ability{
	{Name: "很高興為您服務", CD: 12, Aim: AimSelf, Area: Area{Kind: AreaCircleAtSelf, R: 90},
		Hits: []Effect{
			{Op: OpTaunt, Class: ClassControl, Who: WhoEnemyHeroes, Dur: 1.25},
			{Op: OpAggro, Who: WhoEnemyUnits, Dur: 3},
		},
		Self: []Effect{{Op: OpDmgTaken, Class: ClassBuff, Who: WhoSelf, Pct: -0.30, Dur: 2}}},
	{Name: "幫您轉接", CD: 11, Aim: AimEnemy, Range: 140, Miss: MissRefuse, WindUp: 0.15,
		Hits: []Effect{
			{Op: OpSwap, Class: ClassDisplace},
			{Op: OpSlow, Class: ClassSlow, Pct: 0.40, Dur: 1},
		}},
	{Name: "本通電話將會錄音", CD: 38, Aim: AimSelf, Zone: &Zone{R: 100, Dur: 4, Follow: true,
		Tick: []Effect{{Op: OpDmgDealt, Class: ClassDebuff, Who: WhoEnemies, Pct: -0.35}},
		End:  []Effect{{Op: OpStun, Class: ClassControl, Who: WhoEnemyHeroes, Dur: 1.25}}}},
}

// 業務: dashes to the nearest enemy (or 90 px along his facing with none)
// and makes his next attack instant; drinks to heal from his attacks and
// swing faster; and the year-end push of speed and 2 s 陌生開發 cooldowns.
var salesAb = [3]Ability{
	{Name: "陌生開發", CD: 8, Aim: AimEnemy, Range: 170, Line: true, Miss: MissFacing,
		Move: &Move{Kind: MoveDash, Dist: 90, Speed: DashSpeed},
		Hits: []Effect{{Op: OpDamage, Base: 70, Lvl: 12}, {Op: OpInstantAttack, Who: WhoSelf}}},
	{Name: "應酬", CD: 12, Aim: AimSelf,
		Self: []Effect{
			{Op: OpLifesteal, Class: ClassBuff, Who: WhoSelf, Pct: 0.35, Dur: 4},
			{Op: OpAtkInterval, Class: ClassBuff, Who: WhoSelf, Pct: 1 / 1.25, Dur: 4}, // 25% faster
		}},
	{Name: "年底衝業績", CD: 40, Aim: AimSelf,
		Self: []Effect{
			{Op: OpHaste, Class: ClassBuff, Who: WhoSelf, Pct: 0.30, Dur: 6},
			{Op: OpCDOverride, Class: ClassBuff, Who: WhoSelf, Slot: 0, Value: 2, Dur: 6},
		}},
}

// 總務: charges the nearest enemy and knocks the first one he touches
// back along the charge; leaves a slippery puddle (one at a time) that
// slows and doubles knockbacks; and after half a second blacks out the
// floor round him and the nearest enemy building's windows.
var generalAb = [3]Ability{
	{Name: "送水來了", CD: 10, Aim: AimEnemy, Range: 160, Line: true, Miss: MissFacing,
		Move: &Move{Kind: MoveCharge, Dist: 160, Speed: 360}, Area: Area{Kind: AreaFirstTouched},
		Hits: []Effect{{Op: OpDamage, Base: 60, Lvl: 10}, {Op: OpKnockback, Class: ClassDisplace, Base: 90}}},
	{Name: "小心地滑", CD: 11, Aim: AimSelf, Unique: true, Zone: &Zone{R: 60, Dur: 4, KnockbackMul: 2,
		Tick: []Effect{{Op: OpSlow, Class: ClassSlow, Who: WhoEnemies, Pct: 0.40}}}},
	{Name: "全棟停電", CD: 40, Aim: AimSelf, WindUp: 0.5, Area: Area{Kind: AreaCircleAtSelf, R: 140},
		Hits: []Effect{
			{Op: OpDamage, Who: WhoEnemies, Base: 100, Lvl: 15},
			{Op: OpSlow, Class: ClassSlow, Who: WhoEnemies, Pct: 0.40, Dur: 2},
			{Op: OpBuildingDisable, Who: WhoEnemies, R: 160, Dur: 4},
		}},
}

// 實習生: runs through the nearest enemy, hurting everything on the path
// (half the cooldown back if no 社畜 was on it); dashes away and runs
// with a stronger next jab; and blinks beside an enemy 社畜 for a blow
// that grows with its missing health, most of the cooldown back if it
// dies at once.
var internAb = [3]Ability{
	{Name: "跑腿", CD: 7, Aim: AimEnemy, Range: 180, Line: true, Miss: MissFacing,
		Move: &Move{Kind: MoveRunThrough, Dist: 150, Speed: DashSpeed, Past: RunPast}, Area: Area{Kind: AreaPath},
		Hits:  []Effect{{Op: OpDamage, Who: WhoEnemies, Base: 80, Lvl: 12}},
		After: []Effect{{Op: OpHalveCDIfNoHero, Who: WhoSelf}}},
	{Name: "準時下班", CD: 11, Aim: AimEnemy, Range: AwayLook, Miss: MissFacing,
		Move: &Move{Kind: MoveAway, Dist: 120, Speed: DashSpeed},
		Self: []Effect{
			{Op: OpHaste, Class: ClassBuff, Who: WhoSelf, Pct: 0.40, Dur: 2},
			{Op: OpNextAttackPct, Class: ClassBuff, Who: WhoSelf, Pct: 0.60, Dur: 3},
		}},
	{Name: "轉正機會", CD: 38, Aim: AimEnemyHero, Range: 220, Line: true, Miss: MissRefuse,
		Move: &Move{Kind: MoveBlink},
		Hits: []Effect{
			{Op: OpDamage, Base: 180, Lvl: 30, Pct: 0.15, Scale: ScaleMissingHP},
			{Op: OpRefund, Pct: 0.80, Dur: 0.5},
		}},
}
