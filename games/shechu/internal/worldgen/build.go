package worldgen

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"image"
	"math"

	"golang.org/x/image/font"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Scene is the whole static world, ready for scene3d to upload.
//
// Textures: a Ground mesh (Class Ground) shows Ground[Src.Index], with UVs
// in image coordinates (u right, v down, (0, 0) the top-left corner of the
// image); every other mesh shows Atlas, multiplied by its vertex colours:
// a plain mesh samples the atlas's white corner (whiteUV), a sign its text
// with white vertices. Without Options.Font12 the signs are plain boards
// and the atlas only its white corner. Vertex colours may carry alpha;
// Decal meshes are drawn blended (M3 makes none: flat props are painted
// into the ground).
//
// Meshes are the ground, then batch after batch (by Chunk and draw layer),
// each batch in its painter's order (piece.go): scene3d must keep this
// order when it merges a batch.
type Scene struct {
	Meshes    []Mesh // the ground, then every batch in its painter's order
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
	Font12  []byte // ui.Fonts' 12 px Fusion Pixel (ui.FontFile), for sign text; empty: plain boards
	Level   int    // 1 = the shipped level (the only one)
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
	var face font.Face
	if len(o.Font12) > 0 {
		f, err := signFace(o.Font12)
		if err != nil {
			return nil, err
		}
		face = f
	}
	looks := newCellLooks(w)
	s := &Scene{}
	images := func() {
		s.Ground = paintGround(w, looks)
		s.Minimap = paintMinimap(w, looks)
	}
	done := make(chan struct{})
	if o.Workers >= 2 {
		go func() { images(); close(done) }()
	}
	atl := newAtlas(face)
	buildMeshes(w, s, atl)
	s.Atlas = atl.img
	if o.Workers >= 2 {
		<-done
	} else {
		images()
	}
	return s, s.validate()
}

// buildMeshes makes every mesh of the scene, the buildings, the collapses,
// the height grid and the culling data. The blocks, kerbs and skirt are
// pieces in region chunks, the props pieces in prop chunks (chunk.go), and
// each chunk's pieces are laid out in the painter's order (piece.go).
func buildMeshes(w *world.World, s *Scene, atl *atlas) {
	gap := newNorthGap(&w.Masks[world.LayerWalk])
	var ps []*piece
	ps = append(ps, lotPieces(w, gap, atl)...)
	ps = append(ps, kerbPieces(w, newCoverage(w))...)
	ps = append(ps, skirtPieces(atl)...)
	for _, p := range ps {
		p.key = chunkOf(unitX((p.x0+p.x1)/2), unitZ((p.y0+p.y1)/2))
	}
	ps = append(ps, propPieces(w, atl)...)
	s.Meshes = append(groundMeshes(), emitBatches(ps)...)
	for i := range s.Meshes {
		if s.Meshes[i].Class == ClassGround {
			setChunk(&s.Meshes[i])
		}
		switch s.Meshes[i].Src.Kind {
		case SrcLot:
			s.Stats.Lots++
		case SrcGround:
			if s.Meshes[i].Class == ClassSolid {
				s.Stats.Kerbs++
			}
		case SrcProp:
			s.Stats.Props++
		}
	}
	var tall []Mesh
	for i := range w.Buildings {
		s.Buildings[i] = buildingMeshes(w, i, gap, atl)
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
