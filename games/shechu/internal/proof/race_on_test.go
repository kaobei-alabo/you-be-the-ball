//go:build race

package proof

// raceOn: built with -race, which inlines differently, so the compiler
// fuses other multiply-adds and float sums may end a bit apart: the
// golden replay's hash is only for plain builds.
const raceOn = true
