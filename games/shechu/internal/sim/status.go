package sim

// Statuses on units (architecture 4.6). M2 has the two that normal attacks
// put on: a slow (專案經理's third note in a row) and damage over time
// (工程師's fourth bug). The control rules, shields and buffs join with the
// interpreter in M3; they use the same fixed array, so ticking stays free
// of allocation.

// add puts st on the unit. One from the same source and of the same kind
// is replaced (refreshed), never stacked; a full array drops the new one.
func (ss *Statuses) add(st Status) {
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == st.Kind && a.Src == st.Src {
			*a = st
			return
		}
	}
	if int(ss.N) < len(ss.A) {
		ss.A[ss.N] = st
		ss.N++
	}
}

// has is whether a status of kind k is on.
func (ss *Statuses) has(k SK) bool {
	for i := range int(ss.N) {
		if ss.A[i].Kind == k {
			return true
		}
	}
	return false
}

// strongest is the largest Mag of the statuses of kind k (0 if none): the
// strongest slow wins, slows do not add.
func (ss *Statuses) strongest(k SK) float64 {
	m := 0.0
	for i := range int(ss.N) {
		if a := &ss.A[i]; a.Kind == k {
			m = max(m, a.Mag)
		}
	}
	return m
}

// clear takes every status off (death, a meeting).
func (ss *Statuses) clear() { *ss = Statuses{} }

// tick counts every status down one tick, calls dot for each damage over
// time due this tick (its source and damage), and drops the ones that ran
// out, keeping the others in order.
func (ss *Statuses) tick(dot func(src UnitID, dmg float64)) {
	n := 0
	for i := range int(ss.N) {
		a := ss.A[i]
		if a.Kind == SKDoT {
			if a.Aux--; a.Aux <= 0 {
				dot(a.Src, a.Mag)
				a.Aux = float64(Ticks(DoTEvery))
			}
		}
		if a.Left--; a.Left > 0 {
			ss.A[n] = a
			n++
		}
	}
	for i := n; i < int(ss.N); i++ {
		ss.A[i] = Status{}
	}
	ss.N = uint8(n)
}

// statusTicks is step 3 of a fight tick (4.3) for statuses: every 社畜 in
// play and every minion counts its statuses down, and the damage over time
// due is queued as hits from its source.
func (s *State) statusTicks() {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if h.inPlay() {
			s.tickUnit(&h.Core)
		}
	}
	for i := range s.Minions {
		s.tickUnit(&s.Minions[i].Core)
	}
}

// tickUnit ticks one unit's statuses.
func (s *State) tickUnit(c *Core) {
	if c.St.N == 0 {
		return
	}
	to := c.ID
	c.St.tick(func(src UnitID, dmg float64) {
		s.queueHit(Hit{From: src, Seat: s.seatOf(src), Team: enemy(c.Team), To: to, Dmg: dmg, Kind: HitDoT})
	})
}
