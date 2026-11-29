package courtgen

import "image/color"

// Ramp is a 3-tone material palette (pokesurvivor style): light, mid, dark,
// plus the 1 px outline that separates the material from its surroundings.
type Ramp struct {
	Light, Mid, Dark, Edge color.RGBA
}

// Colours returns every colour of the ramp.
func (r Ramp) Colours() []color.RGBA { return []color.RGBA{r.Light, r.Mid, r.Dark, r.Edge} }

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// Palettes. Exported so tests can assert on what lands where.
var (
	// Office floor: cool grey vinyl tiles; Edge is the grout.
	Floor      = Ramp{rgb(0xaeabbb), rgb(0xa29fb1), rgb(0x9794a8), rgb(0x84819a)}
	FloorSpeck = rgb(0x8a879e)

	// Back-wall skirting under the HUD.
	Wall = Ramp{rgb(0x7b7398), rgb(0x544d72), rgb(0x3a3452), rgb(0x221e33)}

	// Desk wood: top surface ramp, front face ramp.
	Wood     = Ramp{rgb(0xe8b478), rgb(0xd0945a), rgb(0xae7240), rgb(0x4a2a18)}
	WoodFace = Ramp{rgb(0xa8683a), rgb(0x8a522c), rgb(0x6a3b1f), rgb(0x4a2a18)}

	// Inner-court carpet: two tile tones (A, B), border band, tape line.
	CarpetA      = Ramp{rgb(0x5876ae), rgb(0x4a689f), rgb(0x425d90), rgb(0x2a3e6a)}
	CarpetB      = Ramp{rgb(0x5270a8), rgb(0x456298), rgb(0x3e5789), rgb(0x2a3e6a)}
	CarpetBorder = Ramp{rgb(0x3c5488), rgb(0x34497a), rgb(0x2c3f6c), rgb(0x1e2c50)}
	Tape         = Ramp{rgb(0xf4eed6), rgb(0xe2d9b8), rgb(0xb8ad88), rgb(0x1e2c50)}

	// The woven "M" (Magna).
	MarkM = Ramp{rgb(0x9fc2f0), rgb(0x86aade), rgb(0x6c8fc6), rgb(0x2a3e6a)}

	// Out-of-bounds hazard tape and door mat.
	HazardY = rgb(0xf2c230)
	HazardK = rgb(0x2a2433)
	Mat     = Ramp{rgb(0x6a6478), rgb(0x585266), rgb(0x48435a), rgb(0x2a2433)}

	// HUD / roster panels: pokesurvivor's navy UI boxes with a bevel.
	Panel = Ramp{rgb(0x3f63b4), rgb(0x1c2f66), rgb(0x142352), rgb(0x0b1838)}
)

// DeskColours is every colour only desks use (wood, top and face).
func DeskColours() []color.RGBA {
	return append(Wood.Colours()[:3], WoodFace.Colours()[:3]...)
}

// PanelColours is every colour the HUD and roster strips use.
func PanelColours() []color.RGBA { return Panel.Colours() }
