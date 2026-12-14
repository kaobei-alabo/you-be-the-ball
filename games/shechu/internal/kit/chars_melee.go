package kit

// The six melee 社畜 (design.md "Melee" and 稽核 from "Added"). Stats only
// in M1: HP / move px/s / attack damage / interval / reach, then per level.
// Abilities and passives come with M3.
var melee = [...]Char{
	{ID: CharManager, Key: "manager", Name: "主管", Role: RoleTank, Melee: true, NeedsTeammate: true,
		HP: 1100, HPLvl: 120, Speed: 72, Atk: Attack{Dmg: 40, DmgLvl: 4, Interval: 1.2, Reach: 36}},
	{ID: CharService, Key: "service", Name: "客服", Role: RoleTank, Melee: true,
		HP: 1000, HPLvl: 100, Speed: 80, Atk: Attack{Dmg: 42, DmgLvl: 4, Interval: 1.1, Reach: 44}},
	{ID: CharSales, Key: "sales", Name: "業務", Role: RoleFighter, Melee: true,
		HP: 900, HPLvl: 85, Speed: 94, Atk: Attack{Dmg: 52, DmgLvl: 5, Interval: 0.9, Reach: 36}},
	{ID: CharGeneral, Key: "general", Name: "總務", Role: RoleFighter, Melee: true,
		HP: 980, HPLvl: 95, Speed: 78, Atk: Attack{Dmg: 52, DmgLvl: 5, Interval: 1.15, Reach: 36}},
	{ID: CharIntern, Key: "intern", Name: "實習生", Role: RoleAssassin, Melee: true,
		HP: 640, HPLvl: 62, Speed: 100, Atk: Attack{Dmg: 56, DmgLvl: 6, Interval: 0.8, Reach: 34}},
}
