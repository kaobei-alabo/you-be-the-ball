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
	RenderDelay   = 42 * time.Millisecond // the render clock behind the newest picture
	ClockSlack    = 8 * time.Millisecond  // run ±ClockRate when further off than this
	ClockRate     = 0.10                  //
	ClockJump     = 50 * time.Millisecond // jump when further off than this
	SnapJumpPx    = 64                    // a lerp over more than this snaps
	SnapGap       = 50 * time.Millisecond // pictures further apart than this snap
	FadeIn        = 200 * time.Millisecond
	EaseOwnPx     = 4 // the own 社畜 eases when a picture differs by more
	EaseOwn       = 100 * time.Millisecond
	KeepPictures  = 3
	PredictMaxTks = 2 // the own 社畜 moves at most this many ticks ahead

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
	clipIdle = "idle"
	clipWalk = "walk"
)

// Hero flag bits of rules.HeroPic.Flags the view reads.
const (
	heroAway = rules.HeroAway
	heroDead = rules.HeroDead
)

// heroID is the unit id of the 社畜 in a seat (sim: 1..6 = seat + 1).
func heroID(seat int) uint16 { return uint16(seat + 1) }
