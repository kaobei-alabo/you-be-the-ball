package view

// Alert is one line of the alert strip or an edge arrow (M2, M5).
type Alert struct {
	Kind  uint8
	Text  string
	X, Y  float64 // the thing the arrow points at, map px
	Alpha float32
}
