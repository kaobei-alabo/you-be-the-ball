package scene3d

import (
	"image/color"
	"time"
)

// The tunable numbers of the 3D pass (architecture 6.1, 6.2, 6.6).
const (
	// UploadBudget is the most GPU upload work one Draw does.
	UploadBudget = 4 * time.Millisecond
	// UploadWork is the most one Draw hands the GPU, in bytes: one ground
	// tile (1280x720 RGBA, 3.7 MB) fits, two do not. Unlike the time it
	// is the same on every machine, so CI can hold it exactly.
	UploadWork = 4 << 20
	// uploadVertexBytes estimates a static vertex on the GPU: position,
	// normal, UV and two colour channels as float32s (upload.go).
	uploadVertexBytes = 4 * (3 + 3 + 2 + 4 + 4)
	// MinRenderGap: a 3D pass is skipped if less than this has passed since
	// the last, so 120 Hz screens still pay 60 renders.
	MinRenderGap = 14700 * time.Microsecond
	// MaxWorkers is how many goroutines generation may use.
	MaxWorkers = 2

	// The world view: y 28-364 of the 768x432 screen, at k = 1 or 2.
	ViewW, ViewH = 768, 336
	ViewTop      = 28
)

// Markers under every unit (architecture 6.6, 6.7): a 16-triangle blob
// shadow and a 32-triangle team ring, both flat just above the ground so they
// never look like something standing on walkable ground.
const (
	BlobSegs     = 16
	BlobY        = 0.03 // units
	BlobAlpha    = 0.55 // at the centre; the rim fades to 0
	RingSegs     = 18   // 2 triangles each: 36 (an enemy's, with its gaps, 24)
	RingY        = 0.04
	RingInner    = 0.56      // units, the ring's inner and outer diameters for a 24 px
	RingOuter    = 0.82      // foot (0.75 units across), scaled with the foot
	footUnits    = 24.0 / 32 // the foot the ring and blob radii are given for
	RingAlpha    = 217       // the ring's alpha, 0.85 of 255
	RingMinAlpha = 0.5       // a unit faded below this shows no ring (ringShown)
	RingGaps     = 6         // segments left out of an enemy's ring, evenly (RingSegs divides by it)
	// HeroRing is how much wider a 社畜's ring is than a minion's of the
	// same foot: in a teamfight the 社畜 must be found at a glance.
	HeroRing = 1.35
)

// Lighting: statics are shadeless (their light is baked into vertex colours
// by worldgen); units get one ambient and one sun.
const (
	AmbientEnergy = 0.75
	SunEnergy     = 0.75
	SunYaw        = 0.6  // radians about Y
	SunPitch      = -0.9 // radians about X
)

// Colours of the 3D pass.
var (
	ClearColour = color.NRGBA{0x0c, 0x0e, 0x18, 0xff} // beyond the skirt (never seen in play)
	AmbientCol  = [3]float32{0.62, 0.66, 0.82}
	SunCol      = [3]float32{1, 0.95, 0.86}
	TeamRing    = [3]color.NRGBA{{0x4a, 0x8c, 0xf0, 0xff}, {0xe8, 0x48, 0x40, 0xff}, {0xb8, 0xbc, 0xc6, 0xff}}
	OwnRing     = color.NRGBA{0xff, 0xd2, 0x5e, 0xff} // the gold of the own 社畜 (6.7)
)

// The picture test's top-down camera (architecture 8.4): 32 px a unit, so a
// map pixel is a picture pixel, in 24 x 24 unit tiles.
const (
	MaskPxPerUnit = 32
	MaskTileUnits = 24
	MaskTilePx    = MaskPxPerUnit * MaskTileUnits
	maskCamHeight = 30.0 // units above the ground
)
