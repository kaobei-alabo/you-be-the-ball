package sim

// stepOuter advances an outfield actor's action by one tick [5.2, 5.3]:
// idle actors walk and may start a wind-up on a fresh Fire press, wind-ups
// count down to launch, recoveries count down to idle. Flight is handled by
// flyBalls. A launch flies at speed (LaunchSpeed). It returns at most one event.
func stepOuter(a Actor, id ActorID, in Input, canFire bool, speed float64) (Actor, Event) {
	switch a.Act {
	case ActIdle:
		a = walkOuter(a, in)
		if canFire && in.Fire && !a.PrevFire {
			return startWindUp(a, id)
		}
	case ActWindUp:
		a.Moving = false
		if a.ActTicks--; a.ActTicks <= 0 {
			return launch(a, id, speed)
		}
	case ActRecover:
		a.Moving = false
		if a.ActTicks--; a.ActTicks <= 0 {
			a.Act, a.ActTicks = ActIdle, 0
		}
	case ActFlying:
		a.Moving = false
	}
	return a, nil
}

// startWindUp freezes a in its aim telegraph; Facing is the launch direction.
func startWindUp(a Actor, id ActorID) (Actor, Event) {
	a.Act, a.ActTicks, a.Moving = ActWindUp, WindUpTicks, false
	return a, EvWindUp{Actor: id, Dir: a.Facing.Vec()}
}

// launch turns a into the ball, flying along its (fixed) Facing at speed.
func launch(a Actor, id ActorID, speed float64) (Actor, Event) {
	dir := a.Facing.Vec()
	a.Act, a.ActTicks, a.Vel, a.Entered = ActFlying, 0, dir.Scale(speed), false
	return a, EvLaunch{Actor: id, Dir: dir}
}

// recovering stuns a after it lands or respawns [5.3].
func recovering(a Actor) Actor {
	a.Act, a.ActTicks, a.Vel, a.Entered, a.Moving = ActRecover, RecoverTicks, Vec{}, false, false
	return a
}
