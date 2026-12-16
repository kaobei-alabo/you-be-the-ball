# 社畜亂打 — working design (English draft; the Traditional Chinese spec comes with the finished game)

> **Decisions since this draft was written (owner, 2026-12-14). They override anything below.**
> - **3D, not 2D pixel art.** The match is drawn in 3D with Tetra3D (github.com/solarlune/tetra3d)
>   inside the existing Go app, on ONE CPU core (a multi-core patch was tested and set aside).
>   Everything below about sprite sheets and 2D art is superseded; the 2D HUD, fonts and palette stay.
> - **Target hardware:** Apple Silicon Mac laptops only.
> - **Map:** the large three-lane map in `map.md` (「爆肝特區」), the same for 1v1, 2v2 and 3v3.
>   The sections "Map (one screen ...)" and "Minions" below are OLD; `map.md` section 12 lists
>   every line of this draft that changes.
> - **Minions:** waves of 2 派遣人員 + 1 工讀生 on the plain 20 s timer; buildings shoot minions
>   first; 9 alive per lane per team is a safety limit only.
> - **Picture size:** the 3D view may be drawn larger than 768x432 (proposed 1536x864 with the 2D
>   HUD at 2x; 768x432 as the low setting).
> - **Nothing walks through anything (hard rule).** No 社畜, minion or creature may ever pass
>   through or stand inside a building, a city block or any solid structure. What is drawn solid
>   and what blocks movement must come from one definition of the world, and tests must hold it.
> - **Health regeneration:** every 社畜 has a small regeneration attribute (see the section
>   "Health regeneration"). It is part of each 社畜's base stats.
> - **Practice mode (owner, 2026-12-16): "only one is real player, and the rest 5 players are
>   simulated".** The framework's computer seats are on for this game (`Info.Bots`), so the
>   lobby's 「電腦補位」 lets one person fill the room with computer players (package
>   `internal/bot`, through `bot.Wrap`; no shared code changed). Seat counts include computer seats
>   (2, 4 or 6, even); a lone host with 電腦補位 at 0 gets a 1v1 against one computer. A new room
>   option 「電腦強度」 (簡單 default, 普通) sets how hard the computer seats are; when people are on
>   one side only, their computer teammates always play 普通. Computer seats are never away, so a
>   team with computer seats never forfeits and plays on if a person leaves. A computer player sees
>   only the Picture and holds only a person's keys, so the hard rule holds for it unchanged. This
>   replaces "people only" and "no computer players" below.
> - **Take-over (owner, 2026-12-16): "computer player should be able to fill for any missing human
>   player", and, asked about a drop in the middle of a match, "Yes, take over".** After the
>   Gather, a person who drops gets a computer player on their seat 2 s later (it stands still for
>   those 2 s), which plays until they come back (they play again from the next step) or to the end
>   of the match. Nobody goes 去開會 for a drop, no team plays short-handed, and no team forfeits;
>   the screens say 「○○ 斷線，電腦代打」 and 「○○ 回來了」 and mark the seat 「（代打）」 (spec
>   section 11, `bot/away.go`). This replaces the disconnect rules below.
> - Measured budgets: drawing must stay at or under 8 ms a frame at the 99th percentile on an
>   M3 Pro with the worst fight on screen; a 社畜 in play about 700-950 triangles, a minion
>   130-160, a creature about 150, the map in view about 8,000.

> **v4 (2026-12-14): the map is replaced.** The owner chose a large three-lane map with corner
> bases, jungle camps, a following camera and a minimap, the same for 1v1, 2v2 and 3v3. The sections
> "Map (one screen ...)" and "Minions" below are OLD. The new map chapter is
> `map.md` (「爆肝特區」); its section 12 lists every line of this draft that
> changes (aim at neutral creatures and locked buildings, 營業所 tier, XP numbers, 15:00 and 20:00
> rules, displacement against walls, tick rate, state size).

Game ID `shechu`, name 「社畜亂打」. Real-time, 60 TPS, host-authoritative on the existing
real-time framework (same as dodgeball). 2, 4 or 6 seats (1v1, 2v2, 3v3); seats the people do not fill can be computer players
(the practice mode, decision above).
Existing games (dodgeball, counter) are not modified. The host already picks the game in the lobby.

## Owner's fixed decisions
- Separate characters (社畜) with their own fixed looks; the lobby character is not shown in a
  match. 14 of them: the first ten, plus 法務, 行銷, 秘書 and 稽核 added by the owner (2026-12-14).
