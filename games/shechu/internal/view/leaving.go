package view

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// Minions on their way out of their 總公司 (map.md section 5): the rules
// send them with the record's Fade bit (rules.UnitRec.Leaving) while
// nothing can touch them. Such a minion is drawn as a steady ghost, below
// the alpha a team ring needs (scene3d.RingMinAlpha), for the whole time
// the bit is set, and goes solid quickly on the picture the bit clears.
// So what a player sees changes on the very tick the minion can be hit:
// a ringless ghost cannot be, a solid minion with its ring can. (A fade
// over the whole walk looked solid long before it could be hit.) The bit
// alone decides; a guest needs nothing but the picture.
const (
	// LeaveAlpha is how solid a minion is drawn while it is on its way out.
	LeaveAlpha = 0.45
	// LeaveSolidSecs is how long it takes to go solid once it is in play.
	LeaveSolidSecs = 0.2
)

// isMinionKind is whether k is a 派遣人員 or 工讀生.
func isMinionKind(k world.BodyKind) bool { return k == world.KindDispatch || k == world.KindTemp }

// leaving is whether snap u is a minion on its way out.
func leaving(u snap) bool { return u.fade && isMinionKind(u.kind) }

// leaveAlpha is how solid minion u is drawn at render clock r: LeaveAlpha
// while it is on its way out, rising to whole over LeaveSolidSecs from the
// picture it was first seen ordinary in (u.backAt, carried as a
// creature's), and whole otherwise.
func leaveAlpha(u snap, r float64) float32 {
	switch {
	case !isMinionKind(u.kind):
		return 1
	case u.fade:
		return LeaveAlpha
	case u.backAt >= 0:
		k := min(max((r-float64(u.backAt))/(LeaveSolidSecs*tps), 0), 1)
		return float32(LeaveAlpha + (1-LeaveAlpha)*k)
	}
	return 1
}
