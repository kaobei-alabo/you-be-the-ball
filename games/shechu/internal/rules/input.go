package rules

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"

// Input is the keys one seat holds this frame. Held only: the rules find
// presses as edges, so a repeated input never casts twice and a missing one
// looks like the same keys still held. Comparable, as the framework needs.
type Input struct{ Up, Down, Left, Right, Attack, Ab1, Ab2, Ab3 bool }

// keys is in as sim's key bits.
func (in Input) keys() sim.Keys {
	var k sim.Keys
	for i, on := range [...]bool{in.Up, in.Down, in.Left, in.Right, in.Attack, in.Ab1, in.Ab2, in.Ab3} {
		if on {
			k |= 1 << i
		}
	}
	return k
}
