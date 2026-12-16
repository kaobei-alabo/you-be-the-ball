// Package phys is the only code that changes a position in 社畜亂打.
//
// A Body's position is unexported, so the simulation cannot write one: every
// move is Spawn, Slide, Sweep, Place or Despawn, and each is checked against
// the world's walk masks and the live dynamic boxes (the copier and the
// clock). Sweeps bisect over hulls, so no move can tunnel through a wall at
// any speed or tick rate. The view's prediction uses the stateless forms
// (SlideFrom, SweepFrom) of the same code, so what a guest draws obeys the
// same walls as what the host decides (architecture 3.6, 4.4).
//
// phys imports only package world and the standard library.
package phys
