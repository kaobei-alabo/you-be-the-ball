package kit

// The kit's own numbers that design.md does not give, chosen here.
const (
	// HRShotSpeed is 人資's paper-plane memo, px/s: design.md names the
	// shot but not its speed, so it takes 專案經理's (a support's shot).
	HRShotSpeed = 320

	// IsolatedR is 稽核's 抽查 test: an enemy 社畜 with none of its
	// teammates within this many px takes +25%.
	IsolatedR = 120

	// RegenStep is the unit of every 社畜's regeneration, HP/s: design.md's
	// table is in steps of 0.05, which at 60 ticks a second is 1/1200 HP a
	// tick, so the sim counts regeneration in whole 1/1200 HP and loses no
	// fraction.
	RegenStep = 0.05

	// DashSpeed is how fast every dash, run-through and dash-away goes,
	// px/s, where design.md names none (送水來了's charge has its own 360):
	// 10 px a tick at 60 ticks a second.
	DashSpeed = 600
	// StampSpeed is 稽核's flying 「查」 stamp (列管), px/s; design.md gives
	// it no speed, so it takes the fastest shot of the kit's range.
	StampSpeed = 480
	// RunPast is how far 實習生's 跑腿 runs on past its target when the
	// target is farther than the run's 150 px (it may be up to 180 px
	// away), so the run always ends behind it, as design.md says.
	RunPast = 40
	// AwayLook is how far 準時下班 looks for the enemy to dash away from;
	// design.md says "the nearest enemy" with no range.
	AwayLook = 300

	// LineRange is how far 緊急上線 looks for the enemy it fires toward:
	// the line's own length (design.md gives the line, not a range).
	LineRange = 200
	// PostSpeed is 觸及率's flying post, px/s: 行銷's own heart's speed,
	// since design.md gives the post none.
	PostSpeed = 380
	// MarkerLife is how long a 限時動態 marker waits for the return, s:
	// design.md says "while the marker lives" and names no time.
	MarkerLife = 6
	// DecoyLook is how far 董事長立牌 looks for the nearest enemy to face;
	// with none it is set along the facing (design.md names no range).
	DecoyLook = 300
	// DecoyKind is world.KindDecoy's number, for Summon.Kind (the kit
	// imports nothing of this module; sim's tests check the two agree).
	DecoyKind = 3
)
