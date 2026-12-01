package sim

// LaunchSpeed is the speed (px/tick) a ball launched in s flies at
// [spec 17.4]: the match's Rules.BallSpeed, sped up for crowds beyond CrowdBase players and
// slowed by the fraction of the other players (besides the boss) already
// in the outfield.
func LaunchSpeed(s State) float64 {
	n := len(s.Actors)
	crowd := 1 + CrowdSpeedUp*float64(max(0, n-CrowdBase))
	share := 0.0
	if n > 1 {
		share = float64(n-s.InnerCount()-1) / float64(n-1)
	}
	return s.Rules.BallSpeed * crowd / (1 + s.Rules.BallSlowdown*share)
}
