package kit

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// rowPin is what one ability row must hold, written by hand from
// design.md and map.md section 12 (architecture 4.7): its aim and miss,
// the set of ops of every effect it runs (Hits, Self, After and its zone),
// the set of Who values they name, its move, area and delivery, whether it
// has a zone, and the numbers that make it the ability it is.
type rowPin struct {
	aim   Aim
	miss  Miss
	ops   []Op
	who   []Who
	move  int8 // a MoveKind, or -1 for none
	area  AreaKind
	deliv DeliverKind
	zone  bool
	nums  string // the row's sizes, as rowNums prints them
}

// rowPins is all 42 rows: the six melee 社畜 (M3) here, the other eight
// (M4) in rangedPins, joined by allPins.
var meleePins = map[string]rowPin{
	"畫大餅": {aim: AimAllyBuff, miss: MissSelf, ops: []Op{OpShield}, who: []Who{WhoTarget}, move: -1,
		nums: "cd10 r160 | hit shield 150+25 4s @target shield"},
	"甩鍋": {aim: AimSelf, ops: []Op{OpDmgTaken, OpReflect}, who: []Who{WhoSelf}, move: -1,
		nums: "cd14 | self dmgtaken -0.35 3s @self buff | self reflect 0.2 3s r130 @self buff"},
	"臨時開會": {aim: AimSelf, ops: []Op{OpPull, OpStun, OpDmgTaken}, who: []Who{WhoEnemies, WhoAllyHeroes}, move: -1,
		area: AreaCircleAtSelf, nums: "cd40 a120 | hit pull 70 @enemies displace | hit stun 1s @enemies control | hit dmgtaken -0.15 3s @ally社畜 buff"},
	"很高興為您服務": {aim: AimSelf, ops: []Op{OpTaunt, OpAggro, OpDmgTaken}, who: []Who{WhoEnemyHeroes, WhoEnemyUnits, WhoSelf},
		move: -1, area: AreaCircleAtSelf, nums: "cd12 a90 | hit taunt 1.25s @enemy社畜 control | hit aggro 3s @enemyunits | self dmgtaken -0.3 2s @self buff"},
	"幫您轉接": {aim: AimEnemy, ops: []Op{OpSwap, OpSlow}, who: []Who{WhoTarget}, move: -1,
		nums: "cd11 r140 w0.15 | hit swap @target displace | hit slow 0.4 1s @target slow"},
	"本通電話將會錄音": {aim: AimSelf, ops: []Op{OpDmgDealt, OpStun}, who: []Who{WhoEnemies, WhoEnemyHeroes}, move: -1, zone: true,
		nums: "cd38 | z100 4s follow | tick dmgdealt -0.35 @enemies debuff | end stun 1.25s @enemy社畜 control"},
	"陌生開發": {aim: AimEnemy, miss: MissFacing, ops: []Op{OpDamage, OpInstantAttack}, who: []Who{WhoTarget, WhoSelf},
		move: int8(MoveDash), nums: "cd8 r170 line m90@600 | hit damage 70+12 @target | hit instant @self"},
	"應酬": {aim: AimSelf, ops: []Op{OpLifesteal, OpAtkInterval}, who: []Who{WhoSelf}, move: -1,
		nums: "cd12 | self lifesteal 0.35 4s @self buff | self atkinterval 0.8 4s @self buff"},
	"年底衝業績": {aim: AimSelf, ops: []Op{OpHaste, OpCDOverride}, who: []Who{WhoSelf}, move: -1,
		nums: "cd40 | self haste 0.3 6s @self buff | self cdoverride slot0 2s 6s @self buff"},
	"送水來了": {aim: AimEnemy, miss: MissFacing, ops: []Op{OpDamage, OpKnockback}, who: []Who{WhoTarget}, move: int8(MoveCharge),
		area: AreaFirstTouched, nums: "cd10 r160 line m160@360 | hit damage 60+10 @target | hit knockback 90 @target displace"},
	"小心地滑": {aim: AimSelf, ops: []Op{OpSlow}, who: []Who{WhoEnemies}, move: -1, zone: true,
		nums: "cd11 unique | z60 4s knock×2 | tick slow 0.4 @enemies slow"},
	"全棟停電": {aim: AimSelf, ops: []Op{OpDamage, OpSlow, OpBuildingDisable}, who: []Who{WhoEnemies}, move: -1,
		area: AreaCircleAtSelf, nums: "cd40 w0.5 a140 | hit damage 100+15 @enemies | hit slow 0.4 2s @enemies slow | hit bldgoff 4s r160 @enemies"},
	"跑腿": {aim: AimEnemy, miss: MissFacing, ops: []Op{OpDamage, OpHalveCDIfNoHero}, who: []Who{WhoEnemies, WhoSelf}, move: int8(MoveRunThrough),
		area: AreaPath, nums: "cd7 r180 line m150@600+40 | hit damage 80+12 @enemies | after halve @self"},
	"準時下班": {aim: AimEnemy, miss: MissFacing, ops: []Op{OpHaste, OpNextAttackPct}, who: []Who{WhoSelf}, move: int8(MoveAway),
		nums: "cd11 r300 m120@600 | self haste 0.4 2s @self buff | self nextattack 0.6 3s @self buff"},
	"轉正機會": {aim: AimEnemyHero, ops: []Op{OpDamage, OpRefund}, who: []Who{WhoTarget}, move: int8(MoveBlink),
		nums: "cd38 r220 line blink | hit damage 180+30 missing 0.15 @target | hit refund 0.8 0.5s @target"},
	"列管": {aim: AimEnemyHero, ops: []Op{OpDamage, OpFlag}, who: []Who{WhoTarget}, move: -1, deliv: DeliverMissile,
		nums: "cd9 r200 shot480 | hit damage 40+6 @target | hit flag 6s @target debuff"},
	"突擊檢查": {aim: AimFlagged, ops: []Op{OpDamage, OpConsumeFlag}, who: []Who{WhoTarget, WhoSelf}, move: int8(MoveWarpPast),
		nums: "cd12 r360 warp+30 | hit damage 110+16 @target | hit consumeflag @self"},
	"帳目不符": {aim: AimEnemyHero, ops: []Op{OpDamage}, who: []Who{WhoTarget}, move: -1,
		nums: "cd40 r140 | hit damage 120+20 dealt 0.4 max400 @target"},
}

