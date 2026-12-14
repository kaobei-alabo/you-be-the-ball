package worldgen

// The tunable numbers of the world art (architecture 3.5, 6.5, 6.6).
// Heights are in 3D units (32 map px), sizes on the ground in map px.
const (
	MaxDecalY     = 0.05  // units: Ground and Decal vertices at or below
	MinSolidTop   = 0.3   // units: closed ground looks at least this tall
	KerbHeight    = 0.35  // units: the kerb on diagonal and arc edges
	SkirtWidth    = 8.0   // units: the ring of dark blocks outside the map
	ChunkW        = 10.0  // units: region chunks for culling
	ChunkD        = 9.0   //
	MaxBatchTris  = 20000 // triangles in one batch
	MaxViewTris   = 9000  // static triangles in view
	HeightCellPx  = 2.0   // px: the height raster of the art tests
	CollapseTiltD = 4.0   // degrees: most a 總公司 tilts as it sinks
	FasciaLeanD   = 28.0  // degrees: sign fascias lean back
)

// The height rule (TestHeightRule): a block may hide at most HideAllowPx of
// walkable ground north of it from the game camera, which looks down at
// RulePitchDeg from the south. A top h units high hides h / tan(pitch)
// units behind it, so a block whose north face is d px from open ground
// may be tan(pitch)·(d + HideAllowPx)/32 units high. That keeps blocks low
// on the south side of every street and lets the inner blocks rise.
//
// A game building's box edge is its wall, with no pavement in front, so a
// 社畜 touching it and hidden behind it reads as standing inside it. The
// buildings therefore keep the rule for BldRulePitchDeg, the shallowest
// view ray that meets a 社畜: walking south into a north wall the camera
// looks 96 px ahead, which puts the 社畜 128 px north of the focus, where
// the ray from the camera (18.55 units back at 55°) is about 46° steep.
// They may hide BldHideAllowPx, so that their plinth stays at least
// MinSolidTop high and the box always reads as solid.
const (
	RulePitchDeg    = 55.0
	HideAllowPx     = 8.0
	BldRulePitchDeg = 45.0
	BldHideAllowPx  = 10.0
)

// Lots: every lot is a pavement slab over its whole polygon, with a block
// standing on it, set back from the streets so lamps and stalls stand on
// the pavement in front of it.
const (
	PavementH     = 0.32  // units: the slab over the whole lot (≥ MinSolidTop)
	InsetStreetPx = 16.0  // block set back from a street, plaza or clearing
	InsetAlleyPx  = 10.0  // from an alley (64 px wide)
	InsetMarketPx = 36.0  // from 宵夜街, behind its stalls
	InsetLotPx    = 2.0   // from a neighbouring lot, so blocks read as several buildings
	MassMinArea   = 300.0 // px²: smaller insets get no block, only the slab
	MassMinH      = 0.6   // units: a block lower than this is not built
	MassMaxH      = 4.4   // units: the tallest block
	MassFloorH    = 0.4   // units: block heights are whole floors
	TierMinArea   = 9000.0
	TierInsetPx   = 14.0 // the upper tier of a big block, set back from the lower
	TierUpH       = 1.2  // units: how much higher the upper tier may be
	KerbReach     = 2    // cells: kerbs fill closed cells this near open ones
)

// The game buildings: a plinth over the whole box, a lower north tier and a
// taller south tier (the tall part to the south, so it hides only its own
// box from the camera), then a team-coloured roof cap.
const (
	PlinthH    = 0.5
	BldInsetPx = 6.0  // tiers inside the box; ≥ ClearHeight·sin(tilt) so the collapse stays in
	CapH       = 0.12 // units: the team-coloured roof cap
	CapInsetPx = 6.0
	CollapseS  = 3.0 // seconds: the 總公司 sink in the Ending
)

// tierH are the heights of the north and south tiers per world.Tier
// (營業所, 分公司, 總公司); the 總公司 has a middle tier as well.
var tierH = [3][3]float64{
	{1.2, 2.4, 0},
	{1.4, 3.0, 0},
	{2.0, 3.4, 5.0},
}

// Overheads hang between OverheadY0 and OverheadY1 (≥ ClearHeight);
// boards rise to BoardTopY.
const (
	OverheadY0 = 2.6
	OverheadY1 = 2.85
	BoardTopY  = 3.9
	BeamHalfPx = 3.0 // half the width of a beam between posts
)

// Flat things: light pools and painted bays, just over the ground.
const (
	PoolY = 0.02
	BaysY = 0.03
)

// The skirt (outside the map): dark blocks, low to the south so they never
// hide the bottom street.
const (
	SkirtNorthH = 5.0
	SkirtSideH  = 3.0
	SkirtSouthH = 1.0
)

// Images.
const (
	GroundTexPerPx = 1   // ground texels per map px (M1 blockout; architecture 6.6 plans 2)
	AtlasSize      = 4   // px: M1's atlas is plain white, colours are per vertex
	MinimapW       = 128 // the HUD minimap (architecture 6.7)
	MinimapH       = 72
	HeightsCellPx  = 4.0 // Scene.Heights, for shot arcs
)

// Baked light on walls (faceShade): base, plus south and east terms, and how
// dark a wall is at its foot compared with its top.
const (
	shadeBase  = 0.74
	shadeSouth = 0.12
	shadeEast  = 0.04
	wallFoot   = 0.78
)
