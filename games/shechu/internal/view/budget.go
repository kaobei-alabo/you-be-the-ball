package view

// The effect budget (architecture 6.6: ≤ 600 alpha triangles of effects in
// a frame). The 社畜's own effects are held to it by TestEffectBudget at
// their worst (576); the camps' looks and the range outline come on top
// of them, so a camp fight next to the heaviest teamfight would pass it.
// keepBudget therefore gives way in a fixed order once a frame is over:
// first the range outline, then the camps' lasting looks (idle markers,
// the jam's ring, the notes' links), then the camps' event looks (their
// hits, the clock's warning and ring), newest first. The 社畜's effects
// are never dropped: they are what a player must read to play.

// FxAlphaBudget is the most alpha (decal) triangles a frame's effects draw.
const FxAlphaBudget = 600

// keepBudget trims f.Zones to FxAlphaBudget triangles in the order above.
// lasting is the index of the first zone of the camps' lasting looks
// (everything from it on is that or the outline).
func (s *fxState) keepBudget(f *Frame, lasting int) {
	ms := Meshes()
	total := 0
	for _, z := range f.Zones {
		total += ms[z.Mesh].Tris()
	}
	if total <= FxAlphaBudget {
		return
	}
	drop := make([]bool, len(f.Zones)) // rare: only a frame over budget allocates
	cut := func(i int) bool {
		if drop[i] {
			return total <= FxAlphaBudget
		}
		drop[i], total = true, total-ms[f.Zones[i].Mesh].Tris()
		return total <= FxAlphaBudget
	}
	done := false
	for i := len(f.Zones) - 1; i >= lasting && !done; i-- {
		if isRangeMesh(f.Zones[i].Mesh) {
			done = cut(i)
		}
	}
	for i := len(f.Zones) - 1; i >= lasting && !done; i-- {
		done = cut(i)
	}
	for k := len(s.campZ) - 1; k >= 0 && !done; k-- {
		if i := s.campZ[k]; i < lasting {
			done = cut(i)
		}
	}
	n := 0
	for i, z := range f.Zones {
		if !drop[i] {
			f.Zones[n] = z
			n++
		}
	}
	f.Zones = f.Zones[:n]
	if !hasRange(f) {
		f.Outlines = f.Outlines[:0]
	}
}

// isRangeMesh is whether m is a building's range outline.
func isRangeMesh(m MeshID) bool { return m >= MeshRange0 && m <= MeshRange2 }

// hasRange is whether a range outline is among f's zones.
func hasRange(f *Frame) bool {
	for _, z := range f.Zones {
		if isRangeMesh(z.Mesh) {
			return true
		}
	}
	return false
}

// isCampRecipe is whether rec is one of the camps' looks.
func isCampRecipe(rec *FxRecipe) bool {
	for _, c := range campRecipes {
		if c == rec {
			return true
		}
	}
	return false
}
