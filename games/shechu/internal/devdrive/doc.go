// Package devdrive holds scripted key holders for tests and cmd/devplay:
// each Driver looks at the Picture and returns the keys a seat holds, so the
// real wire path can be driven without people.
//
// They are NOT computer players: 社畜亂打 has none, and this package is never
// linked into the party app (games/shechu's dependency test checks it).
// It is pure (no Ebitengine, no Tetra3D).
package devdrive
