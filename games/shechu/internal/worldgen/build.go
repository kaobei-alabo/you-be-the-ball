package worldgen

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"image"
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Scene is the whole static world, ready for scene3d to upload.
//
// Textures: a Ground mesh (Class Ground) shows Ground[Src.Index], with UVs
// in image coordinates (u right, v down, (0, 0) the top-left corner of the
// image); every other mesh shows Atlas, which in M1 is plain white, so its
// look is its vertex colours. Vertex colours may carry alpha (light pools,
// painted bays): Decal meshes are drawn blended.
type Scene struct {
	Meshes    []Mesh // ground, lots, kerbs, props, skirt, in that order
	Buildings [14]BuildingMeshes
	Collapse  [2]Collapse // blue, red 總公司
	Atlas     *image.NRGBA
	Ground    [4]*image.NRGBA // 2x2 tiles: north-west, north-east, south-west, south-east
	Heights   HeightGrid      // Solid and Overhead tops, intact buildings included
	Minimap   *image.NRGBA
	Stats     Stats

	chunks []chunkBox // TrianglesInView's culling data, filled by Build
}

// Stats counts what Build made, for budgets and cmd/shechu3d.
type Stats struct {
	Meshes, Tris, Verts int // Scene.Meshes plus the intact buildings
	Lots, Kerbs, Props  int // meshes of each kind
}

// Options are Build's inputs besides the world.
type Options struct {
	Font12  []byte // ui.Fonts' 12 px Fusion Pixel, for sign text (unused by the M1 blockout)
	Level   int    // 1 = the shipped level; M1 builds the blockout whatever it is
	Workers int    // 1 or 2 (architecture 6.1); 0 means 1
}

// Build makes the static world from w, its only source of geometry. It is
// deterministic for any Workers (the two halves of the work are
// independent and joined in a fixed order) and must never run on the game
// goroutine.
func Build(w *world.World, o Options) (*Scene, error) {
	if w == nil || len(w.Lots) == 0 {
		return nil, errors.New("worldgen: no world to build from")
	}
	looks := newCellLooks(w)
	s := &Scene{}
	images := func() {
		s.Ground = paintGround(w, looks)
		s.Minimap = paintMinimap(w, looks)
		s.Atlas = plainAtlas()
	}
	done := make(chan struct{})
	if o.Workers >= 2 {
		go func() { images(); close(done) }()
	}
	buildMeshes(w, s)
	if o.Workers >= 2 {
		<-done
	} else {
		images()
	}
	return s, s.validate()
}

// buildMeshes makes every mesh of the scene, the buildings, the collapses,
// the height grid and the culling data.
func buildMeshes(w *world.World, s *Scene) {
	gap := newNorthGap(&w.Masks[world.LayerWalk])
	lots := lotMeshes(w, gap)
	kerbs := kerbMeshes(w, newCoverage(w))
	props := propMeshes(w)
	s.Meshes = append(append(append(append(groundMeshes(), lots...), kerbs...), props...), skirtMeshes()...)
	s.Stats.Lots, s.Stats.Kerbs, s.Stats.Props = len(lots), len(kerbs), len(props)
	// Ground and skirt pieces are cut to one chunk each, so for them too
	// the middle of the bounds names the chunk.
	for i := range s.Meshes {
		setChunk(&s.Meshes[i])
	}
	var tall []Mesh
	for i := range w.Buildings {
		s.Buildings[i] = buildingMeshes(w, i, gap)
		for _, st := range []*[]Mesh{&s.Buildings[i].Intact, &s.Buildings[i].Hurt, &s.Buildings[i].Low, &s.Buildings[i].Ruin} {
			for k := range *st {
				setChunk(&(*st)[k])
			}
		}
		tall = append(tall, s.Buildings[i].Intact...)
	}
	for t := range 2 {
		h := world.HQ(world.Team(t))
		s.Collapse[t] = newCollapse(s.Buildings[h].Intact, w.Buildings[h].Box)
	}
	keep := func(c Class) bool { return c == ClassSolid || c == ClassOverhead }
	s.Heights = Raster(append(tall, s.Meshes...), keep, HeightsCellPx)
	s.chunks = chunkBoxes(s)
	for _, m := range append(tall, s.Meshes...) {
		s.Stats.Meshes++
		s.Stats.Tris += m.tris()
		s.Stats.Verts += len(m.Pos)
	}
}

// plainAtlas is M1's atlas: white, so vertex colours show as they are.
func plainAtlas() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, AtlasSize, AtlasSize))
	for y := range AtlasSize {
		for x := range AtlasSize {
			img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	return img
}

// validate refuses a scene scene3d could not upload: a mesh with more
// vertices than uint16 indexes reach, or with ragged arrays.
func (s *Scene) validate() error {
	check := func(m *Mesh) error {
		if len(m.Pos) > math.MaxUint16+1 || len(m.UV) != len(m.Pos) || len(m.Col) != len(m.Pos) || len(m.Idx)%3 != 0 {
			return fmt.Errorf("worldgen: mesh %s is malformed (%d vertices)", m.Name, len(m.Pos))
		}
		return nil
	}
	for i := range s.Meshes {
		if err := check(&s.Meshes[i]); err != nil {
			return err
		}
	}
	for i := range s.Buildings {
		for _, st := range s.Buildings[i].states() {
			for k := range st {
				if err := check(&st[k]); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// states is the four states in order.
func (b *BuildingMeshes) states() [4][]Mesh { return [4][]Mesh{b.Intact, b.Hurt, b.Low, b.Ruin} }

// Hash is a SHA-256 over the scene: every mesh, image and number, for the
// determinism tests.
func (s *Scene) Hash() [32]byte {
	h := sha256.New()
	for i := range s.Meshes {
		hashMesh(h, &s.Meshes[i])
	}
	for i := range s.Buildings {
		for _, st := range s.Buildings[i].states() {
			for k := range st {
				hashMesh(h, &st[k])
			}
		}
	}
	for i := range s.Collapse {
		hashV3(h, s.Collapse[i].Sample(s.Collapse[i].Dur/2, nil))
	}
	for _, img := range append([]*image.NRGBA{s.Atlas, s.Minimap}, s.Ground[:]...) {
		if img != nil {
			h.Write(img.Pix)
		}
	}
	for _, t := range s.Heights.Top {
		binary.Write(h, binary.LittleEndian, math.Float32bits(t))
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func hashMesh(h hash.Hash, m *Mesh) {
	fmt.Fprintf(h, "%s|%d|%d|%d|%d|%d|", m.Name, m.Class, m.Layer, m.Src.Kind, m.Src.Index, m.Chunk)
	hashV3(h, m.Pos)
	for k := range m.UV {
		binary.Write(h, binary.LittleEndian, m.UV[k])
		binary.Write(h, binary.LittleEndian, [4]uint8{m.Col[k].R, m.Col[k].G, m.Col[k].B, m.Col[k].A})
	}
	binary.Write(h, binary.LittleEndian, m.Idx)
}

func hashV3(h hash.Hash, ps []V3) {
	for _, p := range ps {
		binary.Write(h, binary.LittleEndian, [3]float32{p.X, p.Y, p.Z})
	}
}
