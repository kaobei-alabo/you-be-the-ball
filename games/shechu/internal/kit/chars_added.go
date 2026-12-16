package kit

import "sync"

// The four 社畜 the owner added (design.md "Added by the owner (v3)").
var added = [...]Char{
	{ID: CharLegal, Key: "legal", Name: "法務", Role: RoleMage,
		HP: 640, HPLvl: 58, Speed: 76, Regen: 2.6, RegenLvl: 0.25,
		// An envelope at 340 px/s; +30% to a target that is rooted, silenced
		// or seized, or stands inside a 競業禁止 of her team (architecture
		// 4.7). One bonus, not two: a rooted target inside her circle
		// takes +30% too, so it is one rider with two conditions.
		Atk: Attack{Name: "存證信函", Dmg: 46, DmgLvl: 6, Interval: 1.1, Reach: 140, ShotSpeed: 340,
			Passive: []Passive{
				{If: CondControlled, Or: CondInZone, InZone: CharLegal, ZoneAb: 2, Effects: []Effect{{Op: OpDamage, Pct: 0.30}}},
			}},
		Ab: legalAb},
	{ID: CharMarketing, Key: "marketing", Name: "行銷", Role: RoleMarksman,
		HP: 680, HPLvl: 62, Speed: 92, Regen: 2.8, RegenLvl: 0.3,
		// A pink heart at 380 px/s; each hit in a row on the same target 5% more, up to +25%.
		Atk: Attack{Name: "按讚", Dmg: 40, DmgLvl: 5, Interval: 0.85, Reach: 150, ShotSpeed: 380,
			Passive: []Passive{{Effects: []Effect{{Op: OpDamage, Pct: 0.05, Scale: ScaleCombo, Max: 0.25}}}}},
		Ab: marketingAb},
	{ID: CharSecretary, Key: "secretary", Name: "秘書", Role: RoleSupport, Support: true, NeedsTeammate: true,
		HP: 800, HPLvl: 60, Speed: 88, Regen: 2.7, RegenLvl: 0.3,
		// A manila folder at 360 px/s. Plain.
		Atk: Attack{Name: "遞文件", Dmg: 42, DmgLvl: 3, Interval: 1.0, Reach: 120, ShotSpeed: 360},
		Ab:  secretaryAb},
	{ID: CharAuditor, Key: "auditor", Name: "稽核", Role: RoleAssassin, Melee: true,
		HP: 640, HPLvl: 65, Speed: 98, Regen: 3.5, RegenLvl: 0.35,
		// +15% to an enemy 社畜 with none of its teammates within 120 px.
		Atk: Attack{Name: "抽查", Dmg: 56, DmgLvl: 6, Interval: 0.9, Reach: 34,
			Passive: []Passive{{If: CondIsolated, Effects: []Effect{{Op: OpDamage, Pct: 0.15, R: IsolatedR}}}}},
		Ab: auditorAb},
}

// 稽核: flags the nearest enemy 社畜 with a flying stamp (one flag at a
// time); warps 30 px past the flagged 社畜 within 360 px and strikes,
// using the flag up; and makes the nearest enemy 社畜 pay back 40% of what
// it dealt her team in the last 4 s (at most 400).
var auditorAb = [3]Ability{
	{Name: "列管", CD: 9, Aim: AimEnemyHero, Range: 200, Miss: MissRefuse,
		Deliver: Deliver{Kind: DeliverMissile, Speed: StampSpeed},
		Hits:    []Effect{{Op: OpDamage, Base: 40, Lvl: 6}, {Op: OpFlag, Class: ClassDebuff, Dur: 6}}},
	{Name: "突擊檢查", CD: 12, Aim: AimFlagged, Range: 360, Miss: MissRefuse,
		Move: &Move{Kind: MoveWarpPast, Past: 30},
		Hits: []Effect{{Op: OpDamage, Base: 110, Lvl: 16}, {Op: OpConsumeFlag, Who: WhoSelf}}},
	{Name: "帳目不符", CD: 40, Aim: AimEnemyHero, Range: 140, Miss: MissRefuse,
		Hits: []Effect{{Op: OpDamage, Base: 120, Lvl: 20, Pct: 0.40, Max: 400, Scale: ScaleDealtToTeam}}},
}

