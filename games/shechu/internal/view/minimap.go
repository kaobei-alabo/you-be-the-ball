package view

// MiniModel is the minimap's dots and the camera's ground trapezoid (M2).
type MiniModel struct {
	Dots  []MiniDot
	Frust [4][2]float64 // map px
}

// MiniDot is one dot on the minimap.
type MiniDot struct {
	X, Y float64
	Team uint8
	Kind uint8
	Mine bool
}
