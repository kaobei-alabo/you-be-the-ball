package world

// Tier is a building's rank in its lane.
type Tier uint8

const (
	TierOffice Tier = iota // 營業所
	TierBranch             // 分公司
	TierHQ                 // 總公司
)

// The side of a building box that faces its lane, for Building.Face. The
// art puts the entrance and the sign there.
const (
	FaceNorth uint8 = iota
	FaceEast
	FaceSouth
	FaceWest
)

// mirrorFace is the side a face becomes after half a turn.
func mirrorFace(f uint8) uint8 { return (f + 2) % 4 }

// Building is one of the 14 buildings of map.md section 4. Its box is
// closed in both masks for the whole match, ruins included.
type Building struct {
	ID    uint8
	Team  Team
	Lane  int8 // -1 for a 總公司
	Tier  Tier
	Name  string
	Box   Box
	Face  uint8   // side toward its lane: FaceNorth …
	Range float64 // px, from the box edge
}

// NBuildings is how many buildings each team has.
const NBuildings = 7

// HQ is the index in World.Buildings of a team's 總公司.
func HQ(t Team) int { return int(t)*NBuildings + NBuildings - 1 }

// blueBuildings is map.md's table for blue, in picture order: 上 營/分,
// 中 營/分, 下 營/分, 總. Red's are their twins (buildings()).
var blueBuildings = [NBuildings]struct {
	lane           int8
	tier           Tier
	name, twin     string
	x0, y0, x1, y1 int32
	face           uint8
}{
	{LaneTop, TierOffice, "慣老闆 責任制路營業所", "大餅 共體時艱路營業所", 256, 256, 320, 352, FaceWest},
	{LaneTop, TierBranch, "慣老闆 北區分公司", "大餅 南區分公司", 256, 608, 328, 720, FaceWest},
	{LaneMid, TierOffice, "慣老闆 爆肝大道營業所", "大餅 爆肝大道營業所", 864, 800, 928, 896, FaceEast},
	{LaneMid, TierBranch, "慣老闆 中區分公司", "大餅 中區分公司", 672, 784, 744, 896, FaceSouth},
	{LaneBot, TierOffice, "慣老闆 共體時艱路營業所", "大餅 責任制路營業所", 1144, 1088, 1208, 1184, FaceSouth},
	{LaneBot, TierBranch, "慣老闆 南區分公司", "大餅 北區分公司", 740, 1072, 812, 1184, FaceSouth},
	{-1, TierHQ, "慣老闆科技總部", "大餅文化傳媒總部", 124, 1192, 228, 1336, FaceEast},
}

// buildings is the building table, in World.Buildings order: blue's seven,
// then red's seven, red i being the twin of blue i. A twin stands on the
// other lane of the pair (blue's 上路 building mirrors onto 下路).
func buildings() [14]Building {
	var out [14]Building
	for i, b := range blueBuildings {
		rng := float64(BuildingRange)
		if b.tier == TierHQ {
			rng = HQRange
		}
		blue := Building{ID: uint8(i), Team: TeamBlue, Lane: b.lane, Tier: b.tier, Name: b.name,
			Box: pxBox(b.x0, b.y0, b.x1, b.y1), Face: b.face, Range: rng}
		red := blue
		red.ID, red.Team, red.Name = uint8(i+NBuildings), TeamRed, b.twin
		red.Lane, red.Box, red.Face = twinLane(b.lane), blue.Box.Mirror(), mirrorFace(b.face)
		out[i], out[i+NBuildings] = blue, red
	}
	return out
}

// twinLane is the lane a thing on lane l mirrors onto: 上路 and 下路 swap,
// 中路 is its own twin, -1 stays -1.
func twinLane(l int8) int8 {
	if l < 0 || l == LaneMid {
		return l
	}
	return LaneBot - l
}

// Prereq is the buildings whose fall opens building i to damage (map.md
// section 4, unlock order): none for a 營業所, which can always be hurt; its
// lane's 營業所 for a 分公司; any one of its team's three 分公司 for a 總公司
// (or 15:00, which is the rules' business).
func (w *World) Prereq(i int) []int {
	b := &w.Buildings[i]
	var out []int
	for j := range w.Buildings {
		o := &w.Buildings[j]
		if o.Team != b.Team {
			continue
		}
		switch {
		case b.Tier == TierBranch && o.Tier == TierOffice && o.Lane == b.Lane,
			b.Tier == TierHQ && o.Tier == TierBranch:
			out = append(out, j)
		}
	}
	return out
}