// TestEveryRowIsPinned: every one of the 42 rows is written and matches
// its pin exactly (ops, Who values, aim, move, area, delivery, zone and
// sizes), and no pin names a row the kit does not have.
func TestEveryRowIsPinned(t *testing.T) {
	pins := allPins()
	seen := 0
	for i := range All() {
		c := &All()[i]
		for k := range c.Ab {
			a := &c.Ab[k]
			pin, ok := pins[a.Name]
			if !ok || !a.Written() {
				t.Errorf("%s: %s pinned %v, written %v", c.Name, a.Name, ok, a.Written())
				continue
			}
			seen++
			if got := pinOf(a); fmt.Sprint(got) != fmt.Sprint(pin) {
				t.Errorf("%s: %s\n got  %+v\n want %+v", c.Name, a.Name, got, pin)
			}
		}
	}
	if seen != len(pins) || seen != 42 {
		t.Errorf("%d pinned rows found of %d pins, want 42", seen, len(pins))
	}
}

// allPins is meleePins and rangedPins together.
func allPins() map[string]rowPin {
	out := map[string]rowPin{}
	for _, m := range []map[string]rowPin{meleePins, rangedPins} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// pinOf is the pin a row would need.
func pinOf(a *Ability) rowPin {
	p := rowPin{aim: a.Aim, miss: a.Miss, move: -1, area: a.Area.Kind, deliv: a.Deliver.Kind, zone: a.Zone != nil, nums: rowNums(a)}
	if a.Move != nil {
		p.move = int8(a.Move.Kind)
	}
	for _, e := range effectsOf(a) {
		if !slices.Contains(p.ops, e.Op) {
			p.ops = append(p.ops, e.Op)
		}
		if !slices.Contains(p.who, e.Who) {
			p.who = append(p.who, e.Who)
		}
	}
	return p
}

// effectsOf is every effect of a row, in the order a reader meets them.
func effectsOf(a *Ability) []Effect {
	out := append(append(append([]Effect(nil), a.Hits...), a.Self...), a.After...)
	if a.Zone != nil {
		out = append(append(out, a.Zone.Tick...), a.Zone.End...)
	}
	return out
}

// rowNums prints a row's sizes in a short fixed form, so the pin states
// every number design.md gives (cooldown, range, wind-up, area, move and
// each effect's size, level step and time).
func rowNums(a *Ability) string {
	var b strings.Builder
	fmt.Fprintf(&b, "cd%v", float64(a.CD))
	if a.Range > 0 {
		fmt.Fprintf(&b, " r%v", a.Range)
	}
	if a.Line {
		b.WriteString(" line")
	}
	if a.Unique {
		b.WriteString(" unique")
	}
	if a.WindUp > 0 {
		fmt.Fprintf(&b, " w%v", float64(a.WindUp))
	}
	if a.Area.R > 0 {
		fmt.Fprintf(&b, " a%v", a.Area.R)
	}
	if a.Deliver.Speed > 0 {
		fmt.Fprintf(&b, " shot%v", a.Deliver.Speed)
	}
	if d := a.Deliver; d.Delay > 0 {
		fmt.Fprintf(&b, " after%vs", float64(d.Delay))
		if d.R0 > 0 {
			fmt.Fprintf(&b, " from%v", d.R0)
		}
	}
	if ar := a.Area; ar.L > 0 {
		fmt.Fprintf(&b, " line%vx%v", ar.L, ar.W)
	}
	if ar := a.Area; ar.Jumps > 0 {
		fmt.Fprintf(&b, " jumps%d -%v", ar.Jumps, ar.Falloff)
	}
	if a.Recast != nil {
		fmt.Fprintf(&b, " recast%vs", float64(a.Recast.Life))
	}
	if m := a.Summon; m != nil {
		fmt.Fprintf(&b, " summon%d %v+%v %vs at%v", m.Kind, m.HP, m.HPLvl, float64(m.Life), m.Dist)
	}
	if m := a.Move; m != nil {
		switch {
		case m.Kind == MoveBlink:
			b.WriteString(" blink")
		case m.Kind == MoveWarpPast:
			fmt.Fprintf(&b, " warp+%v", m.Past)
		case m.Past > 0:
			fmt.Fprintf(&b, " m%v@%v+%v", m.Dist, m.Speed, m.Past)
		default:
			fmt.Fprintf(&b, " m%v@%v", m.Dist, m.Speed)
		}
	}
	if z := a.Zone; z != nil {
		fmt.Fprintf(&b, " | z%v %vs", z.R, float64(z.Dur))
		if z.Follow {
			b.WriteString(" follow")
		}
		if z.KnockbackMul > 0 {
			fmt.Fprintf(&b, " knock×%v", z.KnockbackMul)
		}
		if z.Every > 0 {
			fmt.Fprintf(&b, " every%vs ramp%v", float64(z.Every), z.Ramp)
		}
		if z.OwnerOn {
			b.WriteString(" owneron")
		}
		if z.NoCast {
			b.WriteString(" nocast")
		}
	}
	for _, l := range effectLists(a) {
		for _, e := range l.es {
			fmt.Fprintf(&b, " | %s %s %s%s", l.name, effectNums(e), whoWords[e.Who], classWords[e.Class])
		}
	}
	return b.String()
}

// effectLists is a row's effect lists with their names, so a pin states
// in which list each effect is (a stun at a zone's end is not a stun at
// every tick of it).
func effectLists(a *Ability) []struct {
	name string
	es   []Effect
} {
	ls := []struct {
		name string
		es   []Effect
	}{{"hit", a.Hits}, {"self", a.Self}, {"after", a.After}}
	if a.Zone != nil {
		ls = append(ls, struct {
			name string
			es   []Effect
		}{"tick", a.Zone.Tick}, struct {
			name string
			es   []Effect
		}{"end", a.Zone.End})
	}
	return ls
}

// whoWords and classWords name each effect's Who and Class in rowNums,
// so the pin says whom it lands on and what strip, cleanse and immunity
// take it for.
var (
	whoWords = map[Who]string{
		WhoTarget: "@target", WhoSelf: "@self", WhoEnemies: "@enemies", WhoEnemyHeroes: "@enemy社畜",
		WhoEnemyUnits: "@enemyunits", WhoOthers: "@others", WhoAllies: "@allies", WhoAllyHeroes: "@ally社畜",
		WhoAllyMinions: "@allyminions", WhoAll: "@all",
	}
	classWords = map[Class]string{
		ClassNone: "", ClassControl: " control", ClassSlow: " slow", ClassDisplace: " displace", ClassBuff: " buff",
		ClassShield: " shield", ClassDebuff: " debuff", ClassZone: " zone",
	}
)

// opWords names the ops of the melee rows in rowNums.
var opWords = map[Op]string{
	OpDamage: "damage", OpShield: "shield", OpDmgTaken: "dmgtaken", OpDmgDealt: "dmgdealt", OpReflect: "reflect",
	OpPull: "pull", OpStun: "stun", OpTaunt: "taunt", OpAggro: "aggro", OpSwap: "swap", OpSlow: "slow",
	OpInstantAttack: "instant", OpLifesteal: "lifesteal", OpAtkInterval: "atkinterval", OpHaste: "haste",
	OpCDOverride: "cdoverride", OpKnockback: "knockback", OpBuildingDisable: "bldgoff", OpHalveCDIfNoHero: "halve",
	OpNextAttackPct: "nextattack", OpRefund: "refund", OpFlag: "flag", OpConsumeFlag: "consumeflag",
	OpSilence: "silence", OpRoot: "root", OpSeize: "seize", OpStrip: "strip", OpCleanse: "cleanse", OpImmune: "immune",
	OpFreeCast: "freecast", OpHeal: "heal", OpHealFull: "healfull", OpCDAdd: "cdadd", OpCDSet: "cdset",
	OpCDCutPct: "cdcut", OpReach: "reach", OpExtraTarget: "extratarget", OpMark: "mark", OpDoT: "dot",
}

// effectNums is one effect's sizes for rowNums.
func effectNums(e Effect) string {
	s := opWords[e.Op]
	if s == "" {
		s = fmt.Sprintf("op%d", e.Op)
	}
	switch e.Op {
	case OpCDOverride:
		s += fmt.Sprintf(" slot%d %vs", e.Slot, float64(e.Value))
	case OpCDAdd, OpCDSet:
		s += fmt.Sprintf(" %vs", float64(e.Value))
	case OpCDCutPct:
		s += fmt.Sprintf(" slot%d", e.Slot)
	}
	if e.Base != 0 {
		s += fmt.Sprintf(" %v", e.Base)
	}
	if e.Lvl != 0 {
		s += fmt.Sprintf("+%v", e.Lvl)
	}
	switch {
	case e.Scale == ScaleMissingHP:
		s += fmt.Sprintf(" missing %v", e.Pct)
	case e.Scale == ScaleDealtToTeam:
		s += fmt.Sprintf(" dealt %v max%v", e.Pct, e.Max)
	case e.Scale == ScaleDistance:
		s += fmt.Sprintf(" by distance to %v", e.Max)
	case e.Pct != 0:
		s += fmt.Sprintf(" %.4g", e.Pct)
	}
	if e.Dur > 0 {
		s += fmt.Sprintf(" %.4gs", float64(e.Dur))
	}
	if e.R > 0 {
		s += fmt.Sprintf(" r%v", e.R)
	}
	if e.Delay > 0 {
		s += fmt.Sprintf(" after%vs", float64(e.Delay))
	}
	if e.Once > 0 {
		s += fmt.Sprintf(" once/%vs", float64(e.Once))
	}
	return s
}

// TestRowsTheSimRuns: every row Validate passes is written in the kit's
// vocabulary only; and a row with an unknown op or the wrong class is
// refused, so the vocabulary checks cannot go quiet.
func TestRowsTheSimRuns(t *testing.T) {
	good := Ability{Name: "x", CD: 9, Aim: AimEnemy, Range: 100, Hits: []Effect{{Op: OpStun, Class: ClassControl, Dur: 1}}}
	if err := validRow(&good); err != nil {
		t.Fatalf("a good row: %v", err)
	}
	for name, bad := range map[string]Ability{
		"unknown op":    {Aim: AimSelf, Self: []Effect{{Op: NOps}}},
		"stun as buff":  {Aim: AimSelf, Self: []Effect{{Op: OpStun, Class: ClassBuff}}},
		"no range":      {Aim: AimEnemy, Hits: []Effect{{Op: OpDamage}}},
		"line, no move": {Aim: AimEnemy, Range: 9, Line: true, Hits: []Effect{{Op: OpDamage}}},
		"swept, no speed": {Aim: AimEnemy, Range: 9, Move: &Move{Kind: MoveDash, Dist: 9},
			Hits: []Effect{{Op: OpDamage}}},
		"circle, no target": {Aim: AimSelf, Area: Area{Kind: AreaCircleAtSelf, R: 9}, Hits: []Effect{{Op: OpDamage}}},
		"delay, no time": {Aim: AimEnemy, Range: 9, Deliver: Deliver{Kind: DeliverDelay}, Area: Area{Kind: AreaCircleAtTarget, R: 9},
			Hits: []Effect{{Op: OpDamage}}},
		"grows to less": {Aim: AimEnemy, Range: 9, Deliver: Deliver{Kind: DeliverGrow, Delay: 1, R0: 50}, Area: Area{Kind: AreaCircleAtTarget, R: 40},
			Hits: []Effect{{Op: OpDamage}}},
		"chain, no jumps": {Aim: AimEnemy, Range: 9, Area: Area{Kind: AreaChain, R: 90}, Hits: []Effect{{Op: OpDamage}}},
		"line, no width":  {Aim: AimEnemy, Range: 9, Area: Area{Kind: AreaLine, L: 200}, Hits: []Effect{{Op: OpDamage}}},
		"aimed recast":    {Aim: AimEnemy, Range: 9, Recast: &Recast{Life: 6}, Hits: []Effect{{Op: OpDamage}}},
		"summon, no life": {Aim: AimEnemy, Range: 9, Summon: &Summon{HP: 1, Dist: 60}},
		"ramp, no clock":  {Aim: AimEnemy, Range: 9, Zone: &Zone{R: 9, Dur: 1, Ramp: []float64{1}}},
		"distance down":   {Aim: AimEnemy, Range: 9, Hits: []Effect{{Op: OpDamage, Base: 50, Max: 40, Scale: ScaleDistance}}},
		"negative delay":  {Aim: AimSelf, Self: []Effect{{Op: OpSlow, Class: ClassSlow, Pct: 0.3, Dur: 2, Delay: -1}}},
		"mark as buff":    {Aim: AimSelf, Self: []Effect{{Op: OpMark, Class: ClassBuff, Pct: 0.3}}},
	} {
		if err := validRow(&bad); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
