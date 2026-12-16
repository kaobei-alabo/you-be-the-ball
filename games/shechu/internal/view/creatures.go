package view

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// How the camps' creatures are drawn from their records (M5). A creature
// record says where it stands, whether its camp fights (UnitAwake),
// whether it is out of play after a reset (Fade) and what it is doing
// (Act: idle, walk, attack, the copier's jam, the clock's telegraph). The
// look follows from that alone, so a guest that skipped pictures draws
// the same creature as the host: the clip of a state is a function of the
// newest picture's record and of when that state was first seen.
//
// Looks: idle, the idle clip; awake, the walk clip (the copier, the
// whiteboard and the clock never walk, so it reads as a restless rock);
// attacking, the attack clip from the swing; the copier jammed, its lid
// held up where the strike leaves it; the clock's telegraph, a fast
// shake; defeated, the die clip where it fell, as a corpse.
//
// A reset fades the moving creatures (the mugs and the notes) out while
// they are out of play and in again once they are back on their spots.
// The three that stand still are never faded: the host keeps their solid
// box on through a reset, and what is drawn solid must be what blocks. For
// the same reason a defeated copier, whiteboard or clock, whose box goes
// off the moment it falls, leaves no body: it goes with its box, and the
// effects play its fall flat on the ground (recFixedFall).

// The creature looks' numbers.
const (
	// JamPoseSecs is where in its attack clip a jammed copier is held:
	// the lid thrown up (models: the strike is held from 0.55 to 0.7 of
	// the 0.5 s clip).
	JamPoseSecs = 0.3
	// RingShake is how much faster than its walk the clock rocks while it
	// telegraphs its ring; AwakeRock how much faster an awake creature
	// rocks than it would walk.
	RingShake = 4.0
	AwakeRock = 1.5
	// CampFadeSecs is how long a reset creature is out of play (the
	// rules' number): a mug or a note fades out over it.
	CampFadeSecs = rules.CampFadeSecs
)

// Awake is whether u is a camp creature whose camp is fighting (its
// record's UnitAwake), for scene3d's ring and the HUD's bars.
func (u *Unit) Awake() bool {
	return u.Kind >= world.KindCopier && u.Status&uint32(rules.UnitAwake) != 0
}

// isCreatureKind is whether k is one of the camps' creatures.
func isCreatureKind(k world.BodyKind) bool { return k >= world.KindCopier }

// carryCreature carries a creature's (or a minion's) fade from the picture before (o, nil
// when it is new): when its fade began and when it came back from one.
func carryCreature(u, o *snap, tick int64) {
	u.fadeAt, u.backAt = tick, -1
	if o == nil {
		return
	}
	switch {
	case u.fade && o.fade:
		u.fadeAt = o.fadeAt
	case !u.fade && o.fade:
		u.backAt = tick
	case !u.fade:
		u.backAt = o.backAt
	}
}

// creatureAlpha is how faded creature u is at render clock r: a moving
// one out of play fades out over CampFadeSecs, and fades in over FadeIn
// once back; one that stands still never fades (see above).
func creatureAlpha(u snap, r float64) float32 {
	if world.FixedKind(u.kind) {
		return 1
	}
	if u.fade {
		age := max(r-float64(u.fadeAt), 0) / tps
		return float32(min(max(1-age/CampFadeSecs, 0), 1))
	}
	if u.backAt >= 0 {
		return float32(min(max((r-float64(u.backAt))/(FadeIn.Seconds()*tps), 0), 1))
	}
	return 1
}

// creatureClip is the clip creature u plays at render clock r when it is
// neither down nor in a swing (clipOf handles those): jammed, ringing,
// awake or idle, as above.
func creatureClip(r float64, u snap, moving bool) (clip string, t, speed float32) {
	switch {
	case u.act == rules.AnimJam:
		return clipAttack, JamPoseSecs, 1
	case u.act == rules.AnimRing:
		return clipWalk, float32(r / tps), RingShake
	case moving:
		return clipWalk, float32(r / tps), 1
	case u.status&uint32(rules.UnitAwake) != 0:
		return clipWalk, float32(r / tps), AwakeRock
	}
	return clipIdle, float32(r / tps), 1
}

// creatureYaw is the way a creature faces: the way it moves, else south,
// toward the camera (its record has no facing; the three that stand still
// always face the camera, so scene3d's stretch across their box is along
// the map's axes).
func creatureYaw(from, to world.Pt, moving bool) float32 {
	if !moving {
		return SouthYaw
	}
	return float32(math.Atan2(-float64(to.Y-from.Y), float64(to.X-from.X)))
}

// SouthYaw is a Unit's Yaw facing south, toward the camera (0 east,
// counter-clockwise as seen from above with y south).
const SouthYaw = 3 * math.Pi / 2

// corpseLife is how many ticks a corpse lies, and over how many of its
// last it fades (the copier, whiteboard and clock leave none: bury).
func corpseLife(world.BodyKind) (life, fade float64) {
	return math.Ceil(CorpseSecs * tps), CorpseFade * tps
}
