package courtgen

import "image/color"

// Ramp is a material palette: light, mid and dark tones plus the outline
// that separates the material from its surroundings.
type Ramp struct {
	Light, Mid, Dark, Edge color.RGBA
}

// Colours returns every colour of the ramp.
func (r Ramp) Colours() []color.RGBA { return []color.RGBA{r.Light, r.Mid, r.Dark, r.Edge} }

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// Palettes: soft, bright office colours in the spirit of Gather Town (cream
// floor, lavender and grey-blue carpets, light wood). Exported so tests can
// assert on what lands where.
var (
	// Office floor around the court: cream vinyl planks.
	Floor = Ramp{rgb(0xf7eedf), rgb(0xefe3cd), rgb(0xe5d6bc), rgb(0xd4c2a4)}

	// Back wall under the HUD.
	Wall = Ramp{rgb(0xeeebf5), rgb(0xcfcae2), rgb(0xa9a2c6), rgb(0x5d567a)}

	// Grey-blue checker carpet under the outfield desk pods.
	Pod = Ramp{rgb(0xb8bed3), rgb(0xabb1c8), rgb(0x9fa5bf), rgb(0x7c829f)}

	// Desk wood: top surface ramp, front face ramp (Edge is the outline).
	Wood     = Ramp{rgb(0xf4ddb3), rgb(0xe9ca9a), rgb(0xd7b17d), rgb(0x6e4f33)}
	WoodFace = Ramp{rgb(0xd2a777), rgb(0xbd9060), rgb(0xa2784c), rgb(0x6e4f33)}

	// Inner-court carpet: field, border band and cream trim line.
	Carpet       = Ramp{rgb(0xd6d2ec), rgb(0xc8c3e3), rgb(0xbab4d9), rgb(0x9a93c4)}
	CarpetBorder = Ramp{rgb(0xaaa3d3), rgb(0x958dc5), rgb(0x8279b3), rgb(0x5e5690)}
	Trim         = Ramp{rgb(0xf6f1e6), rgb(0xe8e0d0), rgb(0xd8cdb8), rgb(0x5e5690)}

	// The "M" (Magna) inlaid in the carpet, and its pinstripe.
	MarkM      = Ramp{rgb(0x9f98d6), rgb(0x8179c2), rgb(0x675fab), rgb(0x4a4389)}
	MarkStripe = rgb(0xe6e2f7)

	// Out-of-bounds hazard tape, entrance mat and door threshold.
	HazardY   = rgb(0xf5c842)
	HazardK   = rgb(0x3a3442)
	Mat       = Ramp{rgb(0x9089bc), rgb(0x716a9c), rgb(0x5d5788), rgb(0x3a3550)}
	Threshold = Ramp{rgb(0xe2e4ec), rgb(0xc4c7d3), rgb(0x9fa3b3), rgb(0x5f6272)}

	// HUD / roster panels: dark slate UI boxes with a bevel.
	Panel = Ramp{rgb(0x575b7a), rgb(0x2e3045), rgb(0x26283a), rgb(0x14151e)}

	// shadowTint is what soft shadows blend toward.
	shadowTint = rgb(0x3b3458)
)

// DeskColours is every colour only desks use (wood, top and face).
func DeskColours() []color.RGBA {
	return append(Wood.Colours()[:3], WoodFace.Colours()[:3]...)
}

// PanelColours is every colour the HUD and roster strips use.
func PanelColours() []color.RGBA { return Panel.Colours() }
