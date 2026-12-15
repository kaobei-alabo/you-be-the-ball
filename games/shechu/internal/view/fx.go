package view

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// The effects a Frame carries. Their fields grow with the milestones that
// draw them (M2 shots and numbers, M3 zones and stamps).

// Shot is a shot in flight, homing on its target's drawn point.
type Shot struct {
	Kind    uint8      // the event's sim ShotKind: ShotFromHero, ShotFromBldg or ShotFromMinion
	Team    world.Team // the shooter's
	Char    int8       // the shooting 社畜, or -1
	X, Y, H float64    // where it is now: map px, units above the ground
	TX, TY  float64    // where it is going (the target's drawn point)
	Apex    float64    // the top of its arc, units
	T       float32    // seconds since it left, for a tumble
}

// The values of Shot.Kind (sim's ShotKind, which view may not import).
const (
	ShotFromHero uint8 = iota
	ShotFromBldg
	ShotFromMinion
)

// Zone is a lasting area drawn on the ground.
type Zone struct {
	Kind  uint8
	X, Y  float64
	R     float64
	Team  uint8
	Alpha float32
}

// Outline is a dashed range outline.
type Outline struct {
	X, Y, R float64
}

// Stamp is a 2D text or icon effect drawn at a projected point (「退」,
// 「查」, 「嗶！」, stun stars …).
type Stamp struct {
	Text    string
	X, Y, H float64
	Alpha   float32
}

// Number is a damage or heal number.
type Number struct {
	N       int32
	X, Y, H float64
	Heal    bool
	Alpha   float32
}
