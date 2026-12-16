package view

import (
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// What the creatures look like in a fight (map.md section 6), so a player
// can read each one's attack: the copier's crumpled sheets and its 「卡紙」
// jam, the mugs' gossip and 「我就說吧」, the whiteboard's slam and its
// halving while its notes live, the punch clock's ring drawn ahead and the
// 「嗶！」 on everyone it hurts. They are recipes like the abilities', played
// through the same player (fxplay.go) and held to the same effect-mesh
// rule, so they cost no draw of their own.
//
// How the events are read (architecture 5.3): a creature's shot is an
// EvShot from its id (32..47, T rules.ShotCreature) with N its flight
// ticks; its blow an EvHit from its id (T rules.HitCreature); the clock's
// ring an EvRing from the clock at X/Y, T 0 its telegraph with N the
// ticks to the ring, T 1 the ring itself (its hits follow as EvHits from
// the clock). The copier's jam is its record's Act (rules.AnimJam).

// The creature unit ids (the rules' range).
const (
	firstCreatureID = rules.FirstCreatureID
	lastCreatureID  = rules.LastCreatureID
)

// clockTop is about how high the punch clock is drawn (units): its model
// (1.1) risen ClockRise times; its words go over it.
const clockTop = float32(1.1 * ClockRise)

// tell32 is the clock's telegraph as a recipe's seconds.
const tell32 = float32(ClockTellSecs)

// isCreature is whether unit id is a creature.
func isCreature(id uint16) bool { return id >= firstCreatureID && id <= lastCreatureID }

// The creatures' colours: none a team's (map.md: neutral things are green,
// white, grey and yellow).
var (
	colIdleFx = color.NRGBA{0xd4, 0xd8, 0xe0, 0xff}
	colJam    = color.NRGBA{0xff, 0xd8, 0x40, 0xff}
	// colJamLamp is the jammed copier's status light (map.md: a red light),
	// an orange red on the front of its case, never a team's red.
	colJamLamp = color.NRGBA{0xff, 0x6a, 0x1c, 0xff}
	colBeep    = color.NRGBA{0xff, 0xe8, 0x50, 0xff}
	colGossip  = color.NRGBA{0xf8, 0xe8, 0xc0, 0xff}
	colToldYou = color.NRGBA{0xff, 0xb8, 0x40, 0xff}
	colNotes   = color.NRGBA{0xc8, 0xf0, 0x7c, 0xff}
)

// The creatures' recipes: CastGo is played when the event comes (a blow,
// a shot landing, the ring going off), CastWind before the clock rings.
var (
	recCopierLand = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		{Mesh: MeshBurst, At: AtTarget, Col: fxPaper, Life: 0.3, Fade: 0.2, R0: 8, R1: 22},
		{Stamp: "沙沙", At: AtTarget, Col: fxPaper, Off: [2]float32{18, 0}, H: 2.3, Rise: 0.4, Life: 0.5, Fade: 0.25},
	}}}
	recNoteLand = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		{Mesh: MeshBurst, At: AtTarget, Col: fxNote, Life: 0.25, Fade: 0.15, R0: 6, R1: 16},
	}}}
	recMugHit = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		{Mesh: MeshBurst, At: AtTarget, Col: colGossip, Life: 0.25, Fade: 0.15, R0: 6, R1: 16},
		{Mesh: MeshBubble, At: AtCaster, H: 1.3, Rise: 0.5, Life: 0.45, R0: 0.8, R1: 1, Tilt: FaceCam},
		{Stamp: "嘰嘰喳喳", At: AtCaster, Col: colGossip, H: 1.9, Rise: 0.4, Life: 0.6, Fade: 0.25},
	}}}
	// recMugHitQuiet is a mug's blow while another mug of its camp has
	// just said 「嘰嘰喳喳」: three mugs biting together say it once.
	recMugHitQuiet = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		{Mesh: MeshBurst, At: AtTarget, Col: colGossip, Life: 0.25, Fade: 0.15, R0: 6, R1: 16},
	}}}
	recBoardHit = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		{Mesh: MeshBurst, At: AtTarget, Col: fxPaper, Life: 0.35, Fade: 0.2, R0: 12, R1: 38},
		{Mesh: MeshRingS, At: AtTarget, Col: fxPaper, Life: 0.4, Fade: 0.3, R0: 16, R1: 44},
		{Stamp: "啪！", At: AtCaster, Col: fxPaper, Big: true, H: 2.4, Rise: 0.3, Life: 0.6, Fade: 0.25}, // over its bar
	}}}
	recClockRing = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{
		CastWind: {
			{Mesh: MeshHazard, At: AtPoint, Life: tell32, R0: 30, R1: ClockRingPx, Grow: tell32, Alpha: 0.9},
			{Mesh: MeshGlow, At: AtPoint, Col: colBeep, Life: tell32, R0: 30, R1: ClockRingPx, Grow: tell32, Alpha: 0.5, Blink: 6},
			{Stamp: "整點打卡…", At: AtPoint, Col: colBeep, H: clockTop + 0.6, Life: tell32},
		},
		CastGo: {
			{Mesh: MeshBell, At: AtPoint, Col: colBeep, Life: 0.45, Fade: 0.3, R0: ClockRingPx, R1: ClockRingPx + 16},
			{Mesh: MeshGlow, At: AtPoint, Col: colBeep, Life: 0.35, Fade: 0.3, R0: ClockRingPx, R1: ClockRingPx, Alpha: 0.8},
			{Stamp: "嗶！", At: AtPoint, Col: colBeep, Big: true, H: clockTop + 0.6, Rise: 0.4, Life: 0.8, Fade: 0.3},
		},
	}}
	recClockHit = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		// Just over the victim's name label and to its side, never up on the
		// clock to its north (it read as the clock saying 嗶 twice).
		{Stamp: "嗶！", At: AtTarget, Col: colBeep, Off: [2]float32{34, 0}, H: 2.0, Rise: 0.3, Life: 0.7, Fade: 0.3},
	}}}
	// The fall of the three that stand still: they leave no body (their
	// box goes off at once, smooth.go's bury), so their end is drawn flat
	// on the ground where they stood, with a word that says it.
	recCopierFall = fallRecipe("報廢")
	recBoardFall  = fallRecipe("散會")
	recClockFall  = fallRecipe("下班")
	recToldYou    = FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		{Stamp: "我就說吧", At: AtCaster, Col: colToldYou, H: 2.0, Rise: 0.3, Life: 1.1, Fade: 0.35},
	}}}
)

