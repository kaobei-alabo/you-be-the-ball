package sim

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The interpreter's one switch over kit.Op (architecture 4.7): every
// effect of every row, on one unit. Damage is queued as a hit for step 10,
// so hits stay simultaneous; statuses land at once; displacements are set
// as forced moves that phys carries out in step 8 (forced.go). Control
// and displacement never touch a building: a building only takes damage.

// castCtx is who is casting what: the caster, the slot, its level, the
// area's centre, the way a knockback pushes (zero: away from the caster),
// the target the row locked, and for a zone's tick how long its statuses
// last (0: the effect's own Dur). dist is how far the target was at the
// press (ScaleDistance); mul a factor on the damage (爆紅's falloff per
// jump; 0 is 1); tick whether the damage is a zone's tick (damage over
// time to 甩鍋, never thrown back).
type castCtx struct {
	h       *Hero
	slot    int8
	lvl     int
	centre  world.Pt
	push    world.Pt
	target  UnitID
	hitHero bool
	hold    int32
	dist    float64
	mul     float64
	tick    bool
}

// apply runs effect e of ctx on unit id, and keeps the assist records
// when it lands. A building takes only damage; a decoy only damage and
// damage over time. An effect with a Delay is held back (later) and lands
// then; one with Once lands on a unit at most once in that long from the
// same caster's ability.
func (s *State) apply(ctx *castCtx, e kit.Effect, id UnitID) {
	if e.Delay > 0 {
		s.later(ctx, e, id)
		return
	}
	if _, isBldg := bldgIndex(id); isBldg {
		if e.Op == kit.OpDamage {
			s.abilityDamage(ctx, e, id)
		}
		return
	}
	c := s.coreOf(id)
	if c == nil || !s.live(id) || c.Kind == UnitDecoy && !decoyTakes(e.Op) {
		return
	}
	if e.Once > 0 && !s.once(ctx, e, c) {
		return
	}
	if s.applyOn(ctx, e, c) {
		s.helped(ctx, e, c)
	}
}

// once is the Once rule of e on c (改需求's +2.5 s at most once per 4 s on
// one target): false if it landed from this caster's ability within Once;
// else it is marked as landing now (a hidden SKOnce status) and true.
func (s *State) once(ctx *castCtx, e kit.Effect, c *Core) bool {
	for i := range int(c.St.N) {
		if st := &c.St.A[i]; st.Kind == SKOnce && st.Src == ctx.h.ID && st.Abil == uint8(ctx.slot) && st.Aux == float64(e.Op) {
			return false
		}
	}
	c.St.add(Status{Kind: SKOnce, Src: ctx.h.ID, Abil: uint8(ctx.slot), Left: Ticks(e.Once), Aux: float64(e.Op)})
	return true
}

// later holds effect e of ctx on unit id back by its Delay; laterTicks
// lands it then.
func (s *State) later(ctx *castCtx, e kit.Effect, id UnitID) {
	n := Ticks(e.Delay)
	e.Delay = 0
	s.Later = append(s.Later, Later{To: id, Src: ctx.h.ID, Slot: ctx.slot, Lvl: int8(ctx.lvl), Left: n, E: e})
}

// laterTicks is step 3's part for held-back effects: each counts down and
// lands when its time is up, on its unit if that is still in play (a 社畜
// that died or went 去開會 in between has lost it: leavePlay).
func (s *State) laterTicks() {
	if len(s.Later) == 0 {
		return
	}
	keep := s.Later[:0]
	for _, l := range s.Later {
		if l.Left--; l.Left > 0 {
			keep = append(keep, l)
			continue
		}
		if h := s.heroOf(l.Src); h != nil {
			ctx := s.ctxOf(h, l.Slot, l.To)
			ctx.lvl = int(l.Lvl)
			s.apply(&ctx, l.E, l.To)
		}
	}
	clear(s.Later[len(keep):])
	s.Later = keep
}

