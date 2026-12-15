package kit

import "sync"

// The four 社畜 the owner added (design.md "Added by the owner (v3)").
var added = [...]Char{
	{ID: CharLegal, Key: "legal", Name: "法務", Role: RoleMage,
		HP: 640, HPLvl: 58, Speed: 76, Regen: 2.6, RegenLvl: 0.25,
		// An envelope at 340 px/s; +30% to a target that is rooted, silenced
		// or seized, or stands inside a 競業禁止 of her team (architecture 4.7).
		Atk: Attack{Name: "存證信函", Dmg: 40, DmgLvl: 4, Interval: 1.1, Reach: 140, ShotSpeed: 340,
			Passive: []Passive{
				{If: CondControlled, Effects: []Effect{{Op: OpDamage, Pct: 0.30}}},
				{If: CondInZone, InZone: CharLegal, ZoneAb: 2, Effects: []Effect{{Op: OpDamage, Pct: 0.30}}},
			}},
		Ab: abilities("法院傳票", 11, "假扣押", 13, "競業禁止", 42)},
	{ID: CharMarketing, Key: "marketing", Name: "行銷", Role: RoleMarksman,
		HP: 680, HPLvl: 62, Speed: 92, Regen: 2.8, RegenLvl: 0.3,
		// A pink heart at 380 px/s; each hit in a row on the same target 5% more, up to +25%.
		Atk: Attack{Name: "按讚", Dmg: 40, DmgLvl: 5, Interval: 0.85, Reach: 150, ShotSpeed: 380,
			Passive: []Passive{{Effects: []Effect{{Op: OpDamage, Pct: 0.05, Scale: ScaleCombo, Max: 0.25}}}}},
		Ab: abilities("觸及率", 7, "限時動態", 12, "爆紅", 40)},
	{ID: CharSecretary, Key: "secretary", Name: "秘書", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 680, HPLvl: 60, Speed: 88, Regen: 2.7, RegenLvl: 0.3,
		// A manila folder at 360 px/s. Plain.
		Atk: Attack{Name: "遞文件", Dmg: 32, DmgLvl: 3, Interval: 1.0, Reach: 120, ShotSpeed: 360},
		Ab:  abilities("老闆的咖啡", 11, "幫您排開行程", 14, "董事長立牌", 40)},
	{ID: CharAuditor, Key: "auditor", Name: "稽核", Role: RoleAssassin, Melee: true,
		HP: 700, HPLvl: 65, Speed: 98, Regen: 3.5, RegenLvl: 0.35,
		// +25% to an enemy 社畜 with none of its teammates within 120 px.
		Atk: Attack{Name: "抽查", Dmg: 56, DmgLvl: 6, Interval: 0.9, Reach: 34,
			Passive: []Passive{{If: CondIsolated, Effects: []Effect{{Op: OpDamage, Pct: 0.25, R: IsolatedR}}}}},
		Ab: abilities("列管", 9, "突擊檢查", 12, "帳目不符", 40)},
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
