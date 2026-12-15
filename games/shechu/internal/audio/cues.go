// Package audio plays 社畜亂打's sound effects (architecture 6.8). Every
// sound is a synth.Recipe rendered in Go when the player starts: a few are
// the app's shared recipes (shell/sound/synth, ported from pokesurvivor
// under the PolyForm Noncommercial licence, see shell/sound/CREDITS.md),
// the rest are this game's own originals written below. No audio file is
// shipped or downloaded. Which cue plays when is decided by the screen
// from the host's events and pictures, so every player hears the same
// match; this package only renders, limits and plays them.
package audio

import "github.com/kaobei-alabo/you-be-the-ball/shell/sound/synth"

// The cue names (view.Cue.Name). One sound per family of ability rather
// than one per ability, plus a few signature ones where the recipe is
// cheap.
const (
	HitMelee    = "hit_melee"    // a swing landing
	HitRanged   = "hit_ranged"   // a thrown thing landing
	HitMinion   = "hit_minion"   // a 工讀生's or creature's small blow
	Hurt        = "hurt"         // a 社畜 being hit
	CastDash    = "cast_dash"    // dashes, charges, blinks, warps
	CastBlast   = "cast_blast"   // damage abilities
	CastShield  = "cast_shield"  // shields and damage-taken cuts
	CastBuff    = "cast_buff"    // haste, faster attacks, free casts
	CastHeal    = "cast_heal"    // heals and the cleanse
	CastControl = "cast_control" // stuns, roots, silences, taunts, seizes
	CastZone    = "cast_zone"    // areas that stay on the ground
	CastSummon  = "cast_summon"  // the 董事長立牌
	Land        = "land"         // a delayed area landing (法院傳票, Logo 再大一點)
	Chain       = "chain"        // one jump of 爆紅
	Recast      = "recast"       // the 限時動態 return
	NoTarget    = "no_target"    // a press refused for want of a target (your own)
	Cancel      = "cancel"       // a wind-up cancelled
	Pan         = "pan"          // 甩鍋's frying pan (signature)
	ClockTick   = "clock_tick"   // the punch clock's telegraph
	ClockRing   = "clock_ring"   // the punch clock's ring (signature)
	CopierJam   = "copier_jam"   // the copier jamming (signature)
	BldgHit     = "bldg_hit"     // a building taking damage
	BldgLocked  = "bldg_locked"  // a hit on a padlocked building (0 damage)
	BldgFall    = "bldg_fall"    // a building falling
	HQFall      = "hq_fall"      // a 總公司 falling: the match is won (signature)
	Unlock      = "unlock"       // a building can be damaged now
	Wave        = "wave"         // a minion wave arriving
	LevelUp     = "level_up"     // you levelled up
	DeathMe     = "death_me"     // you went down
	Down        = "down"         // another 社畜 went down
	Respawn     = "respawn"      // you are back
	Meeting     = "meeting"      // a player left for 去開會
	Back        = "back"         // a player came back
	PickMove    = "pick_move"    // your cursor moved on the pick grid
	PickLock    = "pick_lock"    // a 社畜 locked
	Count       = "count"        // 3, 2, 1
	Go          = "go"           // the fight starts
	BldgAlert   = "bldg_alert"   // one of your buildings is under attack
	TrainSoon   = "train_soon"   // 14:00: the last train in a minute
	Train       = "train"        // 15:00: the last train (signature)
	LightsSoon  = "lights_soon"  // 19:00: lights out in a minute
	LightsOut   = "lights_out"   // 20:00: lights out (signature)
	End         = "end"          // the match ends some other way (forfeit, draw)
	Win         = "win"          // your team won (after the end's own sound)
	Lose        = "lose"         // your team lost
	Kill        = "kill"         // you felled a 社畜
	CampWake    = "camp_wake"    // a neutral camp woke
	CampCleared = "camp_cleared" // a neutral camp cleared
	CreatureDie = "creature_die" // a camp creature or the decoy felled
)

// sfx is one sound: its recipe and its own level, so the busy ones (minion
// blows) sit under the rare ones (a 總公司 falling).
type sfx struct {
	r   synth.Recipe
	vol float64
}

func layers(ls ...synth.Layer) []synth.Layer { return ls }

func recipe(parts ...[]synth.Layer) synth.Recipe {
	var out []synth.Layer
	for _, p := range parts {
		out = append(out, p...)
	}
	return synth.Recipe{Layers: out}
}

// tone and noise are one-layer shorthands.
func tone(w synth.Wave, f0, f1, dur, vol, at float64) synth.Layer {
	return synth.Layer{Wave: w, F0: f0, F1: f1, Dur: dur, Vol: vol, At: at}
}

