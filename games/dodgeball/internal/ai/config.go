package ai

import "github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"

// Tunables for the single v1 difficulty [spec 7.3]. Durations are in seconds
// and converted with ticks().
const (
	// Pixel distances are in 768×432 px [spec 16] (2× the 384×216 values).
	// Inner dodging [7.1].
	ReactMinSec      = 0.15 // shortest delay between danger re-evaluations
	ReactMaxSec      = 0.35 // longest delay
	InnerMissRate    = 0.2  // chance an evaluation overlooks a real threat
	DodgeMargin      = 8.0  // px of extra clearance wanted beyond touching
	DodgeClearance   = sim.ContactRadius + DodgeMargin
	ClearanceCap     = 100.0 // clearance beyond this is "equally safe"
	DodgeHorizonTick = 75    // how far ahead dodges are simulated
	DodgeSampleTick  = 3     // sampling step of the simulated dodge
	CenterBias       = 0.025 // score per px of closeness to the court centre
	WanderRangeX     = 120.0 // idle wandering box around the centre (half width)
	WanderRangeY     = 68.0  // idle wandering box (half height)
	WanderArrivePx   = 10.0  // close enough to the wander point
	WanderPauseOdds  = 0.3   // chance to stand still for one reaction period
	WanderRetarget   = 0.25  // chance to pick a new wander point each evaluation
	keyThreshold     = 0.38  // component/length ratio needed to press a key

	// Outer attacking [7.2].
	TargetFalloff    = 200.0 // R in w = 1 / (1 + (d/R)^2)
	WaitMinSec       = 0.5   // pause at the firing spot before shooting
	WaitMaxSec       = 1.5
	NoSpotTimeoutSec = 3.0  // give up a target after this long without a spot
	AimErrorPx       = 20.0 // deliberate aim error radius at the target
	AimTolerancePx   = 8.0  // a spot is "firing" if the ray misses by <= this
	FireTolerancePx  = 16.0 // re-check right before pressing Fire
	PredictLead      = 0.6  // fraction of the target's motion that is anticipated
	MinFireRangePx   = 40.0 // do not shoot at targets closer than this
	SpotStepPx       = 6.0  // path sampling step when searching spots
	ReplanTicks      = 6    // how often the spot search is repeated
	StickyFactor     = 1.3  // keep the current spot while perp <= tol * factor
	arriveTolPx      = sim.OuterSpeed * 0.75
)

// ticks converts seconds to simulation ticks.
func ticks(sec float64) int { return int(sec * sim.TPS) }
