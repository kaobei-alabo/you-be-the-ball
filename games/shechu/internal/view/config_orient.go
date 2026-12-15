package view

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"

// The numbers of M5's orientation cues and creature looks (map.md section
// 6 and 10). Times are seconds, distances map px unless said.

// The world view on the 1x screen (architecture 6.2): the HUD's bars are
// above and below it, the minimap reaches 5 px into it at the bottom right.
const (
	ViewX0, ViewY0 = 0, 28
	ViewX1, ViewY1 = 768, 364
)

// Edge arrows (map.md section 10, "Staying oriented").
const (
	// ArrowEnemyPx: an enemy 社畜 off view this close gets a large arrow;
	// ArrowFlagPx: a flagged one (稽核's 列管) this close, with 「查」.
	ArrowEnemyPx = 400
	ArrowFlagPx  = 600
	// ArrowFlagHz is how fast a flagged arrow blinks.
	ArrowFlagHz = 2.0
	// ArrowEnemyR, ArrowAllyR and ArrowBldgR are the badges' radii (1x px):
	// an arrow is placed so its whole badge and tip stay ArrowGap inside the
	// world view, clear of both bars and the minimap.
	ArrowEnemyR = 14
	ArrowAllyR  = 10
	ArrowBldgR  = 11
	ArrowTip    = 7 // how far the point sticks out of the badge
	ArrowGap    = 3
	// ArrowFloor is the lowest an arrow reaches: the minimap's frame
	// (y 358) rises 6 px into the world view at the right. ArrowCeil is
	// the highest: under the alert line (y 32-52), which the HUD centres
	// under the top bar.
	ArrowFloor = 357
	ArrowCeil  = 54
	// PlateKeepW and PlateKeepY: while an area plate shows, no arrow's
	// badge reaches into this top-left corner of the screen (1x px), which
	// holds the widest plate (a lane's sign with both 總部 and its 段).
	PlateKeepW = 236
	PlateKeepY = 104
	// ArrowOnScreen is how far inside the world view a unit's middle must
	// be drawn to count as seen (no arrow).
	ArrowOnScreen = 6
	// ArrowBodyH is the height (units) a unit is projected at to test it.
	ArrowBodyH = 0.9
	// ArrowDirPx is how far along the line to a target its direction is
	// taken (a point that far in front of the camera always projects).
	ArrowDirPx = 240
	// MaxArrows caps the arrows a frame (five others and seven buildings).
	MaxArrows = 12
)

// Area plates.
const (
	PlateSecs   = 1.5  // a plate shows this long …
	PlateFadeIn = 0.15 // … fading in and out
	PlateFade   = 0.3
	PlateAgain  = 20.0 // an area shows its plate again only after this long away
	PlateCalm   = 3.0  // … and never within this long of dealing or taking damage
)

// Enemy building range outlines: within the building's range plus
// OutlineNearPx of its box, fading in over the last OutlineFadePx.
const (
	OutlineNearPx = 80
	OutlineFadePx = 40
	OutlineAlpha  = 1.0
	// The line: OutlineDashes long dashes (OutlineOn of each period lit),
	// OutlineWidth px wide, so it traces as one line rather than loose
	// slashes like a unit's ring; every OutlineTickEvery-th dash has a
	// short tick OutlineTickPx long pointing in toward the building, which
	// no unit ring has. 2 × (48 + 12) = 120 triangles (architecture 6.7).
	OutlineDashes    = 48
	OutlineOn        = 0.72
	OutlineWidth     = 3.0
	OutlineTickEvery = 4
	OutlineTickPx    = 9.0
)

// The camps on the minimap and the big map.
const (
	// CampFightSecs: a camp with a creature hit this recently is being
	// fought (its ring pulses), even between the picture's awake flags.
	CampFightSecs = 2.0
)

// Creature looks (map.md section 6).
const (
	CopierJamSecs   = rules.CopierJamSecs  // 「卡紙」: after every third shot
	CopierJamShots  = rules.CopierJamShots // (the rules' numbers, never a copy)
	ClockRingPx     = rules.ClockRingPx    // the punch clock's ring hurts every 社畜 this close
	ClockTellSecs   = rules.ClockTellSecs  // … drawn this long before it rings
	CreatureShotMin = 1.0                  // a creature's thrown piece flies at least this high (units)
	CreatureShotH   = 1.2                  // … leaving from this high
	GossipSecs      = 2.4                  // an idle mug camp's bubble moves to the next mug this often
	MugChatterSecs  = 0.8                  // a mug camp says 「嘰嘰喳喳」 at most once this often
	IdleMarkPx      = 300
	ClockRise       = 2.0 // the punch clock is drawn this much taller than its model (scene3d), its bar as high (hud)                  // an idle camp's marker shows only with the own 社畜 this close to its home
	BoardNotesPx    = 260 // a note this close to its whiteboard is one of its camp's
	MaxCampFlights  = 24
)
