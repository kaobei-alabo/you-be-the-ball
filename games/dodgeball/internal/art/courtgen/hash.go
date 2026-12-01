// Ported from pokesurvivor (js/core/util.js, G.U.hash), PolyForm Noncommercial
// License 1.0.0. Required Notice: Copyright 2026 JPTER78
// (https://github.com/JPTER78/pokesurvivor)

package courtgen

// seed fixes the court's pseudo-random details: the background is the same
// on every run and every machine.
const seed = 0x4d41

// noise is a deterministic 2D integer hash mapped to [0,1): the same
// Math.imul-based mix pokesurvivor uses to bake its map identically each time.
func noise(x, y, s int) float64 {
	h := uint32(int32(x))*374761393 ^ uint32(int32(y))*668265263 ^ uint32(int32(s+seed))*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / 4294967296
}
