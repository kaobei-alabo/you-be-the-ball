package kit

import "sync"

// The four 社畜 the owner added (design.md "Added by the owner (v3)").
var added = [...]Char{
	{ID: CharLegal, Key: "legal", Name: "法務", Role: RoleMage,
		HP: 640, HPLvl: 58, Speed: 76, Atk: Attack{Dmg: 40, DmgLvl: 4, Interval: 1.1, Reach: 140}},
	{ID: CharMarketing, Key: "marketing", Name: "行銷", Role: RoleMarksman,
		HP: 680, HPLvl: 62, Speed: 92, Atk: Attack{Dmg: 40, DmgLvl: 5, Interval: 0.85, Reach: 150}},
	{ID: CharSecretary, Key: "secretary", Name: "秘書", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 680, HPLvl: 60, Speed: 88, Atk: Attack{Dmg: 32, DmgLvl: 3, Interval: 1.0, Reach: 120}},
	{ID: CharAuditor, Key: "auditor", Name: "稽核", Role: RoleAssassin, Melee: true,
		HP: 700, HPLvl: 65, Speed: 98, Atk: Attack{Dmg: 56, DmgLvl: 6, Interval: 0.9, Reach: 34}},
}

var (
	allOnce sync.Once
	all     [NChars]Char
)

// All is the 14 社畜 in CharID order. The table is shared: never change it.
func All() *[NChars]Char {
	allOnce.Do(func() {
		for _, group := range [][]Char{melee[:], ranged[:], added[:]} {
			for _, c := range group {
				all[c.ID] = c
			}
		}
	})
	return &all
}

// Get is one 社畜.
func Get(id CharID) *Char { return &All()[id] }
