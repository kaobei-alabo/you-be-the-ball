package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The control rules (design.md "Control rules", architecture 4.6), kept
// exactly:
//   - control (stun, root, silence, taunt, seize) of a kind the unit is
//     already under does not add: the longer remaining time wins;
//   - a control landing within ChainGap (2 s) after the unit's last control
//     ended lasts half as long;
//   - ChainMax (3 s) of control inside ChainWindow (6 s) makes the unit
//     immune to control and slows for ChainImmune (1.5 s), shown as
//     SKChainImmune (the coffee-cup immunity: it blocks slows too, see
//     slowable);
//   - the coffee immunity (SKImmune) blocks control and slows, never
//     displacement;
//   - stun overrides taunt (a stunned unit does nothing at all).
// What each control stops is read where the unit acts: cast.go (stun,
// silence, taunt and, for movers, root), attack.go (stun, seize; taunt
// picks the target), move.go and forced.go (stun and root stop walking,
// a stun ends the unit's own dash).

// isControl is whether k is a kind of control the chain limit counts.
func isControl(k SK) bool {
	return k == SKStun || k == SKRoot || k == SKSilence || k == SKTaunt || k == SKSeize
}

// controlled is whether the unit is under any control now.
func (ss *Statuses) controlled() bool {
	for i := range int(ss.N) {
		if isControl(ss.A[i].Kind) {
			return true
		}
	}
	return false
}

// control puts control st on unit c now, by the rules above, and reports
// whether it landed (an immune unit takes none).
func (s *State) control(c *Core, st Status) bool {
	ss := &c.St
	if ss.has(SKChainImmune) || ss.has(SKImmune) || c.BK == world.KindClock && c.Kind == UnitCreature {
		return false // control does nothing to the punch clock (map.md section 6)
	}
	was := ss.controlled()
	// A control that began this very tick does not count as "already
	// under control": two controls landing on one tick are halved alike
	// by the chain gap whichever seat's lands first.
	if (!was || ss.openSince() == s.Clock) && ss.ccEnd > 0 && s.Clock-ss.ccEnd <= Ticks(ChainGap) {
		st.Left = max(1, int32(float64(st.Left)*ChainCut))
	}
	if i := ss.find(st.Kind); i >= 0 {
		if ss.A[i].Left >= st.Left {
			return true // the longer one already holds
		}
		ss.A[i] = st
	} else {
		if int(ss.N) >= len(ss.A) {
			return false
		}
		ss.A[ss.N] = st
		ss.N++
	}
	if !was {
		ss.ccLog[ss.ccAt] = [2]int32{s.Clock, -1}
		ss.ccAt = (ss.ccAt + 1) % uint8(len(ss.ccLog))
	}
	return true
}

// openSince is the clock when the unit's open span of control began, or
// −1 if it is under none.
func (ss *Statuses) openSince() int32 {
	for _, span := range ss.ccLog {
		if span[1] == -1 {
			return span[0]
		}
	}
	return -1
}

// controlEnded closes the unit's open span of control once no control is
// left on it (a control ran out, was cleansed, or its taunter left).
func (s *State) controlEnded(c *Core) {
	ss := &c.St
	if ss.controlled() {
		return
	}
	ss.ccEnd = s.Clock
	for i := range ss.ccLog {
		if ss.ccLog[i][1] == -1 {
			ss.ccLog[i][1] = s.Clock
		}
	}
}

// chainCheck gives the unit the chain immunity once it has been under
// control ChainMax of the last ChainWindow; the record then starts over,
// so the next immunity needs another 3 s.
func (s *State) chainCheck(c *Core) {
	ss := &c.St
	if !ss.controlled() || ss.has(SKChainImmune) {
		return
	}
	from := s.Clock - Ticks(ChainWindow)
	var total int32
	for _, span := range ss.ccLog {
		a, b := span[0], span[1]
		if a == 0 && b == 0 {
			continue
		}
		if b == -1 {
			b = s.Clock
		}
		total += max(0, b-max(a, from))
	}
	if total < Ticks(ChainMax) {
		return
	}
	ss.ccLog = [8][2]int32{}
	ss.ccAt = 0
	ss.add(Status{Kind: SKChainImmune, Left: Ticks(ChainImmune)})
	if ss.controlled() {
		ss.ccLog[0] = [2]int32{s.Clock, -1}
		ss.ccAt = 1
	}
}

// cleanse takes every control and slow off the unit (老闆的咖啡): a control
// cut short counts as ended now, and the time it ran still counts toward
// the 3 s in 6 s.
func (s *State) cleanse(c *Core) {
	ss := &c.St
	had := false
	for i := 0; i < int(ss.N); {
		if k := ss.A[i].Kind; isControl(k) || k == SKSlow || k == SKBurnout {
			had = had || isControl(k)
			ss.drop(i)
			continue
		}
		i++
	}
	if had {
		s.controlEnded(c)
	}
}

// strip takes off the unit's shields and the timed buffs that came from
// abilities 1 and 2 (法務's 假扣押); never ability 3's, never zones,
// auras, marks, flags or immunity (design.md "Control rules").
func (s *State) strip(c *Core) {
	ss := &c.St
	for i := 0; i < int(ss.N); {
		a := &ss.A[i]
		if (a.Kind == SKShield || a.Class == kit.ClassBuff) && a.Abil <= 1 && a.Kind != SKImmune && a.Kind != SKChainImmune {
			ss.drop(i)
			continue
		}
		i++
	}
}

// stunned, rooted and the like are what the rules ask of a unit before it
// acts.
func (ss *Statuses) stunned() bool  { return ss.has(SKStun) }
func (ss *Statuses) rooted() bool   { return ss.has(SKRoot) }
func (ss *Statuses) silenced() bool { return ss.has(SKSilence) }
func (ss *Statuses) seized() bool   { return ss.has(SKSeize) }

// taunter is the unit taunting this one, or 0. A stun overrides it.
func (ss *Statuses) taunter() UnitID {
	if i := ss.find(SKTaunt); i >= 0 && !ss.stunned() {
		return ss.A[i].Src
	}
	return 0
}
