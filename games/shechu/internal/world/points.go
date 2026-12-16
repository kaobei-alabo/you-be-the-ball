package world

// Respawn points of map.md section 8, blue then red.
var respawns = [2]Pt{
	{296 * Sub, 1144 * Sub},
	{2264 * Sub, 296 * Sub},
}

// Wave slot numbers (architecture 0, item 21, and question 14; map.md
// section 5). A wave appears at its 總公司's door and walks out: the
// 工讀生 28 px behind the two 派遣人員, who walk side by side ±20 px
// across. The door spots are M1's d = 100 and 128: the same d on all three
// lanes, so the walk out is the same length everywhere. 中路 leaves the box
// on a diagonal and is the tightest: the smallest common door that keeps
// every foot off the box is d = 91, where its 工讀生's foot touches the
// box's east edge; at d = 100 that foot is 6.75 px clear (上路 16, 下路 36)
// (TestDoorSpots). A minion is "on its way out"
// until it has walked WaveShift px along its lane, to the clear line at
// d = 293 (工讀生) and 321 (派遣人員): where waves appeared before
// 2026-12-16, out of the reach of anyone attacking the 總公司.
const (
	// WaveShift is how far along its lane a minion walks out before it is
	// an ordinary minion, px: the smallest whole number that puts every
	// minion reaching its clear line more than the longest 社畜 reach
	// (190 px, 工程師 under 通宵加班) from anyone standing at its 總公司
	// box (sim's TestWavesClearOutOfReach).
	WaveShift = 193
	// DoorTempD and DoorDispatchD are the door spots' distances along the
	// lane, px.
	DoorTempD     = 100
	DoorDispatchD = 128
	// ClearTempD and ClearDispatchD are the clear line, px along the lane.
	ClearTempD     = DoorTempD + WaveShift
	ClearDispatchD = DoorDispatchD + WaveShift
	slotAcross     = 20
)

// Slot indexes of a wave, in WaveSlots order.
const (
	SlotDispatchL = iota // 派遣人員, left of travel
	SlotDispatchR        // 派遣人員, right of travel
	SlotTemp             // 工讀生
)

// waveSlots is where each wave appears, the door spots: team, lane, slot
// (派遣 L, 派遣 R, 工讀生).
func waveSlots(w *World) [2][3][3]Pt { return slotsAt(w, DoorTempD, DoorDispatchD) }

// clearSlots is the same formation at the clear line: where a wave that
// walked out undisturbed stands the tick it becomes ordinary.
func clearSlots(w *World) [2][3][3]Pt { return slotsAt(w, ClearTempD, ClearDispatchD) }

// slotsAt is the wave formation with the 工讀生 at dTemp and the 派遣人員
// at dDispatch along each lane. Blue's are measured along the lanes; red's
// are blue's twins (blue's 上路 slots mirror onto red's 下路), so the two
// are exactly symmetric whatever the rounding.
func slotsAt(w *World, dTemp, dDispatch float64) [2][3][3]Pt {
	var s [2][3][3]Pt
	for l := range w.Lanes {
		ln := &w.Lanes[l]
		s[TeamBlue][l][SlotDispatchL] = ln.Offset(dDispatch, -slotAcross)
		s[TeamBlue][l][SlotDispatchR] = ln.Offset(dDispatch, slotAcross)
		s[TeamBlue][l][SlotTemp] = ln.Offset(dTemp, 0)
	}
	for l := range w.Lanes {
		for k := range 3 {
			s[TeamRed][twinLane(int8(l))][k] = s[TeamBlue][l][k].Mirror()
		}
	}
	return s
}

// ClearD is how far along its lane a minion of kind k must walk before it
// is an ordinary minion: the clear line for its slot.
func ClearD(k BodyKind) float64 {
	if k == KindTemp {
		return ClearTempD
	}
	return ClearDispatchD
}