func noise(f synth.Filter, f0, f1, dur, vol, at float64) synth.Layer {
	return synth.Layer{Kind: synth.Noise, Filter: f, F0: f0, F1: f1, Dur: dur, Vol: vol, At: at}
}

// kick is a thump that starts at full level.
func kick(f0, f1, dur, vol, at float64) synth.Layer {
	return synth.Layer{Wave: synth.Sine, F0: f0, F1: f1, Dur: dur, Vol: vol, At: at, NoAttack: true}
}

// at shifts layers later by t seconds.
func at(t float64, ls []synth.Layer) []synth.Layer {
	out := make([]synth.Layer, len(ls))
	for i, l := range ls {
		l.At += t
		out[i] = l
	}
	return out
}

const (
	sq, tri, sine, saw = synth.Square, synth.Triangle, synth.Sine, synth.Sawtooth
	lp, hp, bp         = synth.Lowpass, synth.Highpass, synth.Bandpass
)

// sounds is every cue's sound. The originals are written for this game.
var sounds = map[string]sfx{
	HitMelee:  {recipe(layers(tone(tri, 180, 90, 0.08, 0.10, 0), noise(lp, 1200, 0, 0.05, 0.07, 0))), 0.7},
	HitRanged: {recipe(layers(tone(sq, 700, 350, 0.05, 0.04, 0), noise(bp, 2500, 0, 0.04, 0.06, 0))), 0.6},
	HitMinion: {recipe(layers(tone(tri, 300, 200, 0.04, 0.06, 0))), 0.4},
	Hurt:      {synth.Hurt, 0.8},

	CastDash:    {recipe(layers(noise(bp, 600, 3000, 0.18, 0.10, 0), tone(sine, 300, 600, 0.15, 0.04, 0))), 0.8},
	CastBlast:   {recipe(layers(kick(120, 40, 0.3, 0.2, 0), noise(lp, 2000, 300, 0.35, 0.12, 0))), 0.8},
	CastShield:  {recipe(synth.Arp(tri, []float64{440, 660}, 0.06, 0.2, 0.07), layers(tone(sine, 880, 0, 0.4, 0.03, 0.05))), 0.8},
	CastBuff:    {recipe(synth.Arp(sq, []float64{523, 784, 1047}, 0.05, 0.1, 0.04)), 0.7},
	CastHeal:    {recipe(synth.Arp(sine, []float64{659, 880, 1175, 1568}, 0.06, 0.25, 0.06)), 0.8},
	CastControl: {recipe(layers(tone(sq, 220, 110, 0.25, 0.05, 0), tone(sq, 233, 117, 0.25, 0.04, 0))), 0.8},
	CastZone:    {recipe(layers(tone(saw, 110, 100, 0.6, 0.04, 0), noise(lp, 400, 0, 0.5, 0.05, 0))), 0.8},
	CastSummon:  {recipe(synth.Arp(tri, []float64{392, 523, 659}, 0.08, 0.18, 0.07), layers(kick(150, 50, 0.15, 0.15, 0))), 0.8},
	Land:        {recipe(layers(noise(lp, 1500, 200, 0.3, 0.10, 0), kick(90, 40, 0.25, 0.18, 0))), 0.8},
	Chain:       {recipe(layers(tone(sq, 1400, 900, 0.06, 0.04, 0))), 0.7},
	Recast:      {recipe(layers(noise(bp, 3000, 600, 0.16, 0.10, 0), tone(sine, 600, 300, 0.15, 0.04, 0))), 0.8},
	NoTarget:    {recipe(layers(tone(sq, 200, 190, 0.08, 0.04, 0))), 0.6},
	Cancel:      {recipe(layers(tone(sine, 600, 200, 0.15, 0.05, 0))), 0.6},
	Pan: {recipe(layers(tone(tri, 1250, 0, 0.35, 0.06, 0), tone(tri, 1870, 0, 0.3, 0.04, 0),
		noise(hp, 3000, 0, 0.05, 0.05, 0))), 0.8},

	ClockTick: {recipe(layers(tone(sq, 1800, 0, 0.02, 0.04, 0), tone(sq, 1500, 0, 0.02, 0.04, 0.15))), 0.8},
	ClockRing: {recipe(layers(kick(200, 80, 0.08, 0.15, 0), tone(sine, 1100, 0, 0.5, 0.03, 0)),
		synth.Arp(sq, []float64{2200, 2600, 2200, 2600, 2200, 2600, 2200, 2600}, 0.05, 0.045, 0.03)), 0.8},
	CopierJam: {recipe(layers(tone(saw, 70, 60, 0.5, 0.05, 0), noise(bp, 900, 0, 0.5, 0.05, 0)),
		at(0.5, synth.Arp(sq, []float64{1000, 1000}, 0.15, 0.1, 0.04))), 0.8},

	BldgHit:    {recipe(layers(tone(tri, 90, 60, 0.15, 0.12, 0), noise(lp, 600, 0, 0.12, 0.06, 0))), 0.6},
	BldgLocked: {recipe(layers(tone(sq, 1500, 0, 0.04, 0.03, 0), tone(tri, 2200, 0, 0.08, 0.03, 0))), 0.5},
	BldgFall: {recipe(layers(noise(lp, 1500, 150, 1.0, 0.14, 0), kick(70, 35, 0.8, 0.2, 0),
		noise(lp, 800, 100, 0.6, 0.08, 0.3))), 1},
	HQFall: {recipe(layers(tone(saw, 98, 65, 1.8, 0.04, 0), tone(saw, 147, 98, 1.8, 0.04, 0),
		noise(lp, 1200, 100, 2.0, 0.12, 0), kick(80, 35, 0.6, 0.22, 0), kick(70, 30, 0.6, 0.2, 0.4),
		kick(60, 28, 0.8, 0.2, 0.9))), 1},
	Unlock: {recipe(synth.Arp(tri, []float64{880, 1175}, 0.06, 0.12, 0.05)), 0.7},
	Wave:   {recipe(synth.Arp(saw, []float64{294, 392}, 0.12, 0.25, 0.05), synth.Arp(tri, []float64{294, 392}, 0.12, 0.25, 0.06)), 0.5},

	LevelUp:  {synth.LevelUp, 0.9},
	DeathMe:  {synth.GameOver, 1},
	Down:     {recipe(layers(tone(sq, 523, 262, 0.25, 0.05, 0))), 0.8},
	Respawn:  {recipe(synth.Arp(tri, []float64{392, 523, 659, 784}, 0.06, 0.15, 0.07)), 0.9},
	Meeting:  {recipe(synth.Arp(tri, []float64{659, 494}, 0.12, 0.2, 0.05)), 0.7},
	Back:     {recipe(synth.Arp(tri, []float64{494, 659}, 0.12, 0.2, 0.05)), 0.7},
	PickMove: {synth.Select, 0.8},
	PickLock: {synth.Confirm, 0.9},
	Count:    {recipe(layers(tone(sq, 880, 0, 0.12, 0.06, 0))), 0.9},
	Go:       {recipe(layers(tone(tri, 1320, 0, 0.4, 0.08, 0), tone(sq, 1760, 0, 0.25, 0.03, 0))), 0.9},

	BldgAlert:  {recipe(synth.Arp(sq, []float64{1047, 784, 1047, 784}, 0.1, 0.08, 0.05)), 0.8},
	TrainSoon:  {recipe(synth.Arp(sine, []float64{659, 523}, 0.35, 0.5, 0.08)), 0.9},
	Train:      {recipe(synth.Arp(sine, []float64{523, 659, 784, 1047}, 0.25, 0.6, 0.07), layers(noise(lp, 300, 0, 1.6, 0.05, 0))), 0.9},
	LightsSoon: {recipe(synth.Arp(tri, []float64{440, 330}, 0.3, 0.4, 0.06)), 0.9},
	LightsOut:  {recipe(layers(tone(saw, 440, 55, 1.2, 0.07, 0), tone(sq, 120, 60, 0.06, 0.06, 1.25), noise(lp, 500, 0, 0.1, 0.06, 1.25))), 1},
	End:        {recipe(synth.Arp(tri, []float64{523, 659, 784}, 0.12, 0.4, 0.06)), 0.9},
	Win:        {recipe(synth.Arp(tri, []float64{523, 659, 784, 1047}, 0.1, 0.6, 0.07), synth.Arp(sq, []float64{523, 659, 784, 1047}, 0.1, 0.6, 0.02)), 0.9},
	Lose:       {recipe(synth.Arp(tri, []float64{392, 330, 262}, 0.2, 0.6, 0.07)), 0.9},
	Kill:       {recipe(synth.Arp(sq, []float64{988, 1319}, 0.05, 0.12, 0.04)), 0.8},

	CampWake:    {recipe(layers(tone(saw, 150, 300, 0.25, 0.04, 0))), 0.7},
	CampCleared: {recipe(synth.Arp(tri, []float64{784, 988, 1175}, 0.06, 0.18, 0.05)), 0.8},
	CreatureDie: {recipe(layers(tone(sq, 400, 100, 0.15, 0.04, 0))), 0.6},
}

// Names is every cue name, for tests and tools.
func Names() []string {
	out := make([]string, 0, len(sounds))
	for n := range sounds {
		out = append(out, n)
	}
	return out
}

// Known reports whether name is a cue this package can play.
func Known(name string) bool { _, ok := sounds[name]; return ok }