// applyOn is the switch itself. It reports whether the effect landed.
func (s *State) applyOn(ctx *castCtx, e kit.Effect, c *Core) bool {
	h := ctx.h
	switch e.Op {
	case kit.OpDamage:
		s.abilityDamage(ctx, e, c.ID)
	case kit.OpDoT:
		every := Ticks(DoTEvery)
		n := max(1, Ticks(e.Dur)/every)
		c.St.add(Status{Kind: SKDoT, Class: e.Class, Src: h.ID, Abil: uint8(ctx.slot), Left: n * every,
			Mag: s.amount(ctx, e, c) / float64(n), Aux: float64(every)})
	case kit.OpHeal:
		s.heal(h, c, s.amount(ctx, e, c))
	case kit.OpHealFull:
		s.heal(h, c, c.MaxHP-c.HP)
	case kit.OpShield:
		c.St.add(s.timed(ctx, SKShield, e, s.amount(ctx, e, c)))
	case kit.OpSlow:
		if !s.slowable(c) {
			return false
		}
		k := SKSlow
		if e.Burnout {
			k = SKBurnout // 爆肝: a slow by every rule, shown as itself
		}
		c.St.add(s.timed(ctx, k, e, e.Pct))
	case kit.OpStun, kit.OpRoot, kit.OpSilence, kit.OpTaunt, kit.OpSeize:
		return s.control(c, s.timed(ctx, controlKind[e.Op], e, 0))
	case kit.OpAggro:
		if c.Kind == UnitHero || c.BK == world.KindClock {
			return false // the clock goes for nobody: control does nothing to it
		}
		c.St.add(s.timed(ctx, SKAggro, e, 0))
	case kit.OpKnockback, kit.OpPull, kit.OpSwap:
		return s.displace(ctx, e, c)
	case kit.OpMark:
		c.St.add(s.timed(ctx, SKMark, e, e.Pct))
	case kit.OpStrip, kit.OpCleanse:
		if s.holdOff {
			s.held = append(s.held, heldFx{to: c.ID, op: e.Op})
			return true
		}
		s.takeOff(c, e.Op)
	default:
		return s.applyMore(ctx, e, c)
	}
	return true
}

// applyMore is the rest of the switch: buffs, the cooldown ops and the
// 社畜-only bookkeeping (flags, refunds).
func (s *State) applyMore(ctx *castCtx, e kit.Effect, c *Core) bool {
	h, v := ctx.h, s.heroOf(c.ID)
	switch e.Op {
	case kit.OpHaste, kit.OpAtkInterval, kit.OpDmgTaken, kit.OpDmgDealt, kit.OpLifesteal, kit.OpNextAttackPct,
		kit.OpImmune, kit.OpFreeCast:
		c.St.add(s.timed(ctx, buffKind[e.Op], e, e.Pct))
	case kit.OpReach:
		c.St.add(s.timed(ctx, SKReach, e, e.Base))
	case kit.OpExtraTarget:
		c.St.add(s.timed(ctx, SKExtraTarget, e, e.R))
	case kit.OpReflect:
		st := s.timed(ctx, SKReflect, e, e.Pct)
		st.Aux = e.R
		c.St.add(st)
	case kit.OpCDOverride:
		st := s.timed(ctx, SKCDOverride, e, float64(e.Value))
		st.Aux = float64(e.Slot)
		c.St.add(st)
	case kit.OpInstantAttack:
		if v != nil {
			v.AtkT = 0
		}
	case kit.OpRefund:
		c.St.add(s.timed(ctx, SKRefund, e, e.Pct))
	case kit.OpHalveCDIfNoHero:
		if !ctx.hitHero {
			h.CD[ctx.slot] = max(0, h.CD[ctx.slot]-Ticks(kit.Get(h.Char).Ab[ctx.slot].CD)/2)
		}
	case kit.OpFlag:
		s.flag(h, c, e)
	case kit.OpConsumeFlag:
		s.unflag(h)
	case kit.OpCDAdd, kit.OpCDSet, kit.OpCDCutPct:
		if v == nil {
			return false
		}
		skip := int8(-1)
		if v == h {
			skip = ctx.slot // never the ability being cast (死線提前's own cooldown)
		}
		cooldownOp(v, e, skip)
	default:
		return false // OpBuildingDisable is the delivery's (disableBuildings)
	}
	return true
}

