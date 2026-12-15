package view

import (
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// tps is the host's tick rate. It comes from the rules so a change of
// sim.TPS (60, with 30 as the fallback) needs no edit here.
var tps = float64(rules.Game{}.TPS())

// The tunable numbers of smoothing, prediction and the camera
// (architecture 6.3, 6.4). Smoothing is in time, not ticks, so a change of
// sim.TPS does not change it.
const (
	RenderDelay   = 42 * time.Millisecond  // the render clock behind the newest picture
	ClockSlack    = 8 * time.Millisecond   // run ±ClockRate when further off than this
	ClockRate     = 0.10                   //
	ClockJump     = 50 * time.Millisecond  // jump when further off than this
	SnapJumpPx    = 64                     // a lerp over more than this in a tick snaps …
	MaxMovePxS    = 600                    // … plus this much a second for every tick more between the pictures (the fastest dash)
	SnapGap       = 150 * time.Millisecond // pictures further apart than this snap (a guest catching up skips up to about 8)
	FadeIn        = 200 * time.Millisecond
	EaseOwnPx     = 4 // the own 社畜 eases when a picture differs by more
	EaseOwn       = 100 * time.Millisecond
	KeepPictures  = 3
	PredictMaxTks = 15 // the own 社畜 walks at most this many ticks (0.25 s) past its newest picture

	// The lag the predictor covers: from a key to the picture showing it,
	// measured on every change of direction (predictlag.go), in ticks.
	LagStartTks = 1.0 // before the first measure (the host's own lag)
	LagMinTks   = 1.0
	LagBlend    = 0.3                    // how far one measure moves the estimate
	HeldLogLen  = 64                     // changes of the held direction kept
	ArriveCreep = 200 * time.Microsecond // a picture: how fast the least delay may grow
	ArriveReset = 100 * time.Millisecond // a delay this far over the least starts it again

	CamPitchDeg   = 55.0
	CamFovYDeg    = 31.6
	CamDist       = 18.55 // units
	CamNear       = 1.0
	CamFar        = 60.0
	CamSouthBias  = 1.0  // units: the focus sits this far south of you (224 px seen north of you, 203 south)
	CamFollowTau  = 0.12 // s
	CamWarpEase   = 0.15 // s, within CamWarpNearPx
	CamWarpNearPx = 400
	CamDeadHold   = 1.5 // s
	CamPanPxS     = 480
	CamEndGlide   = 0.8 // s
	CamMinX       = 384 // px: the focus clamp
	CamMaxX       = 2176
	CamMinY       = 256
	CamMaxY       = 1269
	CamAspect     = 16.0 / 7 // the world view (architecture 6.2)

	// Look-ahead: toward the nearest enemy 社畜 within LookEnemyPx by
	// LookEnemyShare of the way, capped per axis; else along the facing.
	LookEnemyPx    = 400
	LookEnemyShare = 0.35
	LookCapX       = 160 // px
	LookCapY       = 96
	LookFaceX      = 48 // px along the facing, horizontal part
	LookFaceY      = 96 // … vertical part (the view is shallow north-south)
	LookRate       = 6  // 1/s, how fast the look-ahead eases

	// maxFrameDt caps one frame's step, so a stalled window does not fling
	// the camera or the clock.
	maxFrameDt = 0.1 // s
)

// The clip names the view asks for. They are models.Clip…'s values; view
// may not import models, and scene3d checks every name it is given.
const (
	clipIdle   = "idle"
	clipWalk   = "walk"
	clipAttack = "attack"
	clipCast   = "cast" // M4: a 社畜's free hand raised by its head (models.ClipCast)
	clipDie    = "die"
)

// What the effects of M2 look like on the time line (seconds unless said).
const (
	AttackClipSecs = 0.5 // a swing plays the attack clip this long (models' attackLength)
	CastClipSecs   = 0.6 // a press plays the cast clip this long (models' cast clip, M4)
	CorpseSecs     = 1.6 // a dead minion lies this long …
	CorpseFade     = 0.5 // … fading out over the last part
	AwayFadeSecs   = 0.2 // a 社畜 going 去開會 fades out where it stood over this (as FadeIn)

	NumberSecs      = 0.9 // a damage or heal number floats this long …
	NumberRise      = 0.9 // … rising this many units …
	NumberFade      = 0.35
	MaxNumbers      = 48   // the oldest go first beyond this
	ShortSeen       = 1.05 // most health over the level's by this much: the short-handed bonus (shortAlert)
	NumberMergeSecs = 0.25 // hits on one target this soon after its last number add to it
	NumberStackSecs = 0.35 // numbers on one target this close in time …
	NumberStackH    = 0.35 // … stack this many units apart
	MaxShots        = 64
	AlertSecs       = 2.0 // an alert line shows this long (map.md section 10)
	AlertFade       = 0.6
	MaxAlerts       = 3
	HitAlertGap     = 10.0 // your building under attack is announced at most this often
	GoSecs          = 1.0  // 「開工！」 shows this long after the 3-2-1

	// Heights in units: where a shot leaves and lands, where numbers start.
	ShotHandH    = 0.9
	ShotChestH   = 0.8
	ShotApexH    = 1.2 // the lowest top of an arc; over roofs MaxAlong + ShotOverRoof
	ShotOverRoof = 0.5
	BldShotH     = 2.2 // a building fires from about this high when the height grid is empty
	HeroTopH     = 2.7 // a number over a 社畜 starts this high
	UnitTopH     = 1.8 // … over a minion
	BldTopH      = 2.8 // … over a building (without a height grid)

	// A building's look by the share of its HP left (worldgen's four states).
	BldHurtBelow = 0.7
	BldLowBelow  = 0.35
)

// Hero flag bits of rules.HeroPic.Flags the view reads.
const (
	heroAway = rules.HeroAway
	heroDead = rules.HeroDead
)

// firstDecoyID is the 董事長立牌's unit id for blue; red's is one more
// (sim.DecoyID: 48 + team).
const firstDecoyID = 48

// heroID is the unit id of the 社畜 in a seat (sim: 1..6 = seat + 1).
func heroID(seat int) uint16 { return uint16(seat + 1) }

// The automatic fall to the smaller picture (architecture 6.2, quality.go).
const (
	QualityWindow    = 5 * time.Second        // the rolling window of Draw intervals
	QualitySlow      = 20 * time.Millisecond  // an interval over this is slow
	QualitySlowShare = 0.10                   // this share of slow intervals falls
	QualityGap       = 250 * time.Millisecond // a longer interval is a pause, not slowness
	QualityBuckets   = 50                     // slots the window is kept in
)
