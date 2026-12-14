// Package kit is the 14 社畜 and their 42 abilities as data (design.md,
// architecture 4.7): stats, attacks, passives and ability rows that one
// interpreter in package sim runs. Keeping the kit as rows rather than code
// lets a test pin every row's set of operations, so a gap fails the build
// instead of showing up in play.
//
// kit uses the standard library only.
package kit
