package kit

// Sec is a duration in seconds. Every duration in the kit is in seconds so
// that the tick rate is one constant in sim.
type Sec float64

// CharID is a 社畜, 0..13 in design.md order.
type CharID uint8

const (
	CharManager   CharID = iota // 主管
	CharService                 // 客服
	CharSales                   // 業務
	CharGeneral                 // 總務
	CharIntern                  // 實習生
	CharEngineer                // 工程師
	CharAccount                 // 會計
	CharDesigner                // 設計師
	CharHR                      // 人資
	CharPM                      // 專案經理
	CharLegal                   // 法務
	CharMarketing               // 行銷
	CharSecretary               // 秘書
	CharAuditor                 // 稽核
	NChars        = 14
)

// Role is a 社畜's place in a team.
type Role uint8

const (
	RoleTank Role = iota
	RoleFighter
	RoleAssassin
	RoleMarksman
	RoleMage
	RoleSupport
)

// Char is one 社畜: stats at level 1, what a level adds, the normal attack
// and the three abilities.
type Char struct {
	ID                            CharID
	Key, Name                     string // Key: stable ASCII, for files and flags
	Role                          Role
	Melee, Support, NeedsTeammate bool
	HP, HPLvl, Speed              float64 // Speed in px/s
	Atk                           Attack
	Ab                            [3]Ability
}

// Attack is a 社畜's normal attack.
type Attack struct {
	Dmg, DmgLvl      float64
	Interval, Strike Sec
	Reach, ShotSpeed float64 // px, px/s (0 for melee)
	Passive          []Passive
}

// Passive is a rule on normal attacks (every third hit, a DoT every fourth,
// +30% to minions …), run by the same Op switch as abilities.
type Passive struct {
	Every   int    // every Nth hit; 0 for every hit
	If      Cond   // when the target qualifies
	InZone  CharID // with If == CondInZone: a zone of this 社畜 …
	ZoneAb  int8   // … and this ability slot (法務/3)
	Effects []Effect
}

// Cond is a condition on a passive's target.
type Cond uint8

const (
	CondAlways Cond = iota
	CondMinion
	CondControlled // rooted, silenced or seized
	CondInZone     // inside a zone of the caster's team (InZone, ZoneAb)
	CondIsolated   // no allied 社畜 near the target
)
