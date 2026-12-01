// Package sim is the pure, deterministic game logic of You be the ball.
//
// Rules of this package (see docs/spec.md §13):
//   - No imports of ebiten, rendering, audio, networking or the wall clock.
//   - Time is measured in ticks (TPS per second). Randomness comes only from
//     State.RNG, so the same seed plus the same inputs replays the same game.
//   - Step never mutates its input State: it returns a new State. Slices held
//     by State (Actors) must be cloned before modification (State.Clone).
//   - Step reports what happened as []Event; presentation layers (render,
//     audio) react to events and read State, never the other way round.
//
// World coordinates are logical screen pixels of the 480×270 canvas, so the
// renderer can draw Layout rectangles and actor positions directly.
package sim
