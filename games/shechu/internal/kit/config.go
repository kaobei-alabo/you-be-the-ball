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
)
