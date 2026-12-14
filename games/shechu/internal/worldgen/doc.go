// Package worldgen builds the static 3D world of 社畜亂打 as plain data:
// meshes with vertex colours, texture images, a height grid and the
// minimap. It takes package world as its only source of geometry and holds
// no coordinates of its own, so what is drawn solid can never disagree with
// what blocks movement (architecture 3.5).
//
// Every mesh has a Class and a Source, and each class has a tested rule:
// Ground and Decal lie flat, Solid stays inside its Source's footprint below
// ClearHeight, Overhead stays above it, Skirt stays outside the map.
//
// What M1 builds (the blockout): the ground painted cell by cell from the
// Walk mask (each walkable kind its own paving, kerb lines where the mask
// closes, lane centre lines, the halves tinted blue and red); every lot as
// a pavement slab with a block set back from the streets, its height chosen
// by the lot's seed and capped by the height rule (tiers.go) so blocks stay
// low south of every street; kerbs on the closed cells no lot covers; the
// 14 game buildings in team colours, in four damage states, and the 總公司
// collapse; simple props where world lists them; a dark skirt round the
// map; the height grid and the minimap.
//
// It is pure (no Ebitengine, no Tetra3D) so it can run off the game
// goroutine and in plain tests; package scene3d uploads its output. See
// Scene for the texture, winding and source conventions scene3d relies on.
package worldgen
