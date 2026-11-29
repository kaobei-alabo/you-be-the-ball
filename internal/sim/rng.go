package sim

import "math/rand/v2"

// RNG is a deterministic random source stored by value inside State, so
// cloning a State also forks its random stream.
type RNG struct{ pcg rand.PCG }

// NewRNG seeds a new generator.
func NewRNG(seed uint64) RNG {
	return RNG{pcg: *rand.NewPCG(seed, seed^0x9E3779B97F4A7C15)}
}

// Uint64 returns the next raw value.
func (r *RNG) Uint64() uint64 { return r.pcg.Uint64() }

// Float64 returns a value in [0, 1).
func (r *RNG) Float64() float64 { return float64(r.Uint64()>>11) / (1 << 53) }

// IntN returns a value in [0, n). It panics if n <= 0.
func (r *RNG) IntN(n int) int {
	if n <= 0 {
		panic("sim: RNG.IntN called with n <= 0")
	}
	return int(r.Uint64() % uint64(n))
}

// Range returns a value in [lo, hi).
func (r *RNG) Range(lo, hi float64) float64 { return lo + r.Float64()*(hi-lo) }