- Minion waves and XP/levels. No gold, no items, no shop.
- Arrows and WASD both move. Abilities/attack on keys that do not clash.
- Even number of seats (people only at first; computer seats since the practice mode, 2026-12-16).
- Always auto-aim at the nearest target. Each ability unique. Melee and ranged; tank, hitter, support.
- Goal: push and destroy the opponent's tower. Towers look like office buildings.

## Keys
- Move: arrows or WASD (8 directions, free movement inside the lane band).
- Abilities 1/2/3: J K L, and also Q E R (same abilities; Q E R for people who move with arrows).
- Normal attack: Space or Enter, held (keeps attacking the nearest enemy in reach).
- X held: show own kit card (view only). ESC / Tab / F11 stay the app's.
- The input sent each frame is keys held only (Up, Down, Left, Right, Attack, Ab1, Ab2, Ab3). The
  rules find the presses from the previous frame's input (as dodgeball does), so a repeated frame
  never casts twice. A cast locks the ability on the frame it is pressed, not when it lands.

## Aim rules
- Normal attack: nearest enemy of any kind in reach (社畜, minion, building).
- Enemy-aimed ability: nearest enemy 社畜 in range; if none, the nearest minion. (Flagged: deviates
  from strict "nearest anything" so that control is not always eaten by minions.)
- An ability whose text says "enemy 社畜" never falls back to minions: with no 社畜 in range it does
  not fire and costs nothing.
- Heal: nearest allied 社畜 below full health, self included; if everyone is full, self.
- Shield / buff: nearest allied 社畜 in range, else self.
- Ties in distance: lower health %, then lower seat number.
- The target is locked at the press and the cooldown is spent then. Range is not checked again.
  If the target is dead or 去開會 when the effect lands, it fizzles. Area wind-ups are placed at
  the press and do not follow anyone. Attack shots home in on their target and vanish if it dies.
- A stun or silence on the caster during a wind-up cancels it; the cooldown stays spent.
- No valid target: the ability does not fire and no cooldown is spent, unless it is a self or
  movement ability (those always fire).
- Buildings: every 社畜 hit (attack or ability, area and line included) deals 50% to buildings.
  Control and displacement never affect buildings.
- 去開會 and dead units are left out of every search, area, aura, global effect and XP share.

## Map (one screen, 768x432, no camera)
- HUD strip y 0-28, skyline 28-64, lane band y 64-364, ability bar 364-432.
- Left team 慣老闆科技 (blue), right team 大餅文化傳媒 (red). (Names set by the owner.)
- Each team: 總公司 (headquarters, 104x144) at the end (x≈56 / 712) and 分公司 (branch office,
  72x112) about one third in (x≈250 / 518).
- 分公司: 2400 HP, shoots 80 damage every 1.0 s, range 200.
- 總公司: 3600 HP, 110 damage every 1.0 s, range 210. Cannot be damaged until its own 分公司 has
  fallen. Allied 社畜 within 90 px heal 8% max HP per second (the place to go back and heal).
- Reach and range are measured from the edge of a building's box to the unit's centre. Building
  range (200 / 210) is above the longest buffed 社畜 reach (190), so nobody hits a building for free.
- Building target: keep the current target while in range; else nearest minion, then nearest 社畜;
  but switch at once to an enemy 社畜 that damaged an allied 社畜 inside the building's range in the
  last 2 s. Building shots always hit.
- Buildings take 70% less damage when no enemy minion is within 200 px.
- Buildings are solid. Units never block each other (soft separation only).
- Win: destroy the enemy 總公司. Target length 6-10 minutes. Hard cap 15:00: the team with the
  higher share of building health left wins; exact tie is a draw.

## Minions
- Every 20 s each 總公司 sends a wave: 2 派遣人員 (melee, 300 HP, 18 damage/1.0 s, reach 30) and
  1 工讀生 (ranged, 200 HP, 24 damage/1.2 s, reach 110). At most 12 alive per team.
- Both teams' waves leave at the same moment and walk at 60 px/s, so they meet in the middle.
- Target: nearest enemy minion or 社畜 within 150 px, else the next enemy building.
- +6% HP and damage per minute of match time.

