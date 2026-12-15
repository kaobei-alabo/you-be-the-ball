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
)
