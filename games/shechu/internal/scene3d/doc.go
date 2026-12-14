// Package scene3d draws 社畜亂打's world and units in 3D with Tetra3D
// v0.18.0 (unpatched, one core): it uploads worldgen's static meshes and
// models' .glb bytes, places the units of a view.Frame and renders the
// world view (architecture 2.10, 6.1).
//
// Generation runs in the background (Prepare) and GPU work only in Draw, a
// slice at a time (Renderer.Upload), so starting a match never blocks the
// app. Tetra3D's own collision and bounds types are never used for
// gameplay: what blocks movement is package world, through phys.
//
// This is the only package of the game that imports Tetra3D.
package scene3d
