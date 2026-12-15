package kit

// The five melee 社畜 of the original ten (design.md "Melee"; 稽核, the
// sixth, is in chars_added.go): stats, the normal attack and its rider.
// The ability rows carry their names and cooldowns only; what they do is
// written with M3.
var melee = [...]Char{
	{ID: CharManager, Key: "manager", Name: "主管", Role: RoleTank, Melee: true, NeedsTeammate: true,
		HP: 1100, HPLvl: 120, Speed: 72, Regen: 6.0, RegenLvl: 0.6,
		// 拍肩 is weak on purpose: no rider.
		Atk: Attack{Name: "拍肩", Dmg: 40, DmgLvl: 4, Interval: 1.2, Reach: 36},
		Ab:  abilities("畫大餅", 10, "甩鍋", 14, "臨時開會", 40)},
	{ID: CharService, Key: "service", Name: "客服", Role: RoleTank, Melee: true,
		HP: 1000, HPLvl: 100, Speed: 80, Regen: 5.5, RegenLvl: 0.5,
		Atk: Attack{Name: "話筒敲", Dmg: 42, DmgLvl: 4, Interval: 1.1, Reach: 44},
		Ab:  abilities("很高興為您服務", 12, "幫您轉接", 11, "本通電話將會錄音", 38)},
	{ID: CharSales, Key: "sales", Name: "業務", Role: RoleFighter, Melee: true,
		HP: 900, HPLvl: 85, Speed: 94, Regen: 4.5, RegenLvl: 0.45,
		// Every third hit also flicks a business card for +20 (+3/level).
		Atk: Attack{Name: "公事包揮擊", Dmg: 52, DmgLvl: 5, Interval: 0.9, Reach: 36,
			Passive: []Passive{{Every: 3, Effects: []Effect{{Op: OpDamage, Base: 20, Lvl: 3}}}}},
		Ab: abilities("陌生開發", 8, "應酬", 12, "年底衝業績", 40)},
	{ID: CharGeneral, Key: "general", Name: "總務", Role: RoleFighter, Melee: true,
		HP: 980, HPLvl: 95, Speed: 78, Regen: 5.0, RegenLvl: 0.5,
		// +30% to minions.
		Atk: Attack{Name: "借過借過", Dmg: 52, DmgLvl: 5, Interval: 1.15, Reach: 36,
			Passive: []Passive{{If: CondMinion, Effects: []Effect{{Op: OpDamage, Pct: 0.30}}}}},
		Ab: abilities("送水來了", 10, "小心地滑", 11, "全棟停電", 40)},
	{ID: CharIntern, Key: "intern", Name: "實習生", Role: RoleAssassin, Melee: true,
		HP: 640, HPLvl: 62, Speed: 100, Regen: 3.2, RegenLvl: 0.3,
		Atk: Attack{Name: "吸管戳", Dmg: 56, DmgLvl: 6, Interval: 0.8, Reach: 34},
		Ab:  abilities("跑腿", 7, "準時下班", 11, "轉正機會", 38)},
}

// abilities is the three ability rows of a 社畜 with their names and
// cooldowns, the part of the rows that M2 shows (the HUD's slot names).
// The interpreter's fields are filled in when each ability is built.
func abilities(n1 string, cd1 Sec, n2 string, cd2 Sec, n3 string, cd3 Sec) [3]Ability {
	return [3]Ability{{Name: n1, CD: cd1}, {Name: n2, CD: cd2}, {Name: n3, CD: cd3}}
}
