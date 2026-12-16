package view

// MiniModel is what the minimap draws over its static picture (map.md
// section 10): a dot per unit and the camera's ground trapezoid. The
// buildings come from Frame.Bldg (filled, hollow while locked, an X when
// fallen, the hit ring on your own), so they are not repeated here.
type MiniModel struct {
	Dots  []MiniDot
	Frust [4][2]float64 // map px, the ground the camera sees
	// Camps is each camp by state (M5, camps.go): a green dot while up, a
	// ring while it is fought, nothing while it waits to come back. The
	// creatures' own dots are not drawn: the camp's dot stands for them.
	Camps [8]CampShow
}

// MiniDot is one unit on the minimap. Kind is the unit's world.BodyKind:
// 社畜 are 3x3 outlined dots, minions single pixels, creatures green 2x2.
type MiniDot struct {
	X, Y float64 // map px
	Team uint8   // world.Team
	Kind uint8   // world.BodyKind
	Mine bool    // your own 社畜: a blinking 4x4 dot with a white outline
}
