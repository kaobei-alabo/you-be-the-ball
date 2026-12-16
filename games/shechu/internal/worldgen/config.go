package worldgen

// The tunable numbers of the world art (architecture 3.5, 6.5, 6.6).
// Heights are in 3D units (32 map px), sizes on the ground in map px.
const (
	MaxDecalY    = 0.05  // units: Ground and Decal vertices at or below
	MinSolidTop  = 0.3   // units: closed ground looks at least this tall
	KerbHeight   = 0.35  // units: the kerb on diagonal and arc edges
	SkirtWidth   = 8.0   // units: the ring of dark blocks outside the map
	MaxBatchTris = 20000 // triangles in one batch
	MaxViewTris  = 9000  // static triangles in view
	// MaxBuildTris and MaxBuildMeshes bound the work one Build does (the
	// shipped level: 22081 triangles in 880 meshes), the load-time check
	// TestBuildIsQuick makes on every machine; its milliseconds are
	// asserted only under SHECHU_BUDGET=1.
	MaxBuildTris   = 26000
	MaxBuildMeshes = 1000
	// MaxStaticDraws is the static world's share of the frame's Tetra3D
	// draws (scene3d's TestTeamfightDraws allows 42 with about 10 body
	// layers; the M2 blockout took 28 at the teamfight's camera).
	MaxStaticDraws = 26
	HeightCellPx   = 2.0  // px: the height raster of the art tests
	CollapseTiltD  = 4.0  // degrees: most a 總公司 tilts as it sinks
	FasciaLeanD    = 28.0 // degrees: sign fascias lean back
	// FasciaFaceCam is how squarely a shop wall or a road sign must face
	// the camera (the south part of its outward normal) for its board to
	// carry text: turned further, nearest-filtered letters break up.
	FasciaFaceCam = 0.9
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
	BldFloorH  = 0.42
	PieH       = 0.35
	// BldTexelsPerUnit sizes building signs: two screen pixels a texel at
	// k = 2, so the names read from the game camera.
	BldTexelsPerUnit = 32.0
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

// Props (props.go, signs.go, overhead.go). Sign text is sized in atlas
// texels per unit: 64 is one texel a screen pixel at k = 2, the least that
// keeps a pixel font's strokes (no mipmaps).
const (
	LampH             = 1.75 // units: a lamp's pole; its head sits on it
	BannerZ0          = 1.0  // units: the lamp banner's foot and top
	BannerZ1          = 1.55
	SignZ0            = 2.45 // units: a road sign's board, over ClearHeight
	SignTexelsPerUnit = 64.0
	SignMinPx         = 40.0 // px: narrower than this, a sign has no board overhead
	ArchPostH         = 3.0
	ArchStubH         = 1.0
	ArchBarZ0         = 2.85
	ArchBarZ1         = 3.0
	ArchTexelsPerUnit = 32.0
	NeonZ0            = 3.2 // units: the 巨無霸雞排 board's foot
	NeonTexelsPerUnit = 20.0
	BillboardZ0       = 2.6
	BillboardPostH    = 1.2
	LanternGapPx      = 14.0
	LanternSag        = 0.12 // units: a lantern string sags this much in the middle
)

// The skirt (outside the map): dark blocks, low to the south so they never
// hide the bottom street.
const (
	SkirtNorthH = 5.0
	SkirtSideH  = 3.0
	SkirtSouthH = 1.0
)

// Lots (lots.go, facade.go, roof.go).
const (
	ShopH          = 0.64 // units: the shop floor at street level
	ShopW          = 56.0 // px: about one shop front along a wall
	ShopPierPx     = 1.5  // px of wall between shops
	ShopGlassH     = 0.36 // units: the shop window's top over the floor
	AwningPx       = 6.0  // px an awning reaches out
	AwningDrop     = 0.08 // units it falls over that
	StreetProbePx  = 24.0 // px past a wall where the street is looked for
	WinMarginPx    = 3.0  // px of wall at each end of a window row
	WinSillH       = 0.12 // units from a floor to its window
	WinHeadH       = 0.07 // units from a window to the next floor
	MaxDarkCols    = 3    // walls with more windows show only lit ones
	ParapetPx      = 2.5  // px: the light rim round a roof
	RoofInsetPx    = 16.0 // px: clutter keeps this far from a roof's edge
	ClutterAreaPx  = 1800 // px² of roof per thing on it
	MaxClutter     = 3
	MaxTiers       = 3
	SetbackStepPx  = 8.0
	TierMinDepthPx = 24.0
	TierMinThickPx = 8.0   // px: a thinner block or tier is not built (a sliver wall)
	RoundSouthMaxH = 1.6   // units: the most a lot on 宵夜圓環's south side rises …
	RoundSouthR    = 240.0 // … if it borders the round or lies this near its centre (px)
	ClipGapPx      = 12.0  // px: a wall is cut only for a neighbour this close
	YardMaxArea    = 900.0 // px²: smaller lots are planter yards
	YardMinSide    = 18.0
	YardInsetPx    = 4.0
	YardH          = 0.22
	CurbStripPx    = 3.0
	atlasPad       = 2
	atlasGlyph     = 12
	atlasLineH     = 14
)

// styleHeights is the range of heights each lot style asks for, units.
var styleHeights = [6][2]float64{
	styleGlass:  {2.4, 4.4},
	styleBrick:  {1.6, 3.2},
	styleConc:   {1.6, 3.6},
	styleHouse:  {1.2, 2.0},
	styleYard:   {0, 0},
	styleBorder: {2.0, 4.4},
}

// The painted night and road marks (light.go).
const (
	LampPoolR      = 28.0 // px
	LampPoolI      = 0.95
	LandmarkPoolI  = 0.6
	ShopSpillGapPx = 20.0
	ShopSpillR     = 18.0
	ShopSpillI     = 0.3
	LightMax       = 1.9
	EdgeLinePx     = 9
	ZebraPx        = 18
)

// Images.
const (
	GroundSplit    = 3    // ground quads per region chunk side (ground.go)
	GroundTexPerPx = 1    // ground texels per map px (M1 blockout; architecture 6.6 plans 2)
	AtlasSize      = 1024 // texels: the sign atlas (atlas.go)
	MinimapW       = 128  // the HUD minimap (architecture 6.7)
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
