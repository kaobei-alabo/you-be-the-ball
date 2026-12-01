package sim

// Input is the held state of one actor's virtual keyboard for one tick
// [spec 5.4]. The human (keyboard) and the AI produce the same Input, so the
// AI can never do anything a human could not.
type Input struct {
	Up, Down, Left, Right bool
	Fire                  bool // space held; Step detects the press edge
}

// Frame is everything Step needs from the outside world for one tick.
type Frame struct {
	Inputs []Input // indexed by ActorID; missing entries mean no keys held
	Skip   bool    // request to skip the dog cinematic (honoured from the 2nd one)
}

// InputFor returns the input of actor id, or the zero Input.
func (f Frame) InputFor(id ActorID) Input {
	if int(id) < 0 || int(id) >= len(f.Inputs) {
		return Input{}
	}
	return f.Inputs[id]
}