// The looks that last while a creature is in a state, posed at the
// creature (t is seconds into the state, or the render clock's seconds
// for those with no start).
var (
	// lookIdle is the marker over a creature of an idle camp, by kind.
	lookIdle = map[world.BodyKind][]FxPart{
		world.KindCopier: {{Stamp: "待機中", At: AtCaster, Col: colIdleFx, H: 1.6, Bob: 0.04}},
		world.KindBoard:  {{Stamp: "開會中…", At: AtCaster, Col: colIdleFx, H: 1.8, Bob: 0.04}},
		world.KindClock:  {{Stamp: "zzz", At: AtCaster, Col: colIdleFx, H: clockTop + 0.3, Bob: 0.08}},
		world.KindMug: {
			{Mesh: MeshBubble, At: AtCaster, H: 1.15, Bob: 0.04, R0: 0.7, R1: 0.7, Tilt: FaceCam},
			{Stamp: "欸你知道嗎…", At: AtCaster, Col: colGossip, H: 1.5, Bob: 0.04},
		},
	}
	// lookJam is the copier jammed: a warning round it (the window to hit
	// it for free), its light blinking and the bubble.
	lookJam = []FxPart{
		{Mesh: MeshHazard, At: AtCaster, R0: 44, R1: 44, Alpha: 0.7},
		{Stamp: "●", At: AtCaster, Col: colJamLamp, Small: true, Off: [2]float32{14, 13}, H: 0.7, Blink: 4},
		{Stamp: "卡紙 請洽總務", At: AtCaster, Col: colJam, H: 2.2},
	}
	// lookNotes is the whiteboard taking half while its notes live: a
	// line from each note to it, a ring round it, the words over it.
	lookNotes     = []FxPart{{Mesh: MeshRingS, At: AtCaster, Col: colNotes, R0: 36, R1: 36, Alpha: 0.7}, {Stamp: "待辦未結 傷害減半", At: AtCaster, Col: colNotes, H: 2.6}}
	lookNoteLink  = FxPart{Mesh: MeshDash, At: AtLink, Col: colNotes, W: 6, Alpha: 0.55}
	campRecipes   = []*FxRecipe{&recCopierLand, &recNoteLand, &recMugHit, &recMugHitQuiet, &recBoardHit, &recClockRing, &recClockHit, &recToldYou, &recCopierFall, &recBoardFall, &recClockFall}
	creatureShots = map[world.BodyKind]MeshID{world.KindCopier: MeshBall, world.KindNote: MeshNote}
)

