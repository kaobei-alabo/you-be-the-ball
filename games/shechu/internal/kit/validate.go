package kit

import (
	"fmt"
	"math"
)

// wantRoles is how many 社畜 each Role has: 2/2/2/3/2/3 (architecture 8.1).
var wantRoles = [...]int{RoleTank: 2, RoleFighter: 2, RoleAssassin: 2, RoleMarksman: 3, RoleMage: 2, RoleSupport: 3}

// Cooldown bounds of design.md: abilities 1 and 2 take 7-14 s, ability 3
// (the big one) 38-45 s.
const (
	cdSmallMin, cdSmallMax Sec = 7, 14
	cdBigMin, cdBigMax     Sec = 38, 45
)

// Validate checks the kit as a whole: the stat table, the attacks and
// their riders, and the ability rows as far as they are written (names and
// cooldowns in M2; the interpreter's fields join it with M3 and M4).
func Validate() error {
	var roles [len(wantRoles)]int
	names := map[string]bool{}
	melee, needs := 0, 0
	for i := range All() {
		c := &All()[i]
		if err := validChar(i, c, names); err != nil {
			return err
		}
		roles[c.Role]++
		if c.Melee {
			melee++
		}
		if c.NeedsTeammate {
			needs++
		}
	}
	if roles != wantRoles {
		return fmt.Errorf("kit: roles %v, want %v", roles, wantRoles)
	}
	if melee != 6 || needs != 4 {
		return fmt.Errorf("kit: %d melee and %d needing a teammate, want 6 and 4", melee, needs)
	}
	return nil
}

// validChar checks one 社畜; names collects every name seen (社畜 and
// abilities), which must all differ.
func validChar(i int, c *Char, names map[string]bool) error {
	switch {
	case int(c.ID) != i:
		return fmt.Errorf("kit: 社畜 %d has id %d", i, c.ID)
	case c.Name == "" || names[c.Name]:
		return fmt.Errorf("kit: 社畜 %d: missing or repeated name %q", i, c.Name)
	case c.HP <= 0 || c.HPLvl <= 0 || c.Speed <= 0 || c.Atk.Interval <= 0 || c.Atk.Reach <= 0 || c.Atk.Dmg <= 0:
		return fmt.Errorf("kit: %s: missing stats", c.Name)
	case int(c.Role) >= len(wantRoles):
		return fmt.Errorf("kit: %s: unknown role %d", c.Name, c.Role)
	case c.Atk.Name == "":
		return fmt.Errorf("kit: %s: the attack has no name", c.Name)
	case c.Melee != (c.Atk.ShotSpeed == 0):
		return fmt.Errorf("kit: %s: melee %v with shot speed %v", c.Name, c.Melee, c.Atk.ShotSpeed)
	case c.Support != (c.Role == RoleSupport):
		return fmt.Errorf("kit: %s: support flag and role disagree", c.Name)
	case c.Regen <= 0 || c.RegenLvl <= 0 || !onRegenStep(c.Regen) || !onRegenStep(c.RegenLvl):
		return fmt.Errorf("kit: %s: regeneration %v (+%v) must be positive whole steps of %v HP/s", c.Name, c.Regen, c.RegenLvl, RegenStep)
	}
	names[c.Name] = true
	for _, p := range c.Atk.Passive {
		if err := validPassive(c, p); err != nil {
			return err
		}
	}
	if a := c.Aura; a != nil && (a.R <= 0 || a.Base <= 0 || a.Op >= NOps) {
		return fmt.Errorf("kit: %s: aura %+v", c.Name, *a)
	}
	for k := range c.Ab {
		a := &c.Ab[k]
		lo, hi := cdSmallMin, cdSmallMax
		if k == 2 {
			lo, hi = cdBigMin, cdBigMax
		}
		if a.Name == "" || names[a.Name] {
			return fmt.Errorf("kit: %s: ability %d: missing or repeated name %q", c.Name, k+1, a.Name)
		}
		if a.CD < lo || a.CD > hi {
			return fmt.Errorf("kit: %s: %s: cooldown %v s, want %v-%v", c.Name, a.Name, a.CD, lo, hi)
		}
		names[a.Name] = true
		if a.Written() {
			if err := validRow(a); err != nil {
				return fmt.Errorf("kit: %s: %s: %w", c.Name, a.Name, err)
			}
		}
	}
	return nil
}

