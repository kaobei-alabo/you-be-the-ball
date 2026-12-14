package models

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// MaxTris is the triangle budget of a model in play, by kind
// (architecture 6.6). A close-up (LODClose) 社畜 may have up to
// MaxCloseTris.
var MaxTris = map[world.BodyKind]int{
	world.KindHero:     950,
	world.KindDispatch: 160,
	world.KindTemp:     160,
	world.KindDecoy:    400,
	world.KindCopier:   170,
	world.KindMug:      170,
	world.KindBoard:    170,
	world.KindNote:     170,
	world.KindClock:    170,
}

// The other numbers of the models.
const (
	MaxCloseTris = 2200 // a 社畜 in the studio
	MinHeroTris  = 700  // a 社畜 in play has at least this many (M2 on; capsules are exempt)
	MaxWeights   = 2    // joints per vertex
	// footMargin is how far inside half the foot's short side every pose
	// stays, in px (architecture 0, item 10).
	footMargin = 0.5
	// groundTol is how far, in units, the lowest vertex of any pose may be
	// from the ground: feet neither float nor sink.
	groundTol = 0.002
)

// The clips' timing. Keyframes are written at clipFPS; a looping clip's
// last key equals its first so it loops without a hitch.
const (
	clipFPS    = 30
	idleLength = 1.2 // s
	walkLength = 0.8 // s, one full stride (two steps)
)

// heights is how tall each kind's figure stands, in units (32 px a unit).
// The 社畜 height is the spike's 1.75 (about 90 px tall at 1536x864 on the
// game camera); minions and creatures are smaller so a 社畜 reads as a
// person among them.
var heights = map[world.BodyKind]float64{
	world.KindHero:     1.75,
	world.KindDispatch: 1.15,
	world.KindTemp:     1.05,
	world.KindDecoy:    1.75,
	world.KindCopier:   1.10,
	world.KindMug:      0.80,
	world.KindBoard:    1.40,
	world.KindNote:     0.60,
	world.KindClock:    1.20,
}

// The capsule figure's proportions. Vertical numbers are fractions of the
// figure's height; horizontal numbers are fractions of the reach the foot
// allows (half its short side less footMargin), so every kind fits its
// foot by construction and Build then proves it on every pose.
const (
	hipY       = 0.49 // hip joint
	legR       = 0.19 // leg radius
	legX       = 0.24 // leg centre off the middle
	torsoBot   = 0.44
	torsoTop   = 0.80
	torsoRX    = 0.47 // torso half width
	torsoRZ    = 0.35 // torso half depth
	spineY     = 0.60 // spine joint
	shoulderY  = 0.75 // arm joint and top of the arm
	handY      = 0.47 // bottom of the arm
	armR       = 0.14 // arm radius
	armX       = 0.62 // arm centre off the middle
	neckY      = 0.80 // head joint
	headCY     = 0.895
	headRY     = 0.105 // of the height
	headRXZ    = 0.42  // of the reach
	hairFrom   = 0.30  // head directions with y above this are hair
	faceBand   = 0.55  // front directions with z above this, at eye height, are the face mark
	armsWalk   = 0.26  // rad, arm swing in the walk
	legsWalk   = 0.26  // rad, leg swing in the walk
	spineTwist = 0.06  // rad, shoulders counter-rotating in the walk
)

// The figure's round detail: segments around each part and latitude
// bands in each rounded end (see detail in figure.go).
var (
	detailPlay  = detail{limb: 6, limbLats: 2, body: 10, bodyLats: 3, head: 10, headLats: 6}
	detailClose = detail{limb: 10, limbLats: 4, body: 16, bodyLats: 5, head: 16, headLats: 9}
	// detailSmall keeps a minion or creature figure under its 160-170
	// triangles: 54 minions on screen cost more than the six 社畜.
	detailSmall = detail{limb: 4, limbLats: 1, body: 6, bodyLats: 2, head: 6, headLats: 4}
)