## Levels
- Levels 1-8. Cumulative XP: 100, 220, 360, 520, 700, 900, 1120.
- XP: enemy minion dying within 220 px: 20 x team size, split between allied 社畜 in range (so the
  pace is the same in 1v1, 2v2 and 3v3). Enemy 社畜 kill: 100 + 20 x victim level, split between
  the killer and assists. An assist in the last 5 s: damaged or controlled the victim, or healed,
  shielded or buffed the killer.
  Enemy 分公司 falls: 150 to every ally.
- Each level: more HP and attack (per 社畜), ability damage/heal per the kit. No skill points.
- Abilities 1 and 2 from level 1. Ability 3 (the big one, 38-45 s cooldown) unlocks at level 3.
- Death: respawn at a fixed point in front of own 總公司 after 6 s + 2 s per level.

## Health regeneration (owner's decision, 2026-12-15)

Every 社畜 slowly regains health by itself. It is an attribute of the character, like health or
attack, and it is deliberately small and slow so that it tidies up chip damage between fights
without deciding a fight: about 0.4% to 0.55% of maximum health a second, so a full bar takes
three to four minutes of regeneration alone.

| 社畜 | Regeneration at level 1 (HP/s) | Per level |
|---|---|---|
| 主管 | 6.0 | +0.6 |
| 客服 | 5.5 | +0.5 |
| 總務 | 5.0 | +0.5 |
| 業務 | 4.5 | +0.45 |
| 稽核 | 3.5 | +0.35 |
| 實習生 | 3.2 | +0.3 |
| 行銷 | 2.8 | +0.3 |
| 人資 | 2.8 | +0.3 |
| 專案經理 | 2.8 | +0.3 |
| 秘書 | 2.7 | +0.3 |
| 工程師 | 2.6 | +0.25 |
| 法務 | 2.6 | +0.25 |
| 會計 | 2.5 | +0.25 |
| 設計師 | 2.4 | +0.25 |

Rules:
- It runs all the time while the 社畜 is alive, in or out of a fight, and never goes above
  maximum health. It does not run while dead.
- It is a kit stat (one number and its growth per level), applied every step in fixed point so
  that fractions are not lost.
- It stacks with other healing: standing by your own 總公司 (8% a second), 人資's aura, heals and
  life steal.
- Only 社畜 regenerate. Minions, buildings and neutral creatures do not (camps keep their own
  reset rule).
- The health bar simply fills; there are no floating numbers for it.
- These are starting values: tanks regenerate most, ranged damage dealers least. A possible
  later lever, not in now: a multiplier after several seconds without taking damage.

## Flow
- Lobby: host picks 社畜亂打; options 分隊 (輪流 / 前後 / 隨機), 選角時間 (20 / 30 / 45 秒),
  節奏 (標準 / 加班: waves every 14 s). Odd player counts are refused: 「人數要能平分（雙數）」.
- In the match: Gather (wait for everyone, max 10 s) -> Pick (everyone picks at once; each 社畜 can
  be taken once in the whole match; the first pick the host receives wins; one timer for the whole
  phase; no pick = random) -> line-up -> 3-2-1 -> fight -> 4 s end phase inside the match (result
  and 「本月最佳員工」, input ignored, so a last tap on Space cannot skip it) -> result screen.
- Random pick in 1v1 never gives 主管, 人資, 專案經理 or 秘書 (marked 「需要隊友」 on the pick screen); in 2v2
  it never gives a team a second support.
