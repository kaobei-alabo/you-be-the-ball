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
// What it builds (M3, the night office district of map.md): the ground
// painted texel by texel from the Walk mask (asphalt lanes with their
// lines, zebra crossings at the alley mouths, yellow 宵夜街 bricks, worn
// alleys, stone plazas, courtyard tiles in the camps, the roundabout's
// rings; a cool or warm cast per half) with the night painted on (lamp
// pools, shop light, lanterns, neon; light.go); every lot as a pavement
// slab with kerbs painted in its half's colour and a block on it, shops at
// street level, offices above with lit and dark windows, stepped back
// where the height rule (tiers.go) asks, and a roof with a parapet, tanks,
// air conditioners and tin additions (lots.go, facade.go, roof.go); the
// 14 game buildings as glass or brick blocks with their names, team trim
// and the red 總公司's pie, in four damage states, and the 總公司 collapse
// (gamebld.go, collapse.go); every world prop (props.go, signs.go,
// overhead.go); sign text in an atlas (atlas.go); a dark skirt round the
// map; the height grid and the minimap.
//
// Tetra3D draws the triangles of one batch without depth-testing them
// against each other, so every batch is laid out in a painter's order that
// holds for every game camera (piece.go), and props are batched apart from
// the blocks so that the two are depth-tested against each other.
//
// It is pure (no Ebitengine, no Tetra3D) so it can run off the game
// goroutine and in plain tests; package scene3d uploads its output. See
// Scene for the texture, winding and source conventions scene3d relies on.
package worldgen
