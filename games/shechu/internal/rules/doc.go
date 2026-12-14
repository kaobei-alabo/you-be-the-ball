// Package rules is 社畜亂打 as the real-time framework sees it: the game's
// Info, the Input each seat sends, the Picture and Events the host sends
// back, and the match that turns framework calls into sim steps
// (architecture 2.6, section 5).
//
// It is pure (no Ebitengine, no Tetra3D), so its tests run anywhere, and
// the Picture is built fresh every Step: nothing in it aliases the host's
// State.
package rules
