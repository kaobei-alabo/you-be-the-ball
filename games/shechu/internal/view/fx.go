package view

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The effects a Frame carries: shots and ability pieces flying above head
// height (Shots), flat pieces painted on the ground (Zones), 2D text and
// icon stamps drawn at a projected point (Stamps). Every 3D piece names an
// effect mesh of fxmesh.go and a pose, and the effect-mesh rule
// (architecture 3.5) holds for every pose a recipe can produce: on walkable
// ground a piece is either flat (≤ FxDecalMaxH) or flying (≥ FxFlyMinH), so
// no effect can look like a solid standing on the ground.

// Shot is a shot in flight, homing on its target's drawn point, or (Mesh
// set) a flying piece of an ability: a frying pan, a pie, a 「查」 stamp.
type Shot struct {
	Kind    uint8      // the event's sim ShotKind: ShotFromHero, ShotFromBldg or ShotFromMinion
	Team    world.Team // the shooter's
	Char    int8       // the shooting 社畜, or -1
	X, Y, H float64    // where it is now: map px, units above the ground
	TX, TY  float64    // where it is going (the target's drawn point)
	Apex    float64    // the top of its arc, units
	T       float32    // seconds since it left, for a tumble

	// An ability's flying piece: its mesh (MeshNone for a plain shot) and
	// the rest of its pose (X, Y and H above are its origin).
	Mesh MeshID
	Pose FxPose
}

// The values of Shot.Kind (sim's ShotKind, which view may not import).
const (
	ShotFromHero    uint8 = iota
	ShotFromBldg          // a building's
	ShotFromMinion        // a 工讀生's throw
	ShotFromAbility       // an ability's flying thing (稽核's 「查」 seal)
	ShotFromPan           // a frying pan 甩鍋 throws back
)

// ShotMesh is the effect mesh a shot of kind flies as when it is not a
// plain sheet of paper: 甩鍋's pan, 列管's seal, 觸及率's post, and since
// M4 each ranged 社畜's normal attack as design.md has it (a pixel bug, a
// receipt, a blob of paint …); MeshNone for the rest.
func ShotMesh(kind uint8, char int8) MeshID {
	switch {
	case kind == ShotFromPan:
		return MeshPan
	case kind == ShotFromAbility && char == int8(kit.CharAuditor):
		return MeshSeal
	case kind == ShotFromAbility && char == int8(kit.CharMarketing):
		return MeshPost
	case kind == ShotFromHero && char >= 0 && int(char) < len(attackMesh):
		return attackMesh[char]
	}
	return MeshNone
}

// attackMesh is each 社畜's normal attack shot, by CharID (the melee six
// throw nothing).
var attackMesh = [kit.NChars]MeshID{
	kit.CharEngineer: MeshBug, kit.CharAccount: MeshPaper, kit.CharDesigner: MeshPaint, kit.CharHR: MeshPlane,
	kit.CharPM: MeshNote, kit.CharLegal: MeshLetter, kit.CharMarketing: MeshHeart, kit.CharSecretary: MeshFolder,
}

// Zone is a flat piece of an effect on the ground (a ring, a puddle, a
// streak): a decal mesh in its pose, tinted Col (vertex colours × Col).
type Zone struct {
	Mesh MeshID
	Pose FxPose
	Col  color.NRGBA
}

// Outline is a dashed range outline.
type Outline struct {
	X, Y, R float64
}

// Stamp is a 2D text effect drawn at a projected point (「退」, 「查」,
// 「錄音中」, 「乾杯！」 …), in its colour, fading with Alpha.
type Stamp struct {
	Text    string
	X, Y, H float64
	Alpha   float32
	Col     color.NRGBA
	Big     bool // twice the size: the ability's own shout
	Small   bool // the small font: words printed on a sign
}

// Number is a damage or heal number.
type Number struct {
	N       int32
	X, Y, H float64
	Heal    bool
	Alpha   float32
}

// FxV is a point of an effect mesh, in units: X east, Y up, Z south.
type FxV struct{ X, Y, Z float32 }

// FxPose is where an effect piece is and how it is turned and sized. A mesh
// vertex v lands at Apply(v): scaled by (SX, SY, SZ), spun by Spin about
// its own up axis, leaned by Tilt about its east axis (positive leans its
// top toward the camera, which is always south), turned by Yaw about the
// world's up axis (0 east, π/2 north, as Unit.Yaw), then moved to map
// point (X, Y) at H units above the ground. Alpha fades it (decals only:
// a flying piece shrinks away instead, so it stays opaque).
type FxPose struct {
	X, Y, H         float64 // map px, units
	Yaw, Tilt, Spin float32 // radians
	SX, SY, SZ      float32
	Alpha           float32
}

// Basis is the pose's rotation as the images of the mesh's own X, Y and Z
// axes (unit vectors, no scale): scene3d builds Tetra3D's row-major matrix
// from it, so the drawing and Apply cannot disagree.
func (p FxPose) Basis() [3]FxV {
	cy, sy := cosSin(p.Yaw)
	ct, st := cosSin(p.Tilt)
	cs, ss := cosSin(p.Spin)
	// Spin about Y, then Tilt about X, then Yaw about Y, each right-handed
	// (a positive turn about Y takes +X toward −Z, north).
	rot := func(v FxV) FxV {
		v = FxV{v.X*cs + v.Z*ss, v.Y, -v.X*ss + v.Z*cs}
		v = FxV{v.X, v.Y*ct - v.Z*st, v.Y*st + v.Z*ct}
		return FxV{v.X*cy + v.Z*sy, v.Y, -v.X*sy + v.Z*cy}
	}
	return [3]FxV{rot(FxV{1, 0, 0}), rot(FxV{0, 1, 0}), rot(FxV{0, 0, 1})}
}

// Apply is where mesh vertex v is drawn in the world, in units relative to
// the map's 3D origin (architecture 2.2: X = px/32 − 40, Z = py/32 − 22.5).
func (p FxPose) Apply(v FxV) FxV {
	b := p.Basis()
	x, y, z := v.X*p.SX, v.Y*p.SY, v.Z*p.SZ
	ox, oz := world.ToUnits(world.PX(p.X, p.Y))
	return FxV{
		X: float32(ox) + x*b[0].X + y*b[1].X + z*b[2].X,
		Y: float32(p.H) + x*b[0].Y + y*b[1].Y + z*b[2].Y,
		Z: float32(oz) + x*b[0].Z + y*b[1].Z + z*b[2].Z,
	}
}

// cosSin is the cosine and sine of a, in float32.
func cosSin(a float32) (float32, float32) {
	s, c := math.Sincos(float64(a))
	return float32(c), float32(s)
}

// Flat is a decal's pose: at map point (x, y), r px across its mesh's unit
// radius, turned by yaw, at alpha.
func Flat(x, y, r float64, yaw, alpha float32) FxPose {
	s := float32(r / world.PxPerUnit)
	return FxPose{X: x, Y: y, Yaw: yaw, SX: s, SY: 1, SZ: s, Alpha: alpha}
}

// YawOf is the yaw that points a mesh's +X from map point a toward b.
func YawOf(ax, ay, bx, by float64) float32 {
	return float32(math.Atan2(-(by - ay), bx-ax))
}
