package worldgen

import "image/color"

// V3 is a 3D position in units (Y up).
type V3 struct{ X, Y, Z float32 }

// Class is the rule a mesh obeys against walkable ground.
type Class uint8

const (
	ClassGround   Class = iota // every vertex at Y ≤ 0.05
	ClassDecal                 // the same, drawn over ground
	ClassSolid                 // below ClearHeight, inside its Source's footprint
	ClassOverhead              // every vertex at Y ≥ ClearHeight
	ClassSkirt                 // outside the map
)

// Layer is which draw layer a mesh goes in.
type Layer uint8

const (
	LayerGround Layer = iota
	LayerSolid
	LayerTop
)

// SourceKind is what in world a mesh was built from. A landmark is drawn
// only through its props: SrcProp.
type SourceKind uint8

const (
	SrcGround SourceKind = iota
	SrcLot
	SrcBuilding
	SrcObstacle
	SrcProp
	SrcSkirt
)

// Source names the world item a mesh was built from (its index in the
// World's list of that kind).
type Source struct {
	Kind  SourceKind
	Index uint16
}

// Mesh is one static mesh with vertex colours.
type Mesh struct {
	Name  string
	Class Class
	Layer Layer
	Src   Source
	Chunk int
	Pos   []V3
	UV    [][2]float32
	Col   []color.NRGBA
	Idx   []uint16
}

// BuildingMeshes are the four damage states of a building. Every mesh in
// every state is Class Solid with Src = the building, and the class test
// runs over all four.
type BuildingMeshes struct{ Intact, Hurt, Low, Ruin []Mesh }
