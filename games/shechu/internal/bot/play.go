package bot

import (
	"math"
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// seat is one computer player: what it knows of itself, its lane, and
// the little it remembers from tick to tick (whether it is going home to
// heal, when it next looks at its abilities, the keys it held, whether it
// is stuck).
type seat struct {
	id    game.SeatID
	team  world.Team
	str   Strength
	rng   *rand.Rand
	known bool // its 社畜 has been seen in the fight
	char  kit.CharID
	tr    [3]trait
	reach float64
	melee bool
	speed float64 // px/s, the kit's

	lane, pending int  // its lane (-1 none yet), and one it is to move to (-1 none)
	home          bool // walking home to heal
	lowFor        int  // ticks it has been under limboHP
	think         int  // ticks until it next decides where to walk
	lastDir       int  // the way it decided on last
	look          int  // ticks to its next look at the abilities
	prev          rules.Input
	off           float64 // its place across the lane, px right of travel
	stuck         stuck
	// steady: the last way was chosen on the lane street, where holding it
	// for the strength's Think period is only a slower reaction. Off the
	// street (a flow field round the base) the way turns from cell to cell,
	// and a way held for Think would overshoot a turn and walk back and
	// forth across it, so there the seat decides every tick.
	steady bool
	// helping: it answers its team's call to come to a person (help.go);
	// near is where on its lane that person stands, nearOK whether they do.
	helping bool
	near    float64
	nearOK  bool
	// standIn: it plays a person's seat while they are away (standin.go),
	// not a seat the room gave the computer.
	standIn bool
	// flow: it is following a flow field to its lane's gate, and keeps to
	// it until well on the street (flowLeave), so the field and the lane
	// steering never hand it back and forth at the street's edge.
	flow bool
}

// seatSalt seeds a seat's generator apart from the match's.
const seatSalt = 0x73656174 // "seat"

func newSeat(id game.SeatID, t world.Team, str Strength, seed uint64) *seat {
	b := &seat{id: id, team: t, str: str, rng: rand.New(rand.NewPCG(seed, seatSalt+uint64(id))), lane: -1, pending: -1}
	b.off = float64(int(id)%3-1) * offStep // teammates on one lane do not stand on one spot
	return b
}

// reset forgets the fight's memory (outside the fight).
func (b *seat) reset() {
	b.home, b.look, b.stuck, b.lowFor, b.think, b.steady, b.flow = false, 0, stuck{}, 0, 0, false, false
}

// want is the lane the seat is on or is moving to.
func (b *seat) want() int {
	if b.pending >= 0 {
		return b.pending
	}
	return b.lane
}

// setLane is the plan's lane for the seat: at once the first time, else
// once it is near its base.
func (b *seat) setLane(l int) {
	switch {
	case b.lane < 0:
		b.lane = l
	case l != b.lane:
		b.pending = l
	default:
		b.pending = -1
	}
}

// meet sets what the seat knows of its own 社畜, the first time it is seen.
func (b *seat) meet(c kit.CharID) {
	b.known, b.char, b.tr = true, c, traitsOf(c)
	ch := kit.Get(c)
	b.reach, b.melee, b.speed = ch.Atk.Reach, ch.Melee, ch.Speed
}

// next is the seat's keys this tick of the fight.
func (b *seat) next(c *Crew) rules.Input {
	s := &c.sight
	me := &s.heroes[b.id]
	if !me.in {
		b.home, b.stuck, b.think, b.flow = false, stuck{}, 0, false
		b.takePending()
		return rules.Input{}
	}
	if b.lane < 0 {
		return rules.Input{} // no lane yet: everything below walks one; the plan gives it within a second
	}
	if !b.known || b.char != me.char {
		b.meet(me.char)
	}
	if b.canSwitch(s) {
		b.takePending()
	}
	b.nearOK = false
	if b.helping && b.pending < 0 {
		b.near, b.nearOK = c.nearPerson(b)
	}
	sit := b.see(s, me)
	b.goHomeOrNot(me, &sit)
	d := b.lastDir
	if b.think--; b.think <= 0 || !b.steady {
		b.steady = false
		d, b.think = b.move(s, me, &sit), b.str.Think
	}
	d = b.unstick(me, d, sit.fight)
	b.lastDir = d
	in := withDir(rules.Input{Attack: b.attack(s, me, &sit)}, d)
	if k := b.cast(s, me, &sit); k >= 0 {
		in = press(in, k)
	}
	return in
}

// goHomeOrNot decides whether the seat walks home to heal: when low
// (unless it is winning the fight it is in), when hurt and losing a
// fight, or when it has been half hurt for a while with no foe near (it
// would only stand about at half health, unable to go into a building's
// range); and back out once healed.
func (b *seat) goHomeOrNot(me *heroSeen, sit *situation) {
	if me.share < limboHP {
		b.lowFor++
	} else {
		b.lowFor = 0
	}
	switch {
	case me.share < b.str.HomeAt && !(sit.fight && sit.winning),
		me.share < b.str.HomeAt+homeHurt && sit.danger,
		b.lowFor > limboTicks && !sit.fight:
		b.home = true
	case b.home && me.share >= b.str.HealedAt:
		b.home = false
	}
}

// canSwitch is whether the seat can change lane now without crossing the
// map for it: dead, near its base, or in the first minute.
func (b *seat) canSwitch(s *sight) bool {
	me := &s.heroes[b.id]
	return !me.in || world.DistPx(me.at, world.Get().Respawn[b.team]) < switchNear || s.clock < switchUntil
}

// takePending moves the seat to the lane the plan gave it.
func (b *seat) takePending() {
	if b.pending >= 0 {
		b.lane, b.pending = b.pending, -1
	}
}

// move is the way the seat walks this tick (-1: it stands).
func (b *seat) move(s *sight, me *heroSeen, sit *situation) int {
	l := b.lane
	prog := b.progress(me)
	switch {
	case b.home, b.helping && b.pending >= 0 && !sit.fight: // called to a person's lane: by way of its base
		return b.goHome(me)
	case sit.danger:
		return b.laneTo(me, l, max(gateProg, prog-backOff))
	case sit.exposed >= 0:
		return b.laneTo(me, l, b.outOfRange(sit.exposed, sit.anchor, prog))
	case sit.chase:
		return b.fightMove(me, sit)
	case sit.siege >= 0:
		return b.siegeMove(me, sit.siege)
	}
	return b.laneTo(me, l, sit.anchor)
}

// progress is how far the seat is along its own lane from its own end.
func (b *seat) progress(me *heroSeen) float64 {
	d, _ := world.Get().Lanes[b.lane].Project(me.at)
	return progOf(b.team, b.lane, d)
}

// laneTo is the way toward progress target on lane l: along the lane
// line when on the lane street, by the flow field from near the base, and
// straight back to the lane (sliding along walls) from anywhere else.
func (b *seat) laneTo(me *heroSeen, l int, target float64) int {
	w := world.Get()
	ln := &w.Lanes[l]
	d, dist := lineDist(ln, me.at)
	target = max(0, min(target, ln.Len))
	b.flow = b.flow && dist > flowLeave
	if b.flow || dist > world.LaneHalfW-streetEdge {
		if world.DistPx(me.at, w.Respawn[b.team]) < flowNear {
			f := theFields()
			if dir := f.flowDir(f.gate[b.team][l], me.at); dir >= 0 {
				b.flow = true
				return dir
			}
		}
		b.flow = false
		if dist > world.LaneHalfW-streetEdge {
			return steer(me.at, ln.Offset(d, 0))
		}
	}
	b.steady = true
	prog := progOf(b.team, l, d)
	if math.Abs(target-prog) <= laneNear {
		return -1
	}
	gp := prog + max(-laneAhead, min(target-prog, laneAhead))
	gd := dOf(b.team, l, gp)
	lim := ln.SteerOff(gd, world.FootOf(world.KindHero)) * offShare
	return steer(me.at, ln.Offset(gd, max(-lim, min(b.off, lim))))
}

// goHome is the way home to heal: back along the lane it is on to the
// gate, then by the flow field; it stands once in the 總公司's heal ring.
func (b *seat) goHome(me *heroSeen) int {
	w := world.Get()
	if world.DistToBoxPx(me.at, w.Buildings[world.HQ(b.team)].Box) <= homeHealR {
		return -1
	}
	if me.lane >= 0 && progOf(b.team, int(me.lane), me.d) > gateProg+gateSlack {
		return b.laneTo(me, int(me.lane), gateProg)
	}
	f := theFields()
	if dir := f.flowDir(f.home[b.team], me.at); dir >= 0 {
		return dir
	}
	return steer(me.at, w.Respawn[b.team])
}

// stuck is the memory that gets a seat unstuck: where it stood when it
// last got stuckSpan from where it was before, how long it has wanted to
// walk since, and a sideways step.
type stuck struct {
	at       world.Pt
	n, nudge int
	way      int
}

// unstick is d, unless the seat has wanted to walk for stuckTicks outside
// a fight without getting stuckSpan from where it stood (caught on a
// corner, on a unit it cannot see past, or walking back and forth over a
// few px): then a step to one side of its way for nudgeTicks. The span is
// measured from a fixed point, not from the last step, so a seat that
// moves a little every step but goes nowhere is caught too.
func (b *seat) unstick(me *heroSeen, d int, fight bool) int {
	st := &b.stuck
	if st.nudge > 0 {
		st.nudge--
		return st.way
	}
	held := me.flags&(rules.HeroForced|rules.HeroCasting) != 0 || me.status&(rules.StatusStun|rules.StatusRoot|rules.StatusTaunt) != 0
	if d < 0 || held || fight || world.DistPx(me.at, st.at) > stuckSpan {
		st.at, st.n = me.at, 0
		return d
	}
	if st.n++; st.n < stuckTicks {
		return d
	}
	st.at, st.n, st.nudge = me.at, 0, nudgeTicks
	st.way = (d + 2 + 4*b.rng.IntN(2)) % 8
	return st.way
}

// dirs are the arrows of each way, 0 east counter-clockwise (2 is up).
var dirs = [8]rules.Input{
	{Right: true}, {Up: true, Right: true}, {Up: true}, {Up: true, Left: true},
	{Left: true}, {Down: true, Left: true}, {Down: true}, {Down: true, Right: true},
}

// withDir is in with the arrows of way d (none for -1).
func withDir(in rules.Input, d int) rules.Input {
	if d >= 0 && d < 8 {
		a := dirs[d]
		in.Up, in.Down, in.Left, in.Right = a.Up, a.Down, a.Left, a.Right
	}
	return in
}

// press is in with ability key k held.
func press(in rules.Input, k int) rules.Input {
	switch k {
	case 0:
		in.Ab1 = true
	case 1:
		in.Ab2 = true
	case 2:
		in.Ab3 = true
	}
	return in
}
