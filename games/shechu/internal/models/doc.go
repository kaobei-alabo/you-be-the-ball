// Package models builds every unit of 社畜亂打 (the 14 社畜, the minions,
// the creatures, the decoy and the shots) as in-memory glTF, by code:
// nothing is drawn by hand and nothing is committed (architecture 6.5).
//
// A model stands on the origin, Y up, facing +Z, in units of 32 px. It is
// one mesh of one primitive (one Tetra3D mesh part) with vertex colours
// named for Tetra3D, skinned by one skin of at most two joints a vertex,
// with linear keyframes at 30 a second. The .glb puts child nodes before
// parents, as Tetra3D v0.18.0's loader needs. There are no textures:
// colour is painted per triangle from a palette of slots (shapes.go), and
// a vertex is split only where two slots meet, so eyes, ties and collars
// have crisp edges and the blue and red builds differ only in their two
// team slots.
//
// Since M2 the six 社畜 of the spike (主管, 業務, 工程師, 客服, 會計,
// 實習生) are their real selves: big readable heads for the high camera,
// hair that is the head's own surface pushed out (never a shell over the
// scalp: Tetra3D sorts one mesh only roughly), thin parts standing well
// off the surfaces under them, and their props in hand. The other eight
// use the same body and clips in their own colours with a simple prop
// until M4. Both minions and the five creatures are real too; the decoy
// is still the M1 capsule figure.
//
// The hard rule reaches the models through the foot: every pose of every
// clip stays within half the foot's short side less 0.5 px (world.FootOf).
// A 24 px foot is narrow for a figure 1.75 units tall, so the clips are
// drawn to keep the hands near the body, each held prop sits on a joint of
// its own that keeps it pointing the way it is held, and Build then damps
// any clip that would still leave the foot and shrinks any prop that
// would (rig.go), checks the poses drawn between keys too, and refuses a
// model that still does not fit. The tests check every clip again from
// the bytes.
//
// It is pure (no Ebitengine, no Tetra3D): Pose skins on the CPU from the
// bytes so the tests can check every clip without a GPU.
package models
