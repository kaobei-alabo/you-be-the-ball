package world

// CampKind is which of the four neutral camps a camp is.
type CampKind uint8

const (
	CampCopier CampKind = iota
	CampMugs
	CampMeeting
	CampClock
)

// Camp is a neutral camp of map.md section 6: where its creatures stand,
// the shapes it counts as its area, and how far they chase.
type Camp struct {
	Kind    CampKind
	Half    Team
	Home    Pt
	Area    []int // shape indexes
	Leash   float64
	Members []BodyKind
}

// campTable is the blue-half camps of map.md section 6 with their areas
// (clearing plus the alleys onto it). Red's are the twins. The clocks are
// shared and stand on the 宵夜街 line: 南夜市廣場 counts as blue's half,
// 北夜市廣場 as red's (map.md's table), and each one's area is its circle.
var campTable = []struct {
	kind    CampKind
	x, y    int32
	area    []string
	members []BodyKind
	leash   float64
}{
	{CampCopier, 672, 400, []string{"通宵影印室", "抽菸弄", "打卡弄", "影印巷"}, []BodyKind{KindCopier}, CampLeash},
	{CampMugs, 1248, 976, []string{"慣老闆茶水間", "零食弄", "插座巷", "請假弄"}, []BodyKind{KindMug, KindMug, KindMug}, CampLeash},
	{CampMeeting, 544, 712, []string{"大會議室", "便當弄", "外送弄", "影印巷"}, []BodyKind{KindBoard, KindNote, KindNote}, CampLeash},
	{CampClock, 1552, 992, []string{"南夜市廣場"}, []BodyKind{KindClock}, 0},
}

// camps is the camp table, twins adjacent (blue, red): copier, mugs,
// meeting, clock.
func camps(ss []Shape) [8]Camp {
	var out [8]Camp
	for k, c := range campTable {
		blue := Camp{Kind: c.kind, Half: TeamBlue, Home: pxPt(c.x, c.y), Leash: c.leash, Members: c.members}
		red := blue
		red.Half, red.Home = TeamRed, blue.Home.Mirror()
		for _, name := range c.area {
			i := shapeIndex(ss, name)
			blue.Area = append(blue.Area, i)
			if i >= 0 {
				red.Area = append(red.Area, ss[i].Twin)
			} else {
				red.Area = append(red.Area, -1)
			}
		}
		out[2*k], out[2*k+1] = blue, red
	}
	return out
}

// InCampArea is whether p is inside camp c's area (the idle-camp aim rule
// and the camp's waits).
func (w *World) InCampArea(c int, p Pt) bool {
	for _, i := range w.Camps[c].Area {
		if i >= 0 && w.Shapes[i].Contains(p) {
			return true
		}
	}
	return false
}
