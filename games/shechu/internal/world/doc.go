// Package world is the one definition of 「爆肝特區」, the map of 社畜亂打
// (map.md): its walkable shapes, the two walk masks, the 14 building boxes,
// obstacles, lot footprints, props and their classes, lanes, camps, named
// areas, landmarks, spawn points and the foot of every kind of body.
//
// It exists so that what is drawn solid and what blocks movement can never
// disagree: the rules (through package phys), the 3D generator (worldgen),
// the models and every tool read the same World from Get. That is how the
// owner's hard rule is kept: no 社畜, minion or creature ever walks through or
// stands inside a building, a city block or any solid structure.
//
// The World is built once, is immutable and is never sent over the network.
// The package uses the standard library only, so it can be imported from
// anywhere, the pure rules included.
package world
