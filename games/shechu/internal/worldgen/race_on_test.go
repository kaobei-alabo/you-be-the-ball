//go:build race

package worldgen

// raceOn is whether the race detector is on: timings are then many times
// slower and only logged.
const raceOn = true
