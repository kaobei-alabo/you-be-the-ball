// Package models builds every unit of 社畜亂打 (the 14 社畜, the minions,
// the creatures, the decoy and the shots) as in-memory glTF, by code:
// nothing is drawn by hand and nothing is committed (architecture 6.5).
//
// Every model is scaled to its kind's foot in world.FootOf and tested to stay
// inside it in every pose, because a swing poking into a wall is itself a
// ghost. Build refuses to return a model that leaves its foot.
//
// A model stands on the origin, Y up, facing +Z, in units of 32 px. It is
// one mesh of one primitive (one Tetra3D mesh part) with vertex colours
// named for Tetra3D, skinned by one skin of at most two joints a vertex,
// with linear keyframes at 30 a second. The .glb puts child nodes before
// parents, as Tetra3D v0.18.0's loader needs. There are no textures yet;
// when there are, v must be flipped and they get no mipmaps.
//
// M1 builds a capsule figure for every kind (legs, torso, arms and head,
// 7 joints, clips idle and walk); the real 社畜, minions and creatures
// replace its geometry in M2 and M4 on the same writer, posing and tests.
//
// It is pure (no Ebitengine, no Tetra3D): Pose skins on the CPU from the
// bytes so the tests can check every clip without a GPU.
package models