// campFlight is a creature's thrown piece in the air, homing on its
// target like a shot, for its flight ticks.
type campFlight struct {
	from, to uint16
	kind     world.BodyKind
	x0, y0   float64
	tx, ty   float64
	t0, n    float64 // render-clock ticks
	apex     float64
}

// campEvent plays a creature's event at render tick t and reports whether
// it was only the creature's (its shot and the clock's ring are drawn
// here, not as plain shots).
func (s *fxState) campEvent(e rules.Event, t float64, us []Unit) bool {
	a, b := uint16(e.A), uint16(e.B)
	switch e.K {
	case rules.EvShot:
		if !isCreature(a) {
			return false
		}
		s.fly(e, t, us)
		return true
	case rules.EvHit:
		if isCreature(b) {
			s.camps.hit(b, t)
		}
		if isCreature(a) {
			if rec := hitRecipe(s.kindOf(a, us)); rec != nil {
				if rec == &recMugHit && s.chattering(a, t) {
					rec = &recMugHitQuiet
				}
				s.start(rec, CastGo, e, t, us, nil)
			}
		}
	case rules.EvRing:
		s.ring(e, t, us)
		return true
	case rules.EvCamp:
		if e.T == rules.CampSleep || e.T == rules.CampCleared || e.T == rules.CampReset {
			if id := clockOf(int(e.N)); id != 0 {
				s.calmClock(id)
			}
		}
	case rules.EvDeath:
		s.dropFlightsAt(a)
		s.calmClock(a)
		if rec := fallOf(creatureKind(a)); isCreature(a) && rec != nil {
			s.start(rec, CastGo, e, t, us, nil)
		}
		if isCreature(a) && s.kindOf(a, us) == world.KindMug {
			s.toldYou(a, t, us)
		}
	}
	return false
}

// chattering is whether a mug of mug a's camp said 「嘰嘰喳喳」 within the
// last MugChatterSecs before render tick t.
func (s *fxState) chattering(a uint16, t float64) bool {
	c, _, ok := rules.CampOf(a)
	if !ok {
		return false
	}
	for i := range s.live {
		l := &s.live[i]
		if l.rec != &recMugHit || t-l.t0 >= MugChatterSecs*tps {
			continue
		}
		if k, _, ok := rules.CampOf(l.a); ok && k == c {
			return true
		}
	}
	return false
}

// fallRecipe is a solid creature's fall: a flat burst of dust and paper
// and a ring on the ground at its spot, and word over it.
func fallRecipe(word string) FxRecipe {
	return FxRecipe{Made: true, Stages: [NCastStages][]FxPart{CastGo: {
		{Mesh: MeshBurst, At: AtPoint, Col: colIdleFx, Life: 0.45, Fade: 0.3, R0: 12, R1: 34},
		{Mesh: MeshRingS, At: AtPoint, Col: fxPaper, Life: 0.5, Fade: 0.35, R0: 18, R1: 40},
		{Stamp: word, At: AtPoint, Col: fxPaper, Big: true, H: 1.6, Rise: 0.4, Life: 0.9, Fade: 0.35},
	}}}
}