// 法務: a summons circle on the nearest enemy that lands 0.8 s later on
// everyone still inside, hurting and rooting them; tape that strips the
// nearest enemy 社畜's shields and ability 1 and 2 buffs and seizes its
// normal attack; and the non-compete circle where no enemy 社畜 may start
// an ability.
var legalAb = [3]Ability{
	{Name: "法院傳票", CD: 11, Aim: AimEnemy, Range: 160, Miss: MissRefuse,
		Deliver: Deliver{Kind: DeliverDelay, Delay: 0.8}, Area: Area{Kind: AreaCircleAtTarget, R: 55},
		Hits: []Effect{
			{Op: OpDamage, Who: WhoEnemies, Base: 90, Lvl: 14},
			{Op: OpRoot, Class: ClassControl, Who: WhoEnemies, Dur: 1.25},
		}},
	{Name: "假扣押", CD: 13, Aim: AimEnemyHero, Range: 150, Miss: MissRefuse,
		Hits: []Effect{
			{Op: OpStrip}, // before the seize: immunity blocks only the seize
			{Op: OpSeize, Class: ClassControl, Dur: 2},
			{Op: OpDamage, Base: 30, Lvl: 5},
		}},
	{Name: "競業禁止", CD: 42, Aim: AimEnemyHero, Range: 170, Miss: MissRefuse,
		Zone: &Zone{R: 90, Dur: 4, NoCast: true}},
}

// 行銷: a post whose blow grows with how far the target was at the press;
// a burst of speed and a marker to come back to with the same key; and the
// share that jumps from enemy to enemy, weaker each time, never twice on
// one.
var marketingAb = [3]Ability{
	{Name: "觸及率", CD: 7, Aim: AimEnemy, Range: 210, Miss: MissRefuse, Deliver: Deliver{Kind: DeliverMissile, Speed: PostSpeed},
		Hits: []Effect{{Op: OpDamage, Base: 50, Lvl: 12, Max: 110, Scale: ScaleDistance}}},
	{Name: "限時動態", CD: 12, Aim: AimSelf, Recast: &Recast{Life: MarkerLife},
		Self: []Effect{{Op: OpHaste, Class: ClassBuff, Who: WhoSelf, Pct: 0.35, Dur: 3}}},
	{Name: "爆紅", CD: 40, Aim: AimEnemy, Range: 170, Miss: MissRefuse, Area: Area{Kind: AreaChain, R: 90, Jumps: 4, Falloff: 0.15},
		Hits: []Effect{{Op: OpDamage, Who: WhoEnemies, Base: 110, Lvl: 18}}},
}

// 秘書: the boss's coffee that frees the nearest held ally (else the
// nearest, else herself) and makes it immune for 1.5 s; a cleared schedule
// that makes the next ability 1 or 2 of the nearest ally free; and the
// cardboard chairman the enemy aims at as if it were a 社畜.
var secretaryAb = [3]Ability{
	{Name: "老闆的咖啡", CD: 11, Aim: AimAllyCleanse, Range: 150, Miss: MissSelf,
		Hits: []Effect{{Op: OpCleanse}, {Op: OpImmune, Class: ClassBuff, Dur: 1.5}}},
	{Name: "幫您排開行程", CD: 14, Aim: AimAllyBuff, Range: 150, Miss: MissSelf,
		Hits: []Effect{{Op: OpFreeCast, Class: ClassBuff, Dur: 5}}},
	{Name: "董事長立牌", CD: 40, Aim: AimEnemy, Range: DecoyLook, Miss: MissFacing,
		Summon: &Summon{Kind: DecoyKind, HP: 350, HPLvl: 40, Life: 6, Dist: 60}},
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
