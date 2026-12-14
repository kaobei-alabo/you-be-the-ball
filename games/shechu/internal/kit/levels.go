package kit

// XPCum is the experience a 社畜 needs in all to reach each level, 1 to 8.
var XPCum = [8]int{0, 100, 220, 360, 520, 700, 900, 1120}

// LevelOf is the level that xp experience gives, 1 to 8.
func LevelOf(xp int) int {
	lvl := 1
	for i, need := range XPCum {
		if xp >= need {
			lvl = i + 1
		}
	}
	return lvl
}