// validPassive checks one attack rider: a known condition, effects that
// the attack interpreter runs, sizes that make sense.
func validPassive(c *Char, p Passive) error {
	if p.Every < 0 || p.If > CondIsolated || p.Or > CondIsolated || (p.Or != CondAlways && p.If == CondAlways) || len(p.Effects) == 0 || (p.Row && p.Every < 2) {
		return fmt.Errorf("kit: %s: rider %+v", c.Name, p)
	}
	for _, e := range p.Effects {
		ok := false
		switch e.Op {
		case OpDamage:
			ok = (e.Base > 0) != (e.Pct > 0) && (e.Scale == ScaleNone || e.Scale == ScaleCombo && e.Max > 0)
		case OpDoT:
			ok = e.Base > 0 && e.Dur > 0 && e.Class == ClassDebuff
		case OpSlow:
			ok = e.Pct > 0 && e.Pct < 1 && e.Dur > 0 && e.Class == ClassSlow
		}
		if !ok {
			return fmt.Errorf("kit: %s: rider effect %+v", c.Name, e)
		}
	}
	return nil
}

// onRegenStep is whether v HP/s is a whole number of RegenSteps, which the
// sim adds exactly in fixed point.
func onRegenStep(v float64) bool {
	n := v / RegenStep
	return math.Abs(n-math.Round(n)) < 1e-9
}

// opClass is the Class each Op must carry, so strip, cleanse and the
// immunities find what they act on from data alone (design.md "Control
// rules"); ops missing from it carry ClassNone, or a sign-dependent class
// (classOf).
var opClass = map[Op]Class{
	OpStun: ClassControl, OpRoot: ClassControl, OpSilence: ClassControl, OpTaunt: ClassControl, OpSeize: ClassControl,
	OpSlow: ClassSlow, OpKnockback: ClassDisplace, OpPull: ClassDisplace, OpSwap: ClassDisplace,
	OpShield: ClassShield, OpHaste: ClassBuff, OpAtkInterval: ClassBuff, OpReach: ClassBuff, OpLifesteal: ClassBuff,
	OpReflect: ClassBuff, OpNextAttackPct: ClassBuff, OpCDOverride: ClassBuff, OpFreeCast: ClassBuff,
	OpImmune: ClassBuff, OpExtraTarget: ClassBuff, OpDoT: ClassDebuff, OpFlag: ClassDebuff, OpMark: ClassDebuff,
}

// classOf is the Class effect e must carry: its op's, or for the damage
// modifiers by their sign (taking less or dealing more is a buff, the
// opposite a debuff).
func classOf(e Effect) Class {
	switch e.Op {
	case OpDmgTaken:
		if e.Pct < 0 {
			return ClassBuff
		}
		return ClassDebuff
	case OpDmgDealt:
		if e.Pct > 0 {
			return ClassBuff
		}
		return ClassDebuff
	}
	return opClass[e.Op]
}