// fallOf is the fall look of a creature of kind k, nil for those that
// leave a body.
func fallOf(k world.BodyKind) *FxRecipe {
	switch k {
	case world.KindCopier:
		return &recCopierFall
	case world.KindBoard:
		return &recBoardFall
	case world.KindClock:
		return &recClockFall
	}
	return nil
}

// creatureKind is creature id's kind from the map (its camp and member),
// for events that come after its record is gone.
func creatureKind(id uint16) world.BodyKind {
	if c, m, ok := rules.CampOf(id); ok {
		return world.Get().Camps[c].Members[m]
	}
	return world.KindHero
}

// hitRecipe is the look of a blow by a creature of kind k (the shots'
// look is their landing).
func hitRecipe(k world.BodyKind) *FxRecipe {
	switch k {
	case world.KindMug:
		return &recMugHit
	case world.KindBoard:
		return &recBoardHit
	case world.KindClock:
		return &recClockHit
	}
	return nil
}

// kindOf is creature id's kind, from the newest picture or as drawn.
func (s *fxState) kindOf(id uint16, us []Unit) world.BodyKind {
	if c := s.camps.creature(id); c != nil {
		return c.kind
	}
	if u := drawnUnit(us, id); u != nil {
		return u.Kind
	}
	return world.KindHero
}

// ring plays the clock's ring: its telegraph (T 0) shows the warning, the
// ring itself (T 1) the ring. The ring is never scheduled from the
// telegraph: a clock that falls asleep or is killed inside its 0.6 s
// warning never rings, and no screen may show a ring that did not happen
// (calmClock then takes the warning away).
func (s *fxState) ring(e rules.Event, t float64, us []Unit) {
	if e.T == ringTelegraph {
		s.start(&recClockRing, CastWind, e, t, us, nil)
		return
	}
	s.calmClock(uint16(e.A))
	s.start(&recClockRing, CastGo, e, t, us, nil)
}

// calmClock ends the warning of clock id, if one is showing: its ring
// came, or it fell asleep or was killed before it.
func (s *fxState) calmClock(id uint16) {
	n := 0
	for _, l := range s.live {
		if l.rec != &recClockRing || l.a != id || l.stage != CastWind {
			s.live[n] = l
			n++
		}
	}
	s.live = s.live[:n]
}

// clockOf is the clock of camp c (world.Camps order), or 0 if c is not a
// clock's camp.
func clockOf(c int) uint16 {
	for id := firstCreatureID; id <= lastCreatureID; id++ {
		if k, m, ok := rules.CampOf(id); ok && k == c && m == 0 && world.Get().Camps[c].Kind == world.CampClock {
			return id
		}
	}
	return 0
}

// ringTelegraph is Event.T of the clock's telegraph (T 1 is the ring).
const ringTelegraph = 0

// toldYou is the survivors of a broken mug's camp shouting 「我就說吧」.
func (s *fxState) toldYou(dead uint16, t float64, us []Unit) {
	c := s.camps.creature(dead)
	if c == nil {
		return
	}
	for i := range s.camps.n {
		o := &s.camps.seen[i]
		if o.id != dead && o.camp == c.camp && o.kind == world.KindMug {
			s.start(&recToldYou, CastGo, eventAt(o.id, 0, o.x, o.y), t, us, nil)
		}
	}
}

// eventAt is an event from unit a to b at (x, y), for a look the view
// plays without an event of its own.
func eventAt(a, b uint16, x, y float64) rules.Event {
	e := rules.Event{X: int16(x), Y: int16(y)}
	setID(&e.A, a)
	setID(&e.B, b)
	return e
}
