// Package bot is 社畜亂打's computer player, for the practice mode: one
// person and up to five computer seats.
//
// A computer player is fair. It sees only the Picture the host sends to
// every guest (plus the static map every guest also has) and it acts only
// by holding the same keys a person holds (rules.Input). It never moves a
// unit, reads the host's state or bypasses a rule, so the hard rule
// (nothing walks through or stands inside a solid) holds for it exactly as
// for people: the same sim code walks it.
//
// Wrap turns the rules into rules that also play every seat the
// MatchSetup marks Bot: each Step it works out those seats' keys from the
// last Picture and steps the real match with them beside the people's.
// It also stands in for any person who drops, from the Pick on, until they
// come back (away.go): the rules then never see that person away. A match
// nobody leaves plays exactly as the inner match.
//
// The room's strength (OptStrength: 簡單 or 普通) is how hard the computer
// seats are to play against. When only one side has people, the computer
// seats on the people's side play at the preset's Mates strength (普通)
// whatever the room chose: a beginner's own teammates still heal, cover
// and push, and only the other side is easy.
//
// The package is on the rules side (no Ebitengine, no Tetra3D) and runs
// on the host only, inside the match's step. It is deterministic (every
// choice comes from the match seed) and allocates nothing per step once a
// match is running: the map's paths are worked out once per process.
//
// Files: wrap.go (the wrapper), away.go (Away and Back, the stand-ins'
// grace), standin.go (a stand-in joining and leaving the crew), crew.go (all computer seats of a match),
// pick.go (the Pick phase), plan.go (who takes which lane), help.go (a
// teammate called to a person losing a fight), sight.go (the
// picture read once a tick), nav.go and lanes.go (getting around),
// traits.go (what an ability row is for), play.go and fight.go (one
// seat's decisions), cast.go (when to press an ability), config.go (every
// number, and the two strengths 簡單 and 普通).
package bot