- (Replaced on 2026-12-16 by the take-over above; in the app this now applies only during the
  Gather, where the room waits for everyone.) A player who disconnects: their 社畜 is 去開會 (in a
  meeting): moved to 總公司, cannot be
  targeted, does nothing. They can come back within about 10 s (the room's hold time); after that
  the seat is lost for this match and the team plays one short. A team whose players are all away
  for 15 s forfeits. Short-handed bonus: to be set by playtest (proposal: +15% health and damage
  per missing teammate).
- The app's Tab overlay (who is in the room) still shows lobby characters during a match.
- Framework limit: if the host leaves, the match ends (no host handover for real-time games).

## Effect vocabulary (one interpreter)
damage, damage over time, heal, shield, slow, haste (move), attack speed, damage reduction,
stun, root, silence, taunt, mark (+damage taken), knockback, pull, swap, dash, blink,
zone (stays or follows), cooldown change, building disable.
Added with the four new 社畜: seize (no normal attack), strip (remove shields and buffs), cleanse
with control immunity, free cast (next ability has no cooldown), decoy, marker and return, chain
hit, damage by distance, payback (from damage dealt), blink to a flagged target.

Control rules:
- Stun: no move, attack or ability; stops a dash where it is; cancels wind-ups. Overrides taunt.
- Root: no move, dash or blink; attacks and other abilities still work.
- Silence: no new ability; attacks and buffs already running continue; cancels wind-ups.
- Taunt: overrides the player's movement and forces attacks on the taunter when in reach.
- Chain limit: a stun, taunt, root or silence landing within 2 s after another ended lasts half as
  long. After 3 s of control inside 6 s the target is immune for 1.5 s (a coffee-cup icon). It is
  the same coffee-cup immunity as 老闆的咖啡's: it blocks control and slows.
- Every dash, blink, knockback, pull and swap is clamped to the lane band and stops at the first
  building edge.
- Damage modifiers multiply. Shields: the newest replaces an older one from the same ability.
- 甩鍋 throws direct hits only (not damage over time or zone ticks); a thrown pan is not reflected.
- A locked ability 3 (below level 3) ignores every cooldown change.
- Seize (假扣押): no normal attack; movement and abilities still work. It counts as control for the
  chain limit and is removed by 老闆的咖啡.
- Decoy (董事長立牌): it counts as an enemy 社畜 when anything picks a target (attacks, every
  enemy-aimed ability, minions, buildings, 爆紅 jumps). Only damage applies to it: control, slows,
  displacement, marks, the flag, seize and strip, cooldown changes, payback and on-kill bonuses
  do nothing. It gives no XP, no assist and no 轉正機會 refund, is not a teammate for any
  "teammates within" check, and does not block. Buildings rank it after minions and drop it when
  a minion enters range. It cannot be healed or buffed; there is at most one.
- A free cast (幫您排開行程) never applies to ability 3 or to 幫您排開行程 itself.
- Control on a target already under the same kind of control does not add: the longer remaining
  time wins. 改需求's +2.5 s applies at most once per 4 s to the same target.
- Cleanse: removes control and slows; a control cut short counts as ended then, and the time it
  ran still counts toward the 3 s in 6 s. The immunity it gives is the chain-limit immunity.
- Strip: removes shields and timed buffs on the unit itself (from abilities 1 and 2 only); a
  follow-up penalty such as 爆肝 still comes; it never removes zones, auras, marks, flags or
  immunity. Every effect row carries a class (control, slow, displacement, buff, shield, debuff,
  zone) so that strip, cleanse and immunity are data, not special cases.
- Warps (突擊檢查, the 限時動態 return) are placed, not swept: the point is moved into the lane band
  and pushed out of any building box; there is no path check. The decoy is set out along a clear
  line from the 秘書: if a building lies between her and the point 60 px away, it stands where that
  line meets the building, on her side (M4 review: pushing a point inside a thin block out to the
  nearest free ground put the standee on the block's far side, 60 px away in the air and 300 px on
  foot, drawing fire from beyond the wall).
- Aim exception: 突擊檢查 aims at the flagged 社畜, not at the nearest.

## The 14 社畜
Stats: HP / move px/s / attack damage / attack interval s / reach px, then per level (+HP, +attack).

### Melee
1. 主管 (Manager) — tank. 1100 / 72 / 40 / 1.2 / 36; +120, +4.
   Attack 拍肩: a pat with a rolled report. Weak on purpose.
   1 畫大餅 (cd 10): shield 150 (+25/level) for 4 s on the nearest allied 社畜 within 160 px, else self.
   2 甩鍋 (cd 14): for 3 s he takes 35% less damage, and a fifth (20%) of each hit (before the
     reduction) is thrown as a frying pan at the nearest enemy within 130 px.
   3 臨時開會 (cd 40): all enemies within 120 px are pulled 70 px to him and stunned 1.0 s; allies
     within 120 px take 15% less damage for 3 s.

2. 客服 (Customer Service) — tank. 1000 / 80 / 42 / 1.1 / 44; +100, +4.
   Attack 話筒敲: the handset on its cord (slightly longer reach).
   1 很高興為您服務 (cd 12): enemy 社畜 within 90 px are taunted 1.25 s (must walk to her and attack
     her, no abilities); enemy minions within 90 px target her for 3 s; she takes 30% less for 2 s.
   2 幫您轉接 (cd 11): after 0.15 s she swaps places with the nearest enemy within 140 px; it is
     slowed 40% for 1 s. Not on buildings.
   3 本通電話將會錄音 (cd 38): for 4 s a 100 px circle follows her; enemies inside deal 35% less
     damage; when it ends, enemy 社畜 still inside are stunned 1.25 s.

3. 業務 (Sales) — fighter. 900 / 94 / 48 / 1.0 / 36; +85, +5.
   Attack 公事包揮擊: every third hit also flicks a business card for +20 (+3/level).
   1 陌生開發 (cd 8): dashes to the nearest enemy within 170 px, 70 (+12/level); his next attack is
     instant. No target: dashes 90 px forward, no damage.
   2 應酬 (cd 12): for 4 s his attacks heal him for 35% of their damage and are 25% faster.
   3 年底衝業績 (cd 40): for 6 s +30% move speed and each 陌生開發 cast in that time gets a 2 s
     cooldown.

4. 總務 (General Affairs) — fighter, siege. 980 / 78 / 52 / 1.15 / 36; +95, +5.
   Attack 借過借過: swings a water jug; +30% to minions.
   1 送水來了 (cd 10): charges at the nearest enemy within 160 px (360 px/s); the first enemy touched
     takes 60 (+10/level) and is knocked back 90 px along the charge.
   2 小心地滑 (cd 11): a 60 px puddle with a wet-floor sign at his feet for 4 s: enemies inside are
     slowed 40%, and any knockback on them goes twice as far. One puddle at a time.
   3 全棟停電 (cd 40): after 0.5 s, enemies within 140 px take 100 (+15/level) and are slowed 40% for
     2 s; an enemy building within 160 px stops shooting for 4 s (windows go dark).

5. 實習生 (Intern) — assassin. 640 / 100 / 56 / 0.8 / 34; +62, +6.
   Attack 吸管戳: a quick jab with a bubble-tea straw.
   1 跑腿 (cd 7): runs 150 px straight through the nearest enemy within 180 px and stops behind it;
     every enemy on the path takes 80 (+12/level). If no 社畜 was hit, the cooldown is halved.
   2 準時下班 (cd 11): dashes 120 px away from the nearest enemy (forward if none), +40% move speed
     for 2 s, next attack within 3 s +60%.
   3 轉正機會 (cd 38): blinks next to the nearest enemy 社畜 within 220 px: 180 (+30/level) plus 15%
     of its missing health. If it dies within 0.5 s, 80% of the cooldown is refunded.

### Ranged
6. 工程師 (Engineer) — marksman. 650 / 78 / 54 / 1.1 / 160; +60, +6.
   Attack 丟 Bug: a green pixel bug at 360 px/s; every fourth shot adds 24 damage over 2 s.
   1 緊急上線 (cd 7): a line of code 200 px long, 20 px wide toward the nearest enemy: 60
     (+13/level) to every enemy on it. No target: fires forward.
   2 已讀不回 (cd 11): the nearest enemy 社畜 within 170 px is silenced 1.6 s and takes 40 (+6/level).
   3 通宵加班 (cd 40): for 7 s attack interval -45% and reach +30 px; then 爆肝: -30% move speed 2 s.

7. 會計 (Accountant) — marksman, longest reach. 630 / 76 / 58 / 1.15 / 170; +58, +6.
   Attack 甩發票: a receipt at 340 px/s; the hit shows an NT$ amount.
   1 退件 (cd 8): a red 「退」 stamp on the nearest enemy within 170 px: 80 (+12/level) and knocked
     back 70 px away from her.
   2 對帳中勿擾 (cd 13): a 70 px ledger mat at her feet for 5 s; while she stands on it, each attack
     also hits a second enemy within 60 px of the target. (v2: was a speed/reach buff, too close to
     工程師's 通宵加班.)
   3 查帳 (cd 40): every enemy 社畜 within 180 px is marked for 5 s: +25% damage taken from all
     sources and 20 (+4/level) damage per second.

8. 設計師 (Designer) — mage, area damage. 610 / 82 / 46 / 1.0 / 150; +58, +5.
   Attack 潑色塊: a blob of paint at 300 px/s.
   1 可以再跳一點嗎 (cd 7): a bright burst on the nearest enemy within 180 px: 85 (+13/level), and
     half of that to enemies within 40 px of it.
   2 改稿第 27 版 (cd 11): a 70 px zone on the nearest enemy within 170 px for 4 s; damage each
     second grows: 15 / 25 / 35 / 45 (+3/level each). Leaving resets nothing; it is the zone's clock.
   3 Logo 再大一點 (cd 42): a logo drops on the nearest enemy 社畜 within 190 px and grows from 40 px
     to 120 px over 1 s; enemies inside at the end take 220 (+35/level).

9. 人資 (HR) — support, healer. 700 / 85 / 34 / 1.0 / 130; +62, +3.
   Attack 發公文: a paper-plane memo. Allied 社畜 within 80 px of her regain 4 (+0.5/level) HP/s.
   1 員工關懷 (cd 9): heals the nearest allied 社畜 within 150 px (else herself) for 120 (+16/level).
   2 來我辦公室一下 (cd 12): after 0.25 s the nearest enemy 社畜 within 140 px is rooted 1.5 s (can
     still attack and cast) and takes 40 (+6/level).
   3 尾牙紅包 (cd 40): allied 社畜 within 160 px heal 160 (+22/level) and get +30% move speed for
     3 s; allied minions within 160 px are fully healed.

10. 專案經理 (Project Manager) — support, enabler. 700 / 85 / 46 / 1.0 / 130; +70, +6.
   Attack 貼便利貼: a sticky note at 320 px/s; the third note in a row on the same target slows it
   20% for 1 s.
   1 改需求 (cd 9): 55 (+9/level) to the nearest enemy 社畜 within 160 px; each of its abilities on
     cooldown gets +2.5 s, each ready one starts a 1.5 s cooldown.
   2 站立會議 (cd 12): the nearest allied 社畜 within 160 px (else herself) gets +30% move speed and
     +25% attack speed for 4 s. (v2: the cooldown part is gone; 死線提前 is the only cooldown gift.)
   3 死線提前 (cd 45): every allied 社畜 anywhere: remaining cooldowns of abilities 1 and 2 cut by
     60%, ability 3 by 25%; +20% move speed for 5 s.

### Added by the owner (v3)
11. 法務 (Legal) — mage, control. Ranged. 640 / 76 / 46 / 1.1 / 140; +58, +6.
   Attack 存證信函: an envelope with a red seal at 340 px/s; +30% to a target that is rooted,
   silenced or seized, or inside her 競業禁止 (one bonus, counted once).
   1 法院傳票 (cd 11): a 55 px circle is drawn on the nearest enemy within 160 px; after 0.8 s every
     enemy inside takes 90 (+14/level) and is rooted 1.25 s. (Delayed and avoidable, unlike 人資's.)
   2 假扣押 (cd 13): yellow-black tape wraps the nearest enemy 社畜 within 150 px: it loses its
     shields and the buffs that come from abilities 1 and 2 (never ability 3 buffs), and cannot use
     its normal attack for 2 s; 30 (+5/level). Control immunity blocks only the seize.
   3 競業禁止 (cd 42): a 90 px contract circle on the nearest enemy 社畜 within 170 px for 4 s,
     staying where cast: an enemy 社畜 whose centre is inside cannot start an ability (a no-cast
     area checked at the press, not a status; wind-ups already running continue). Walking out is
     the answer; 老闆的咖啡 does not help inside. 存證信函's bonus applies to units inside
     (the same +30%, counted once: a rooted unit inside also takes +30%, not +69%).

12. 行銷 (Marketing) — marksman, mobile. Ranged. 680 / 92 / 40 / 0.85 / 150; +62, +5.
   Attack 按讚: a pink heart at 380 px/s; each hit in a row on the same target deals 5% more, up
   to +25%.
   1 觸及率 (cd 7): a post flies to the nearest enemy within 210 px; the farther away the target
     was at the press (0-210 px), the more it hurts: 50 up to 110 (+12/level).
   2 限時動態 (cd 12): +35% move speed for 3 s and a marker where she stood; while the marker
     lives, pressing the key again is the return (never a new cast, no cooldown check). The return
     is a warp: stun and root block it, silence and 競業禁止 do not. The marker goes when she dies
     or is 去開會. A free cast is used up by the first press.
   3 爆紅 (cd 40): a share icon hits the nearest enemy within 170 px for 110 (+18/level), then jumps
     to the nearest other enemy within 90 px, up to 4 more jumps, each 15% weaker; never the same
     unit twice. Jumps go to 社畜, minions and the decoy; buildings are skipped. It resolves in one
     step of the game.

13. 秘書 (Secretary) — support, protector. Ranged. 800 / 88 / 42 / 1.0 / 120; +60, +3.
   Attack 遞文件: a manila folder at 360 px/s. Plain.
   1 老闆的咖啡 (cd 11): the nearest other allied 社畜 within 150 px that is slowed, rooted,
     silenced, seized, stunned or taunted (else herself if she is, else the nearest ally, else
     herself) is freed from all of those and gets 1.5 s of the coffee-cup immunity (blocks control
     and slows; not knockbacks, pulls or swaps).
   2 幫您排開行程 (cd 14): the nearest allied 社畜 within 150 px (else herself): the next ability 1
     or 2 it uses within 5 s has no cooldown. Never ability 3, and never 幫您排開行程 itself.
   3 董事長立牌 (cd 40): a life-size cardboard chairman, set 60 px from her toward the nearest
     enemy, 350 (+40/level) HP, 6 s. Enemies aim at it as if it were a 社畜.

14. 稽核 (Internal Audit) — assassin. Melee. 640 / 98 / 56 / 0.9 / 34; +65, +6.
   Attack 抽查: a jab with a magnifying glass; +15% to an enemy 社畜 with none of its teammates
   within 120 px.
   1 列管 (cd 9): a red 「查」 stamp flies to the nearest enemy 社畜 within 200 px: 40 (+6/level), and
     it is flagged for 6 s (everyone sees the mark). One flag at a time.
   2 突擊檢查 (cd 12): if the flagged 社畜 is within 360 px (about half the lane), she warps to 30 px
     past it, on the side away from her, and deals 110 (+16/level); the flag is used up. No flag,
     or too far: it does not fire and costs nothing. The flag ends when its target dies or is 去開會.
   3 帳目不符 (cd 40): the nearest enemy 社畜 within 140 px takes 120 (+20/level) plus 40% of the
     damage it dealt to her team's 社畜 in the last 4 s (at most 400). Damage to minions, buildings
     and the decoy does not count; it is counted before shields and reductions.

Changes from the bench one-liners, to keep every ability unique: 法務's single-target silence
became a silence zone (工程師 has the single-target silence) and her seizure became seize-and-strip
on one target (two slow zones exist already); 行銷's dash-away became marker-and-return (實習生 has
the dash-away) and her splash poke became damage by distance; 秘書's speed buff became a cleanse
(專案經理 has the speed buff) and her cooldown gift became a free cast; 稽核's shared mark became a
personal flag (會計 has the damage mark) and her execute became payback (實習生 has the execute).

Roles across the 14: tank 2, fighter 2, assassin 2, marksman 3, mage 2, support 3. Melee 6, ranged 8.
Pick screen: 7 x 2 grid.

## Code shape (from the technical design)
- games/shechu/ with internal/{kit, sim, rules, view} (no Ebitengine) and {art, render, audio, screen}.
- The 42 abilities are rows of data run by one interpreter. New row features for the four added
  社畜: a recast stage (限時動態), a chain primitive (爆紅, sent to guests as one event with the hit
  points), damage by range (觸及率), a decoy unit kind, and a host-only record of damage dealt to
  社畜 per quarter second (帳目不符).
- Each unit's record carries a one-byte warp counter (raised on every blink, warp, swap, spawn and
  respawn) so a guest's screen snaps instead of sliding, and a status bitmask.
- The state sent each frame is a compact projection (int16 positions/health, capped slices).
  Minion and building shots are events, not state (the view draws them; the host applies the hit).
  Budget: 1.2 KB worst case, checked by a test => at most about 2.9 Mbit/s host upload for 5 guests.
- Shared additive changes: shell/ui/keys.go letter keys (Letters/LettersHeld, Letter/HoldsLetter,
  counted in Any() so a held letter stays muted after the menu closes, PressLetter for tests);
  game.Info.PlayerStep
  (seat count must be a multiple of 2) + session check + lobby text; one Register line in
  cmd/party/main.go; CI package list; README and guide.
- All art generated in code from characters/avatar tools, committed as PNG with a freshness test.
  Side-view attacks: a stride/bob frame plus the prop sprite moved at the hand by the renderer
  (the exported Pose cannot raise an arm in side view). Casts are drawn in front view. A real
  reaching pose would need one optional Pose field in characters/avatar (zero value = today's art).
