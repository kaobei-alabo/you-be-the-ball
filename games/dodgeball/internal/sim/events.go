package sim

// Event is something that happened during a Step. Render and audio react to
// events; they never drive the simulation.
type Event interface{ isEvent() }

// EvCountdown fires when the countdown shows N (3, 2, 1).
type EvCountdown struct{ N int }

// EvGo fires when the countdown ends and play (re)starts.
type EvGo struct{}

// EvWindUp fires when an outfield actor starts its aim telegraph.
type EvWindUp struct {
	Actor ActorID
	Dir   Vec // unit launch direction
}

// EvLaunch fires when an outfield actor becomes the ball.
type EvLaunch struct {
	Actor ActorID
	Dir   Vec
}

// EvLand fires when a ball leaves the inner court into an outfield.
type EvLand struct {
	Actor ActorID
	Side  Side
}

// EvOutOfBounds fires when a ball exits through a gap and respawns.
type EvOutOfBounds struct {
	Actor   ActorID
	Respawn Side
}

// EvHit fires when a ball hits an employee (HitStop begins).
type EvHit struct{ Hit HitInfo }

// EvCinematic fires when the dog cinematic begins.
type EvCinematic struct {
	Hit       HitInfo
	Skippable bool
}

// EvReassign fires when outfield actors are redistributed to both sides.
type EvReassign struct{}

// EvGameOver fires once when the game ends.
type EvGameOver struct{ Result Result }

func (EvCountdown) isEvent()   {}
func (EvGo) isEvent()          {}
func (EvWindUp) isEvent()      {}
func (EvLaunch) isEvent()      {}
func (EvLand) isEvent()        {}
func (EvOutOfBounds) isEvent() {}
func (EvHit) isEvent()         {}
func (EvCinematic) isEvent()   {}
func (EvReassign) isEvent()    {}
func (EvGameOver) isEvent()    {}
