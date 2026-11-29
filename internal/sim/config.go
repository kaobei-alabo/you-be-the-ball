package sim

// Tunables. Spec references in brackets. Speeds are pixels per tick.
const (
	TPS = 60 // simulation ticks per second

	TotalDays     = 45 // [3.3] deadline counts down from this
	SecondsPerDay = 3  // [3.3] one in-game day lasts this many seconds
	TicksPerDay   = SecondsPerDay * TPS
	GameTicks     = TotalDays * TicksPerDay // 135 s of Playing time
	WarningDays   = 5                       // [8.1] timer turns red at or below

	CountdownTicks = 3 * TPS      // [3.2] 3-2-1 before play resumes
	HitStopTicks   = TPS / 5      // [6.1] 0.2 s freeze on hit
	CinematicTicks = TPS * 9 / 2  // [15.5] 4.5 s: 3 s full-screen + 1.5 s carry
	WindUpTicks    = TPS * 3 / 10 // [5.2] 0.3 s aim telegraph before launch
	RecoverTicks   = TPS / 2      // [5.3] 0.5 s stun after landing/respawn

	// Speeds and sizes were scaled by ~0.85 with the 480→384 px court so
	// the game plays the same at the chunkier resolution.
	InnerSpeed = 1.0 // [5.1] employee walk speed (60 px/s)
	OuterSpeed = 1.3 // [5.2] outfield walk speed along the ㄇ path
	BallSpeed  = 5.0 // [5.2] launched body speed (300 px/s)

	BodyRadius  = 7.0 // collision circle of a standing character
	HitboxScale = 0.8 // [5.1] hit circle = 80% of the body
	HitRadius   = BodyRadius * HitboxScale

	SpawnMinGap = 2*BodyRadius + 6 // [3.1] min distance between spawn points
)