// controlKind and buffKind are the status kind of each op that is just a
// status.
var (
	controlKind = map[kit.Op]SK{kit.OpStun: SKStun, kit.OpRoot: SKRoot, kit.OpSilence: SKSilence, kit.OpTaunt: SKTaunt, kit.OpSeize: SKSeize}
	buffKind    = map[kit.Op]SK{kit.OpHaste: SKHaste, kit.OpAtkInterval: SKAtkInterval, kit.OpDmgTaken: SKDmgTaken,
		kit.OpDmgDealt: SKDmgDealt, kit.OpLifesteal: SKLifesteal, kit.OpNextAttackPct: SKNextAttack,
		kit.OpImmune: SKImmune, kit.OpFreeCast: SKFreeCast}
)

// timed is a status of kind k from effect e of ctx with size mag: it
// lasts the effect's Dur, or while a zone holds it, until the zone's next
// tick.
func (s *State) timed(ctx *castCtx, k SK, e kit.Effect, mag float64) Status {
	st := statusOf(k, e, ctx.h.ID, ctx.slot, mag)
	if ctx.hold > 0 {
		st.Left = ctx.hold
	}
	return st
}

// minionOrHero is whether c is a unit slows work on: a 社畜, a minion or
// a creature, never the clock (map.md section 6: control does nothing to
// it). A slow on the copier or the whiteboard lands and does nothing:
// they never move.
func (s *State) minionOrHero(c *Core) bool {
	return c.Kind == UnitHero || c.Kind == UnitMinion || c.Kind == UnitCreature && c.BK != world.KindClock
}

// slowable is whether a slow may land on c: a 社畜, a minion or a
// creature other than the clock, and not under the coffee-cup immunity. design.md has one such immunity (the
// chain limit's, which cleanse also gives) and it "blocks control and
// slows", so both statuses that show it (SKImmune from 老闆的咖啡,
// SKChainImmune from the chain limit) refuse slows. Every slow, an
// ability's or an attack rider's, goes through here.
func (s *State) slowable(c *Core) bool {
	return s.minionOrHero(c) && !c.St.has(SKImmune) && !c.St.has(SKChainImmune)
}

// amount is effect e's size on c: its base and level steps, with its
// scale (15% of c's missing health, 40% of what c dealt the caster's team
// in the last 4 s up to Max). Pct alone on damage is a share of it
// (可以再跳一點嗎's half to the others).
func (s *State) amount(ctx *castCtx, e kit.Effect, c *Core) float64 {
	v := e.Base + e.Lvl*float64(ctx.lvl-1)
	switch e.Scale {
	case kit.ScaleMissingHP:
		if c != nil {
			v += e.Pct * (c.MaxHP - c.HP)
		}
	case kit.ScaleDealtToTeam:
		if o := s.heroOfCore(c); o != nil {
			v += min(e.Pct*o.dealt(), e.Max)
		}
	case kit.ScaleDistance:
		if r := kit.Get(ctx.h.Char).Ab[ctx.slot].Range; r > 0 {
			v += (e.Max - e.Base) * min(max(ctx.dist/r, 0), 1)
		}
	case kit.ScaleNone:
		if e.Op == kit.OpDamage && e.Pct > 0 {
			v *= e.Pct
		}
	}
	return v
}

// heroOfCore is the 社畜 whose Core c is, or nil.
func (s *State) heroOfCore(c *Core) *Hero {
	if c == nil {
		return nil
	}
	return s.heroOf(c.ID)
}

// dealt is what h dealt enemy 社畜 in the last 4 s (帳目不符's record),
// counted before shields and reductions.
func (h *Hero) dealt() float64 {
	sum := 0.0
	for _, v := range h.DealtQ {
		sum += float64(v)
	}
	return sum
}

