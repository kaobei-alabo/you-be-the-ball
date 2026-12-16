package bot

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"

// What an ability is for, read off its kit row (architecture 4.7) rather
// than written for each of the 42: who it aims at, what its effects do and
// to whom. A new or changed row gets a use from the same rules.

// use is when a computer seat presses an ability.
type use uint8

const (
	useNone     use = iota
	useFoe          // aimed at an enemy (a 社畜 first): damage or control on a foe in range
	useFoeArea      // round the caster, on the enemies within its radius
	useHeal         // heals an ally (or itself) who needs it
	useShield       // shields an ally in a fight
	useCleanse      // frees an ally who is held or slowed
	useEscape       // carries or speeds the caster away: in danger
	useBuff         // makes the caster stronger for a fight
	useAllyBuff     // makes an ally stronger for a fight
	useSummon       // puts something down for the enemy to hit
	useGlobal       // works on the whole team wherever it is
	useFlagged      // strikes the enemy the caster flagged before
	nUses
)

// trait is one ability row as a computer seat sees it.
type trait struct {
	use      use
	r        float64 // how far it works, px: the row's range, or its area's radius
	heroOnly bool    // with no enemy 社畜 in range it does not fire
	moves    bool    // carries the caster to (or past) the target
	line     bool    // needs a clear straight line to the target
	windUp   bool    // goes off after a wind-up, so a foe may walk out
	recast   bool    // a second press does something else (限時動態's return)
	self     bool    // aimed at the caster (an area round it, or a buff)
	zone     bool    // leaves a lasting zone round the caster (小心地滑), which a foe walks into
	// runs: carries the caster through and past its target (跑腿), to
	// runDist or the target's distance plus runPast, whichever is more;
	// every other move lands by the target.
	runs             bool
	runDist, runPast float64
	// heal, healLvl: what it heals an ally at level 1, and more a level.
	heal, healLvl float64
}

// traitOf is what row a is for.
func traitOf(a *kit.Ability) trait {
	t := trait{use: useOf(a), r: a.Range, heroOnly: a.Aim == kit.AimEnemyHero, line: a.Line,
		windUp: a.WindUp > 0 || a.Deliver.Kind == kit.DeliverDelay || a.Deliver.Kind == kit.DeliverGrow,
		recast: a.Recast != nil}
	t.moves = a.Move != nil && a.Move.Kind != kit.MoveAway
	if t.moves && a.Move.Kind == kit.MoveRunThrough {
		t.runs, t.runDist, t.runPast = true, a.Move.Dist, a.Move.Past
	}
	if a.Aim == kit.AimSelf {
		t.self, t.r = true, max(a.Area.R, zoneR(a))
		t.zone = a.Zone != nil && a.Area.R == 0
	}
	for _, e := range a.Hits {
		if e.Op == kit.OpHeal {
			t.heal, t.healLvl = e.Base, e.Lvl
			break
		}
	}
	return t
}

// useOf is when row a is pressed, by its aim first, then by what it does.
func useOf(a *kit.Ability) use {
	switch a.Aim {
	case kit.AimEnemy, kit.AimEnemyHero:
		switch {
		case a.Summon != nil:
			return useSummon
		case a.Move != nil && a.Move.Kind == kit.MoveAway:
			return useEscape
		}
		return useFoe
	case kit.AimFlagged:
		return useFlagged
	case kit.AimAllyHeal:
		return useHeal
	case kit.AimAllyCleanse:
		return useCleanse
	case kit.AimAllyBuff:
		if hasOp(a.Hits, kit.OpShield) {
			return useShield
		}
		return useAllyBuff
	case kit.AimSelf:
		return selfUse(a)
	}
	return useNone
}

// selfUse is when a self-aimed row is pressed: a team-wide one in a
// fight, one that reaches enemies round the caster when they are in it, a
// heal round the caster when an ally needs it, a pure burst of speed (or
// a marker to come back to) in danger, anything else as a buff.
func selfUse(a *kit.Ability) use {
	switch {
	case a.Area.Kind == kit.AreaAllAllies:
		return useGlobal
	case reachesFoes(a):
		return useFoeArea
	case a.Area.R > 0 && (hasOp(a.Hits, kit.OpHeal) || hasOp(a.Hits, kit.OpHealFull)):
		return useHeal
	case a.Recast != nil || onlyHaste(a.Self) && len(a.Hits) == 0:
		return useEscape
	}
	return useBuff
}

// reachesFoes is whether a self-aimed row's area or zone does anything to
// enemies.
func reachesFoes(a *kit.Ability) bool {
	if a.Area.R > 0 && anyFoe(a.Hits) {
		return true
	}
	return a.Zone != nil && (anyFoe(a.Zone.Tick) || anyFoe(a.Zone.End))
}

// zoneR is a row's zone radius, 0 without one.
func zoneR(a *kit.Ability) float64 {
	if a.Zone == nil {
		return 0
	}
	return a.Zone.R
}

// anyFoe is whether one of es lands on enemies.
func anyFoe(es []kit.Effect) bool {
	for _, e := range es {
		switch e.Who {
		case kit.WhoEnemies, kit.WhoEnemyHeroes, kit.WhoEnemyUnits:
			return true
		}
	}
	return false
}

// hasOp is whether one of es is op.
func hasOp(es []kit.Effect, op kit.Op) bool {
	for _, e := range es {
		if e.Op == op {
			return true
		}
	}
	return false
}

// onlyHaste is whether es are speed and nothing else.
func onlyHaste(es []kit.Effect) bool {
	for _, e := range es {
		if e.Op != kit.OpHaste {
			return false
		}
	}
	return len(es) > 0
}

// traitsOf is the three rows of 社畜 c.
func traitsOf(c kit.CharID) [3]trait {
	ch := kit.Get(c)
	return [3]trait{traitOf(&ch.Ab[0]), traitOf(&ch.Ab[1]), traitOf(&ch.Ab[2])}
}
