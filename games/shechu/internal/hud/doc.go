// Package hud draws 社畜亂打's 2D layers over the 3D picture, in the look of
// the app's own screens (shell/ui's bevelled panels, pixel fonts, white
// text, gold highlights):
//
//   - DrawWorld, straight on dst at scale k: 「施工中」 padlock plates and
//     bars over buildings, head bars over 社畜 (team colour, yours green in
//     gold, level badges square for friends and diamond for foes, the job
//     name) and over hurt minions, and the floating numbers;
//   - DrawScreen, laid out at 768x432 and scaled k with the nearest filter:
//     the top bar (clock, kills, each team's seven building pips), the
//     bottom bar (portrait, level, health, experience, the attack slot),
//     the minimap, the 15:00 train, the alert line, the 20:00 notice, the
//     Ending's banner and result card, or the pick grid;
//   - DrawPick, DrawResult and the loading cards.
//
// It draws only from the plain model structs of view (HUDModel, BldShow,
// MiniModel, PickModel, EndModel, ResultCard), so every part is tested
// from view's example values. Every string a player sees is Traditional
// Chinese, in strings.go (architecture 6.7).
package hud
