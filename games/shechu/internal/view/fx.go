package view

// The effects a Frame carries. Their fields grow with the milestones that
// draw them (M2 shots and numbers, M3 zones and stamps); M1 draws none.

// Shot is a shot in flight, homing on its target's drawn point.
type Shot struct {
	Kind    uint8
	X, Y, H float64 // map px, units above the ground
	TX, TY  float64
	Apex    float64
}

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