// abilityDamage queues the damage of effect e on id as a hit of step 10,
// grown by the caster's damage-dealt modifiers and the context's factor
// (爆紅's falloff); a zone's tick is damage over time to 甩鍋 (design.md:
// it throws direct hits only).
func (s *State) abilityDamage(ctx *castCtx, e kit.Effect, id UnitID) {
	h := ctx.h
	v := s.amount(ctx, e, s.coreOf(id)) * h.St.factor(SKDmgDealt, SKDmgDealt)
	if ctx.mul > 0 {
		v *= ctx.mul
	}
	kind := HitAbility
	if ctx.tick {
		kind = HitDoT
	}
	s.queueHit(Hit{From: h.ID, Seat: h.Seat, Team: h.Team, To: id, Dmg: v, Kind: kind})
}

// heal gives c up to amount of health from h, at most to its most: the
// health really restored counts as h's healing and an EvHeal.
func (s *State) heal(h *Hero, c *Core, amount float64) {
	to := min(c.MaxHP, c.HP+amount)
	got := to - c.HP
	if got <= 0 {
		return
	}
	c.HP = to // never c.HP += got: the float sum can land a hair above MaxHP
	if c.Kind == UnitHero {
		h.Stats.Healing += got
	}
	x, y := pxOf(c.Body.Pos())
	s.emit(Event{K: EvHeal, A: h.ID, B: c.ID, X: x, Y: y, N: int16(math.Round(got))})
}

// helped keeps the assist records of an effect that landed (design.md
// "Levels": damaged or controlled the victim, or healed, shielded or
// buffed the killer, in the last 5 s): anything on an enemy 社畜 counts
// as touching it; a heal, shield or buff on another allied 社畜 as
// helping it.
func (s *State) helped(ctx *castCtx, e kit.Effect, c *Core) {
	v := s.heroOf(c.ID)
	h := ctx.h
	if v == nil || v == h {
		return
	}
	until := s.Clock + Ticks(AssistTime)
	switch {
	case v.Team != h.Team:
		v.Touched[h.Seat] = until
	case e.Class == kit.ClassBuff || e.Class == kit.ClassShield || e.Op == kit.OpHeal || e.Op == kit.OpHealFull:
		v.Helped[h.Seat] = until
	}
}

// flag puts h's 列管 flag on c (one flag at a time: an older one ends).
func (s *State) flag(h *Hero, c *Core, e kit.Effect) {
	if c.Kind != UnitHero {
		return
	}
	s.unflag(h)
	h.Flag.On, h.Flag.Left = c.ID, max(1, Ticks(e.Dur))
}

// unflag ends h's flag (突擊檢查 uses it up; it also ends when the
// flagged 社畜 dies or goes 去開會).
func (s *State) unflag(h *Hero) { h.Flag.On, h.Flag.Left = 0, 0 }

// cooldownOp is one of the cooldown ops on a 社畜 (改需求 and 死線提前):
// add Value to every ability on cooldown, start every ready one at Value,
// or cut slot Slot's by Pct. A locked ability 3 ignores them all
// (design.md "Control rules"), and slot skip (the caster's own ability
// being cast, or −1) is left as it is.
func cooldownOp(v *Hero, e kit.Effect, skip int8) {
	for k := range v.CD {
		if k == 2 && v.Level < 3 || int8(k) == skip {
			continue
		}
		switch e.Op {
		case kit.OpCDAdd:
			if v.CD[k] > 0 {
				v.CD[k] += Ticks(e.Value)
			}
		case kit.OpCDSet:
			if v.CD[k] == 0 {
				v.CD[k] = Ticks(e.Value)
			}
		case kit.OpCDCutPct:
			if k == int(e.Slot) {
				v.CD[k] -= int32(math.Round(float64(v.CD[k]) * e.Pct))
			}
		}
	}
}
