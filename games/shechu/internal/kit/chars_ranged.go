package kit

// The five ranged 社畜 of the original ten (design.md "Ranged"). Stats only
// in M1; shot speeds, abilities and passives come with M2-M4.
var ranged = [...]Char{
	{ID: CharEngineer, Key: "engineer", Name: "工程師", Role: RoleMarksman,
		HP: 650, HPLvl: 60, Speed: 78, Atk: Attack{Dmg: 54, DmgLvl: 6, Interval: 1.0, Reach: 160}},
	{ID: CharAccount, Key: "accountant", Name: "會計", Role: RoleMarksman,
		HP: 630, HPLvl: 58, Speed: 76, Atk: Attack{Dmg: 58, DmgLvl: 6, Interval: 1.15, Reach: 170}},
	{ID: CharDesigner, Key: "designer", Name: "設計師", Role: RoleMage,
		HP: 610, HPLvl: 58, Speed: 82, Atk: Attack{Dmg: 46, DmgLvl: 5, Interval: 1.0, Reach: 150}},
	{ID: CharHR, Key: "hr", Name: "人資", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 700, HPLvl: 62, Speed: 85, Atk: Attack{Dmg: 34, DmgLvl: 3, Interval: 1.0, Reach: 130}},
	{ID: CharPM, Key: "pm", Name: "專案經理", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 700, HPLvl: 70, Speed: 85, Atk: Attack{Dmg: 40, DmgLvl: 4, Interval: 1.0, Reach: 130}},
}
