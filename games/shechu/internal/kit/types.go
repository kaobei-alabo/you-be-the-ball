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
	// Regen and RegenLvl are the 社畜's own health regeneration in HP/s at
	// level 1 and what each level adds (design.md "Health regeneration"):
	// small, so it tidies chip damage between fights without deciding one.
	// Both are whole multiples of RegenStep, so the sim adds them exactly.
	Regen, RegenLvl float64
	Atk             Attack
	Ab              [3]Ability
	// Aura is a lasting effect round the 社畜 itself, per second (人資's
	// 4 HP/s within 80 px); nil for the others.
	Aura *Effect
}

// HPAt is the 社畜's most health at level lvl (1..8): the base and one
// step per level above the first.
func (c *Char) HPAt(lvl int) float64 { return c.HP + c.HPLvl*float64(max(lvl, 1)-1) }

// RegenAt is the 社畜's regeneration in HP/s at level lvl (1..8).
func (c *Char) RegenAt(lvl int) float64 { return c.Regen + c.RegenLvl*float64(max(lvl, 1)-1) }

// Attack is a 社畜's normal attack. Strike is how long after the start of
// a swing the hit lands or the shot leaves; it is 0 for every 社畜 until the
// real models have their swing timings (M3), so a hit lands on the tick it
// starts.
type Attack struct {
	Name             string // 拍肩, 丟 Bug …
	Dmg, DmgLvl      float64
	Interval, Strike Sec
	Reach, ShotSpeed float64 // px, px/s (0 for melee)
	Passive          []Passive
}

// DmgAt is the attack's damage at level lvl (1..8).
func (a *Attack) DmgAt(lvl int) float64 { return a.Dmg + a.DmgLvl*float64(max(lvl, 1)-1) }

// Passive is a rule on normal attacks (every third hit, a DoT every fourth,
// +30% to minions …), run by the same Op switch as abilities.
//
// What its effects mean on a hit: OpDamage with Base/Lvl adds that much to
// the hit; OpDamage with Pct multiplies the hit by 1+Pct (with ScaleCombo,
// by 1 + Pct × the hits before it in a row on the same target, at most
// Max); OpDoT puts Base damage over Dur on the target; OpSlow slows it by
// Pct for Dur. Riders other than damage never touch a building.
type Passive struct {
	Every   int    // every Nth hit; 0 for every hit
	Row     bool   // count Every over hits in a row on the same target, not all hits
	If      Cond   // when the target qualifies
	Or      Cond   // … or this second condition holds (CondAlways: none); the rider still counts once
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
