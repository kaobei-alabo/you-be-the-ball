package world

// Respawn points of map.md section 8, blue then red.
var respawns = [2]Pt{
	{296 * Sub, 1144 * Sub},
	{2264 * Sub, 296 * Sub},
}

// Wave slot numbers (architecture 0, item 21, and question 14): the
// 工讀生 28 px behind the two 派遣人員, who stand side by side ±20 px
// across, all WaveShift px further along the lane than M1's d = 100 and
// 128 (map.md's "工讀生 28 px behind" at the box's door put one 上路 slot
// inside the 總公司 box; at d = 100 a fresh wave stood inside the reach of
// anyone attacking the 總公司, and the nearest-target aim made it soak
// every blow). So the 工讀生 appears at d = 293, the 派遣人員 at d = 321.
const (
	// WaveShift is how much further along its lane than M1's slots a wave
	// appears, px: the smallest whole number that puts every fresh wave
	// more than the longest 社畜 reach (190 px, 工程師 under 通宵加班) from
	// anyone standing at its 總公司 box (sim's TestWavesAppearOutOfReach).
	WaveShift     = 193
	slotTempD     = 100 + WaveShift
	slotDispatchD = 128 + WaveShift
	slotAcross    = 20
)

// Slot indexes of a wave, in WaveSlots order.
const (
	SlotDispatchL = iota // 派遣人員, left of travel
	SlotDispatchR        // 派遣人員, right of travel
	SlotTemp             // 工讀生
)

// waveSlots is where each wave starts: team, lane, slot (派遣 L, 派遣 R,
// 工讀生). Blue's are measured along the lanes; red's are blue's twins
// (blue's 上路 slots mirror onto red's 下路), so the two are exactly
// symmetric whatever the rounding.
func waveSlots(w *World) [2][3][3]Pt {
	var s [2][3][3]Pt
	for l := range w.Lanes {
		ln := &w.Lanes[l]
		s[TeamBlue][l][SlotDispatchL] = ln.Offset(slotDispatchD, -slotAcross)
		s[TeamBlue][l][SlotDispatchR] = ln.Offset(slotDispatchD, slotAcross)
		s[TeamBlue][l][SlotTemp] = ln.Offset(slotTempD, 0)
	}
	for l := range w.Lanes {
		for k := range 3 {
			s[TeamRed][twinLane(int8(l))][k] = s[TeamBlue][l][k].Mirror()
		}
	}
	return s
}
