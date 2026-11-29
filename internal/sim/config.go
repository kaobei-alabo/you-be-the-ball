package sim

// Tunables. Spec references in brackets. Speeds are pixels per tick.
const (
	TPS = 60 // simulation ticks per second

	TotalDays     = 45 // [3.3] deadline counts down from this
	SecondsPerDay = 1  // [3.3] one in-game day lasts this many seconds
	TicksPerDay   = SecondsPerDay * TPS
	GameTicks     = TotalDays * TicksPerDay // 45 s of Playing time
	WarningDays   = 5                       // [8.1] timer turns red at or below

	CountdownTicks = 3 * TPS      // [3.2] 3-2-1 before play resumes
	HitStopTicks   = TPS / 5      // [6.1] 0.2 s freeze on hit
	CinematicTicks = TPS * 9 / 2  // [15.5] 4.5 s: 3 s full-screen + 1.5 s carry
	WindUpTicks    = TPS * 3 / 10 // [5.2] 0.3 s aim telegraph before launch
	RecoverTicks   = TPS / 2      // [5.3] 0.5 s stun after landing/respawn

	// Speeds and sizes are in 768×432 px [spec 16]: exactly 2× the
	// 384×216 values, so the game plays the same at the finer resolution.
	InnerSpeed = 2.0 // [5.1] employee walk speed (120 px/s)
	OuterSpeed = 2.6 // [5.2] outfield walk speed along the ㄇ path
	BallSpeed  = 6.0 // [17.4] base launch speed (360 px/s); see LaunchSpeed

	BodyRadius  = 14.0 // collision circle of a standing character
	HitboxScale = 0.8  // [5.1] hit circle = 80% of the body
	HitRadius   = BodyRadius * HitboxScale

	// A launched body curls into a dodgeball [spec 17.1]: the flying ball's
	// hit circle is BallRadius, so a throw touches an employee when centres
	// come within ContactRadius.
	BallRadius    = 8.0
	ContactRadius = HitRadius + BallRadius

	// Launch speed adjusts to the match [17.4]. BallSlowdown: the ball slows
	// as the share of non-boss players in the outfield grows (towards
	// ×1/(1+BallSlowdown) as the last employees fall), so a crowded outfield does not snowball. Above
	// CrowdBase players each extra player speeds it up by CrowdSpeedUp, so
	// big offices can still be cleared inside the deadline.
	BallSlowdown = 1.0
	CrowdBase    = 10
	CrowdSpeedUp = 0.04

	SpawnMinGap = 2*BodyRadius + 12 // [3.1] min distance between spawn points
)