// validRow checks a written ability row: known kinds, the sizes its kinds
// need, and every effect with a known op, the class that op carries, and
// a Who the row's area can give.
func validRow(a *Ability) error {
	switch {
	case a.Aim > AimFacing || a.Miss > MissSelf || a.Area.Kind > AreaAllAllies || a.Deliver.Kind > DeliverGrow:
		return fmt.Errorf("unknown aim, miss, area or delivery")
	case a.Aim != AimSelf && a.Range <= 0:
		return fmt.Errorf("aimed with no range")
	case a.WindUp < 0 || a.Deliver.Kind == DeliverMissile && a.Deliver.Speed <= 0:
		return fmt.Errorf("wind-up %v, delivery %+v", a.WindUp, a.Deliver)
	case a.Line && (a.Move == nil || a.Move.Kind == MoveAway || a.Move.Kind == MoveWarpPast):
		return fmt.Errorf("a clear line is only for moving to the target")
	case (a.Deliver.Kind == DeliverDelay || a.Deliver.Kind == DeliverGrow) && a.Deliver.Delay <= 0:
		return fmt.Errorf("a delayed delivery with no delay")
	case a.Deliver.Kind == DeliverGrow && (a.Deliver.R0 <= 0 || a.Deliver.R0 >= a.Area.R):
		return fmt.Errorf("a growing area from %v to %v px", a.Deliver.R0, a.Area.R)
	case a.Area.Kind == AreaLine && (a.Area.L <= 0 || a.Area.W <= 0):
		return fmt.Errorf("a line with no length or width")
	case a.Area.Kind == AreaChain && (a.Area.R <= 0 || a.Area.Jumps <= 0 || a.Area.Falloff < 0 || a.Area.Falloff >= 1):
		return fmt.Errorf("a chain %+v", a.Area)
	case a.Recast != nil && (a.Recast.Life <= 0 || a.Aim != AimSelf):
		return fmt.Errorf("a recast %+v on aim %d", *a.Recast, a.Aim)
	case a.Summon != nil && (a.Summon.HP <= 0 || a.Summon.Life <= 0 || a.Summon.Dist <= 0):
		return fmt.Errorf("a summon %+v", *a.Summon)
	}
	if m := a.Move; m != nil {
		swept := m.Kind == MoveDash || m.Kind == MoveCharge || m.Kind == MoveRunThrough || m.Kind == MoveAway
		if m.Kind > MoveWarpPast || swept != (m.Speed > 0) || (m.Kind == MoveCharge || m.Kind == MoveRunThrough) && m.Dist <= 0 {
			return fmt.Errorf("move %+v", *m)
		}
	}
	circle := a.Area.Kind == AreaCircleAtSelf || a.Area.Kind == AreaCircleAtTarget
	if circle && a.Area.R <= 0 {
		return fmt.Errorf("a circle with no radius")
	}
	for _, list := range [][]Effect{a.Hits, a.Self, a.After} {
		for _, e := range list {
			if err := validEffect(e); err != nil {
				return err
			}
		}
	}
	for _, e := range a.Hits {
		if e.Who == WhoTarget && (a.Area.Kind == AreaCircleAtSelf || a.Area.Kind == AreaAllAllies) {
			return fmt.Errorf("%v aims at no target in its area", e.Op)
		}
	}
	if z := a.Zone; z != nil {
		if z.R <= 0 || z.Dur <= 0 || z.Every < 0 || len(z.Ramp) > 0 && z.Every <= 0 {
			return fmt.Errorf("zone %+v", *z)
		}
		for _, e := range append(append([]Effect(nil), z.Tick...), z.End...) {
			if err := validEffect(e); err != nil {
				return err
			}
		}
	}
	return nil
}

// validEffect checks one effect: a known op, the class it carries, a
// known Who and scale, no negative time.
func validEffect(e Effect) error {
	switch {
	case e.Op >= NOps || e.Who > WhoAll || e.Scale > ScaleCombo || e.Dur < 0 || e.Delay < 0 || e.Once < 0:
		return fmt.Errorf("effect %+v", e)
	case e.Scale == ScaleDistance && e.Max <= e.Base:
		return fmt.Errorf("damage by distance from %v to %v", e.Base, e.Max)
	case e.Class != classOf(e):
		return fmt.Errorf("%v carries class %d, want %d", e.Op, e.Class, classOf(e))
	}
	return nil
}
