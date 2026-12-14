// Package view decides what one player's screen shows of 社畜亂打, as plain
// data: where every unit is drawn (smoothed between pictures, the own 社畜
// predicted), the camera, effects, the HUD's numbers, the minimap, plates,
// alerts and sound cues (architecture 2.7, 6.3, 6.4).
//
// Drawn positions cannot enter solids: a lerped point that is not free for
// its foot falls back to a pictured one, and the own 社畜's prediction moves
// through phys.SlideFrom against the same masks as the host.
//
// It is pure (no Ebitengine, no Tetra3D); scene3d and hud draw its Frame.
package view
