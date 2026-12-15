package models

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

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
	MinHeroTris  = 700  // a 社畜 in play has at least this many
	MinUnitTris  = 130  // a minion has at least this many (6.6: 130-160)
	MaxWeights   = 2    // joints per vertex
	// footMargin is how far inside half the foot's short side every pose
	// stays, in px (architecture 0, item 10).
	footMargin = 0.5
	// groundTol is how far, in units, the lowest vertex of any pose may be
	// below the ground (feet never sink), and floatTol how far above it
	// (between two keys of a quick tilt a body may lift by a few mm, a
	// tenth of a pixel; at the keys it stands exactly on the ground).
	groundTol = 0.002
	floatTol  = 0.006
	// fitMargin is the share of the foot's reach a clip's keys keep free
	// when it has to be damped, for the poses between keys.
	fitMargin = 0.025
	fitSteps  = 10 // halvings when damping a clip to fit
)

// The clips' timing. Keyframes are written at clipFPS; a looping clip's
// last key equals its first so it loops without a hitch.
const (
	clipFPS      = 30
	idleLength   = 1.2 // s
	walkLength   = 0.8 // s, one full stride (two steps)
	attackLength = 0.5 // s, a normal attack, wind-up to recovery
	dieLength    = 0.9 // s, down and staying down
	castLength   = 0.6 // s, an ability's gesture (a 社畜's only)
	minionWalk   = 0.6 // s, a minion's stride is quicker
	minionAttack = 0.5
)

// heights is how tall each kind stands, in units (32 px a unit). The 社畜
// height is the spike's 1.75 (about 90 px tall at 1536x864 on the game
// camera); minions and creatures are smaller so a 社畜 reads as a person
// among them. A built model is within heightSlack below this.
var heights = map[world.BodyKind]float64{
	world.KindHero:     1.75,
	world.KindDispatch: 1.15,
	world.KindTemp:     1.10,
	world.KindDecoy:    1.75,
	world.KindCopier:   1.02,
	world.KindMug:      0.60,
	world.KindBoard:    1.40,
	world.KindNote:     0.56,
	world.KindClock:    1.38,
}

// heightSlack is how much shorter than heights a model may be: hair and
// hats differ, the body does not.
const heightSlack = 0.08

// The 社畜 body: the spike's big-head warp, then one scale for all 14 so
// their bodies are the same size and only hair and hats differ.
const (
	warpHeadK  = 1.20
	warpBodyY  = 0.88
	warpBodyXZ = 0.86
	heroScale  = 1.06
	armOut     = 0.07 // rad, the arms' rest spread
	walkLeg    = 0.22 // rad, the thigh's swing in a stride
	// Heights on the raw torso (1.67 to the crown) where colours change.
	lanyardY  = 1.25 // the company lanyard on the collar, above this
	beltY     = 0.85 // trousers below this
	shortsHem = 0.62
	skirtHem  = 0.56 // a skirt's hem; a coat's tails reach lower
	hatHair   = 0.10 // rad of hair below a hat's edge, at least
	hairWrap  = 2.4  // how much long hair down the back curves forward at its sides, 1/unit
	// glassesOff and badgeProud keep thin parts off the surfaces under
	// them by more than Tetra3D's sorting can confuse (about 1 cm).
	glassesOff = 0.018
	badgeProud = 0.022
	// propScale is how much bigger than life a prop is drawn about the
	// hand: a game prop has to read at a few pixels.
	propScale = 1.15
)

// The 社畜 detail at each LOD (6.6: 700-950 in play, at most 2,200 close).
var (
	detailHeroPlay = heroDetail{
		torso:      mirrored(deg(14, 30, 52, 80, 112, 146)...),
		limb:       even(6),
		leg:        even(6),
		shoe:       even(4),
		neck:       even(6),
		skirt:      even(10),
		hand:       even(5),
		ear:        even(4),
		prop:       even(6),
		blobAround: even(6),
		headAround: mirrored(deg(12, 27, 45, 70, 100, 135)...),
		headPolar:  []float64{0, 0.42, 0.85, 1.20, 1.52, 1.75, 2.05, 2.45, math.Pi},
	}
	detailHeroClose = heroDetail{
		fine:       true,
		torso:      mirrored(deg(7, 14, 22, 30, 40, 52, 66, 80, 96, 112, 130, 146, 163)...),
		limb:       even(10),
		leg:        even(10),
		shoe:       even(10),
		neck:       even(10),
		skirt:      even(16),
		hand:       even(8),
		ear:        even(6),
		prop:       even(10),
		blobAround: even(8),
		headAround: mirrored(deg(6, 12, 18, 24, 31, 40, 52, 68, 88, 110, 135, 158)...),
		headPolar:  []float64{0, 0.25, 0.5, 0.75, 1.0, 1.2, 1.38, 1.5, 1.6, 1.7, 1.8, 1.95, 2.1, 2.3, 2.6, math.Pi},
	}
)
