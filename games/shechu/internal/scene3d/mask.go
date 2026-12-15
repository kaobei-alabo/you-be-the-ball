package scene3d

import (
	"image/color"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// MaskMode is how the renderer colours what it draws: normally, or every
// solid and unit in its own ID colour with fog and lighting off, for the
// picture test TestTopDownNoUnitUnderASolid and cmd/shechu3d -mask.
type MaskMode uint8

const (
	MaskOff MaskMode = iota
	// MaskIDs hides the ground, decals, overheads and markers, draws every
	// solid in the colour of its Source and every unit in its own colour.
	MaskIDs
)

// SetMask switches the mask mode; it takes effect at the next Render.
func (r *Renderer) SetMask(m MaskMode) { r.mask = m }

// The ID colours. A solid's red is below 0x80 and names its source kind,
// green and blue its index; a unit's red is 0xff and green and blue its id.
// So a picture pixel tells unit from solid by red alone, whatever the
// blending did to the other channels.

// sourceColour is the ID colour of a mesh's Source. Classes that mask mode
// hides get black.
func sourceColour(s worldgen.Source, cl worldgen.Class) color.NRGBA {
	if cl != worldgen.ClassSolid && cl != worldgen.ClassSkirt {
		return color.NRGBA{A: 0xff}
	}
	return color.NRGBA{R: 0x10 * (uint8(s.Kind) + 1), G: uint8(s.Index), B: 0x80 | uint8(s.Index>>8), A: 0xff}
}

// SrcCreature is the source kind of a standing creature drawn as a solid
// in mask mode (its body and its plinth: creatures.go), after worldgen's:
// IsSolidColour names it with the creature's unit id as the index.
const SrcCreature = worldgen.SrcSkirt + 1

// unitColour is the ID colour of unit id.
func unitColour(id uint16) color.NRGBA {
	return color.NRGBA{R: 0xff, G: uint8(id), B: uint8(id >> 8), A: 0xff}
}

// IsUnitColour is whether a mask picture pixel is a unit's.
func IsUnitColour(c color.NRGBA) bool { return c.R >= 0xc0 && c.A > 0 }

// IsSolidColour is whether a mask picture pixel is a solid's, and which
// source kind and index it names.
func IsSolidColour(c color.NRGBA) (worldgen.Source, bool) {
	if c.R < 0x08 || c.R >= 0xc0 || c.A == 0 {
		return worldgen.Source{}, false
	}
	k := (int(c.R)+8)/0x10 - 1
	return worldgen.Source{Kind: worldgen.SourceKind(k), Index: uint16(c.G) | uint16(c.B&0x7f)<<8}, true
}
