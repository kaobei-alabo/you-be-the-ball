# 社畜亂打 — map chapter: 「爆肝特區」 (v2, after the three reviews; owner's later decisions noted below)

Working design. This chapter replaces `design.md`'s sections "Map (one screen,
768x432, no camera)" and "Minions". Everything else in the draft (the 14 社畜, keys, aim rules,
control rules, levels, flow) stays, with the line-by-line changes listed in section 12.

Every coordinate is in world pixels at 1x. The origin is the top-left, x goes right and y goes down.
The map is point-symmetric about the centre (1280,720): anything blue at (x,y) has a red twin at
(2560-x, 1440-y). A rectangle (x0,y0,x1,y1) has the twin (2560-x1, 1440-y1, 2560-x0, 1440-y0). All
geometry below was checked with a throwaway script (walk grid, symmetry, overlaps, shortest paths)
and rebuilt independently by a reviewer: 0 asymmetric cells, no walkable cell under a lane building,
everything reachable, shortest paths within about 2% of section 8.

What changed in v2: minions are again the main XP source (section 7); auto-aim skips buildings
that cannot be damaged and idle camps you are not standing in (sections 4 and 6); a camp that cannot
hit back resets; displacement on minions and immovable creatures is defined (sections 5 and 6);
from 15:00 社畜 deal full damage to a 總公司 (section 8); level timings restated from the real start
(section 7); colour, sign, plate and range cues reworked (sections 2 and 10); bigger packed records,
honest delay figures, own-movement prediction and tick-keyed smoothing (section 11).

**Owner's decisions since v2 (2026-12-14).**
- The game is drawn in 3D with Tetra3D inside the existing Go app, for Apple Silicon Mac laptops
  only. Pixel coordinates below still define the map (32 map pixels = 1 world unit).
- Minions: unchanged from this chapter. Waves of 2 派遣人員 + 1 工讀生 leave on the plain 20 s timer;
  buildings (which shoot minions first) and the lane fights thin them; the limit of 9 alive per
  lane per team is only a safety limit (about 36 on the map in normal play, 54 at the very most).
  A hard limit of 3 per lane was considered and dropped: measured drawing cost is comfortable up
  to about 100 minions on one screen, so the limit is not needed for speed.
- Picture size: the 3D view may be drawn larger than the app's 768x432. Proposed: a high setting
  with the 3D view at 1536x864 and the 2D HUD drawn at 2x (same layout, crisp pixels), and a low
  setting at 768x432. Both show the same ground area, so the larger size adds detail, not field
  of view. It needs a shared change in the app, whose logical screen is fixed at 768x432 today.
  Unmeasured: the graphics chip's cost at 1536x864 on an M1 Air.

---

## 1. Overview

「爆肝特區」 is a 2560x1440 office district at 9 pm. It is 16:9 like the window and about 14 visible
windows in area. 慣老闆科技 (blue, glass and LED) has its 總部 in the bottom-left corner. 大餅文化傳媒
(red, brick and neon, with a giant spinning pie on the roof) has its 總部 in the top-right corner.

Three streets join the two corners:
- 上路 「責任制路」 (white LED lamps) runs up the west edge and along the north edge.
- 下路 「共體時艱路」 (orange sodium lamps) runs along the south edge and up the east edge.
- 中路 「爆肝大道」 (violet billboard lamps) climbs through the middle as a staircase of city blocks.

The three lanes have almost the same length (3296 / 2959 / 3296 px). All three waves meet on one
diagonal: 「宵夜街」, a 96 px night-market street of lanterns and food stalls. It is the dividing line
between the two halves, with a neon 「巨無霸雞排」 roundabout at the map centre.

Between the streets lie solid office blocks, drawn as rooftops. Narrow 64 px alleys (巷/弄) cut
through them to clearings with neutral camps:
- a paper-jamming copier;
- a gang of gossiping mugs;
- a meeting that never ends;
- two punch clocks on the night market that sting everyone nearby.

Each team has 7 office buildings: a 營業所 and a 分公司 on each lane, plus its 總公司. The same map,
with every lane, building and camp open, is used for 1v1, 2v2 and 3v3. Only two numbers change with
team size: building HP and neutral-camp XP.

A 3v3 should last 12-18 minutes (a playtest target, see section 8). At 15:00 「末班捷運」 opens the
headquarters to full damage and lengthens respawn. At 20:00 「大樓熄燈」 ends the match on remaining
building health.

Originality: the map uses only genre conventions (corner bases, three lanes, a dividing line, alleys
with camps). It has its own proportions: a 16:9 street grid, a staircase middle, lanes of almost
equal length, two buildings per lane, a divider that runs from the top street to the bottom street,
and one big and one small jungle per team. There is no river, rune, shop or boss, and every name,
landmark and creature is our own.

### ASCII sketch (1 character = 48x48 px; 53 x 30)

```
#####################################################
#####################################################
##.================================================##
##===============================================R=##
##=================================================##
##===.#######...::.#######..#################.=====##
##===#1######..##::.######.#7########8######.======##
##===#######....#.::...###.################.=======##
##===#######..C....::..##....##================#===##
##===#######....###.:K.....T...===============##===##
##===#######..#####..::.#......==============.##===##
##===#######..######..::.######===#######..#####===##
##===#######..#########::...###===7###8##..#####===##
##===#2##.....#####..=============######........===##
##===####..M..#####.==============######........===##
##===.........#####=======*=======######..M.####===##
##===.........#####=============..######....###8===##
##===######.##2###1====##...::.#########.#######===##
##===#####..#######====######::...######.#######===##
##===###===============#....#.::...#####.#######===##
##===##===============....T....:K..##....#######===##
##===.================.#....##..::.....C.#######===##
##========################.####..::.#....#######===##
##=======#######2#######1#.#######::.#..#######7===##
##======.#################..######.::...########===##
##=================================================##
##=B===============================================##
##.================================================##
#####################################################
#####################################################
```

Legend:
- `#` solid office block (rooftops); `=` lane street; `.` plaza, alley or clearing; `:` 宵夜街.
- `B` / `R` are the blue and red 總公司. `1` / `2` are the blue 營業所 / 分公司; `7` / `8` are the red
  營業所 / 分公司.
- `C` 卡紙影印機, `M` 開不完的會, `T` 八卦馬克杯, `K` 打卡鐘, `*` 宵夜圓環.
- At this scale the 64 px alleys look broken in places. The coordinates below are what counts.

---

## 2. World size, scale, what is walkable

### Size
- World: 2560x1440 px, 16:9.
- The visible world at 1x is 768x336 (screen y 28-364), so the map is 3.33 views wide and 4.29
  views tall: 14.3 views in area.
- The outer 96 px on every side is solid rooftop. The playable area is x 96-2464, y 96-1344, so the
  camera never shows void.
- Walkable ground is about 1.97 million px², about 53% of the playable area.

### Representation (static code data, never in the state)
The map is a package of constants shared by the rules and the view (for example
`games/shechu/internal/world`). It holds the shape list, the lanes, the buildings, the camps and
their areas, the named areas, the landmarks and the spawn points.

At match start, host and guests build the same **walk grid**:
- 160 x 90 cells of 16 px.
- A cell is walkable if its centre (16i+8, 16j+8) is inside the playable area and inside at least one
  walkable shape.
- Shapes are axis-aligned rectangles (half-open: x0 <= x < x1), three diagonal bands (a point
  counts if it is within half the width of the segment) and three circles.
- Every rectangle edge is a multiple of 16, so the grid is exactly point-symmetric (checked: 0
  asymmetric cells).
- With a 24x24 foot, every walkable cell outside the two 總公司 boxes is reachable from both
  respawn points (checked).

Walkable shapes. Blue-side rectangles are listed with their red twins; shared shapes are listed once.

| Shape | Blue (x0,y0,x1,y1) | Red twin |
|---|---|---|
| Base plaza 員工廣場 | 96,1056,384,1344 | 2176,96,2464,384 |
| 上路 west leg / 下路 east leg | 96,256,256,1056 | 2304,384,2464,1184 |
| 上路 north street / 下路 south street | 96,96,2176,256 | 384,1184,2464,1344 |
| 中路 H1 / H3 | 384,896,1088,1056 | 1472,384,2176,544 |
| 中路 V1 / V2 | 928,640,1088,1056 | 1472,384,1632,800 |
| 中路 H2 (shared, self-symmetric) | 928,640,1632,800 | — |
| 中路 base ramp 公司大門車道 (band, width 160) | segment (176,1264)-(464,976) | (2384,176)-(2096,464) |
| 大會議室 / 提案室 (meeting camp clearing) | 432,608,656,816 | 1904,624,2128,832 |
| 便當弄 / 業配弄 (to 上路 / 下路) | 256,736,432,800 | 2128,640,2304,704 |
| 外送弄 / 公關弄 (to 中路) | 512,816,576,896 | 1984,544,2048,624 |
| 通宵影印室 / 打樣室 (copier camp clearing) | 576,320,768,480 | 1792,960,1984,1120 |
| 抽菸弄 / 熬夜弄 (to the side street) | 640,256,704,320 | 1856,1120,1920,1184 |
| 影印巷 / 改稿巷 (copier to meeting room) | 592,480,656,608 | 1904,832,1968,960 |
| 打卡弄 / 截稿弄 (to the night-market plaza) | 768,368,896,432 | 1664,1008,1792,1072 |
| 慣老闆茶水間 / 大餅茶水間 (mug camp clearing) | 1152,896,1344,1056 | 1216,384,1408,544 |
| 零食弄 / 茶包弄 (to 中路) | 1088,944,1152,1008 | 1408,432,1472,496 |
| 插座巷 / 八卦巷 (to the side street) | 1248,1056,1312,1184 | 1248,256,1312,384 |
| 請假弄 / 摸魚弄 (to 宵夜街) | 1344,944,1488,1008 | 1072,432,1216,496 |
| 宵夜街 (band, width 96, shared) | segment (800,240)-(1760,1200), on the line y = x - 560 | — |
| 南夜市廣場 / 北夜市廣場 (circles r 120, centres on the 宵夜街 line) | centre (1552,992) | centre (1008,448) |
| 宵夜圓環 (circle r 128, shared) | centre (1280,720) | — |

Ownership of the halves: blue's half is where y > x - 560 (the side of 宵夜街 toward the blue
corner). Red's half is the rest. The 慣老闆茶水間 lies on blue's half and the 大餅茶水間 on red's.

### What blocks, and how
- **Solid:** every non-walkable cell, plus the two 總公司 boxes, which stand on plaza ground (each
  box also lies inside the ends of all three of its lanes' bands).
- **Lane buildings:** they sit in block ground beside the lane, touching the band edge, so they
  change no walkable cell. Fallen buildings stay solid as ruins.
- **Units:** they never block each other (soft separation, as in the draft).
- **Unit position** is the ground point (shadow centre). The sprite is drawn upward from it, and every
  reach, range and radius uses this point. Draw order is by y.
- **Walking (社畜 and moving creatures):** a 24x24 foot square around the ground point must stay on
  walkable cells and outside solid boxes. Move x and resolve, then move y and resolve, so units slide
  along walls. There is no path-finding.
- **Dashes, charges, run-throughs, knockbacks and pulls on 社畜 and moving creatures:** swept in 8 px
  substeps. Each stops at the last free substep before the first solid cell or box. This replaces
  "clamped to the lane band".
- **Warps** (突擊檢查, the 限時動態 return, the 董事長立牌 placement, swaps) are placed, not swept:
  - The unit goes to the target point if it is free.
  - Otherwise it goes to the nearest free point within 48 px.
  - Otherwise it goes to the last free point on the straight line from the caster.
- **Minions** never test the walk grid; their own rule (band clamp, including after displacement) is
  in section 5.
- **The copier and the clock** never move: knockback, pull and swap do nothing to them (section 6).
- **Shots, auto-aim and areas ignore walls.** The view is top-down and paper flies over the roofs;
  there is no line-of-sight check. The view draws building shots as arcs over the roofs, and the
  range outline in section 10 shows where a building can reach.
- **One exception:** an ability that moves its caster *to* a target picks the nearest valid target
  with a clear straight line on the walk grid. These are 陌生開發, 送水來了, 跑腿 and 轉正機會. The
  check is a grid walk along the segment, a few dozen cells. This stops a dash from wasting itself
  on a wall between two lanes.

### Look and landmarks (for the artist)
- **Two halves, told by more than paving.** Under orange or violet light, grey-blue granite and
  terracotta both read brown, so the half never depends on paving alone:
  - Blue half: grey-blue granite pavement, **blue-painted curbs**, a **blue 慣老闆 banner on every
    lamp post**, glass curtain walls with cold white office light, LED tickers (「績效好 大家好」)
    and rows of scooters.
  - Red half: terracotta pavement, **red-painted curbs**, a **red 大餅 banner on every lamp post**,
    red brick, warm tungsten windows and neon billboards (「明年一定分紅」, 「大餅 人人有份」).
- **Lamp colour per lane:** white 上路, violet 中路, orange 下路, shown only on the lamp heads and in
  small light pools under them, never as a tint over the whole ground. The lamp heads and the green
  signs tell the lane; curbs and banners tell the half.
- **Blocks:** rooftops with water tanks (水塔), air conditioners, illegal tin additions (鐵皮加蓋),
  and a few lit windows of people still at their desks.
- **宵夜街:** lantern strings, stalls along both edges (鹽酥雞, 滷味, 蚵仔煎, 珍奶) and yellow paving.
  - Arches: 「宵夜街 北口」 at (736,176) and 「宵夜街 南口」 at (1824,1264).
  - The 「巨無霸雞排」 neon sign stands on the roundabout.
- **Road signs:** green signs every 320 px along every lane. Every sign shows **both directions**,
  with arrows that match the direction on screen, for example 「← 慣老闆科技總部｜大餅文化傳媒總部 →」
  on a horizontal street and 「↓ 慣老闆科技總部｜大餅文化傳媒總部 ↑」 on 上路's west leg. Under it, in
  small type, the street and 段 as flavour (「共體時艱路 二段」). The 段 are numbered from the blue
  end like a real address and carry no gameplay meaning:
  - 一段: base to the blue 營業所;
  - 二段: on to 宵夜街;
  - 三段: on to the red 營業所;
  - 四段: into the red base.
- **Landmarks** (blue position, red twin):
  - 上路 corner: 「全年無休便利商店」 (176,176), glowing white. Twin at 下路's corner:
    「準時下班紀念館（已閉館）」 (2384,1264), a dark building with one lit sign.
  - 中路 lower bend: 「機車海」 (1008,976), hundreds of scooters with helmets on the mirrors. Twin:
    「手搖飲排隊人龍」 (1552,464).
  - 中路 upper bend: 「捷運加班站 2號出口」 (1008,720). Twin: 「攝影棚後門 錄影中」 (1552,720), with a
    red lamp.
  - By the blue 下路 營業所: 「早餐店（鐵門：明早6點）」 (1176,1264). Twin by the red 上路 營業所: a giant
    LED billboard (1384,176).
- **Fallen buildings:** blue ones show 「吉屋出租」 and red ones 「店面頂讓」.
- **Art cost:** the whole static ground (tiles, blocks, props) is rendered once at match start into
  one 2560x1440 image (about 15 MB) and drawn as a sub-image each frame. If a weak laptop struggles,
  switch to 512x512 chunks.

---

## 3. The three lanes

All lanes are 160 px wide (centreline ±80), curb to curb. That is 48% of the view height: a lane
fight is fully on screen, a 170 px ranged reach covers the street, and melee has to close in.

| Lane | Name | Lamps | Centreline polyline, blue 總公司 to red 總公司 | Length | Midpoint (where the waves meet) |
|---|---|---|---|---|---|
| 上路 | 責任制路 | white LED | (176,1264) → (176,176) → (2384,176) | 3296 | (736,176), 宵夜街 北口 |
| 中路 | 爆肝大道 | violet | (176,1264) → (464,976) → (1008,976) → (1008,720) → (1552,720) → (1552,464) → (2096,464) → (2384,176) | 2959 (2 x 407 ramps + 3 x 544 + 2 x 256) | (1280,720), 宵夜圓環 |
| 下路 | 共體時艱路 | orange sodium | (176,1264) → (2384,1264) → (2384,176) | 3296 | (1824,1264), 宵夜街 南口 |

- Red reads the same polylines backwards.
- The two 45-degree ramps of 中路 run out of each base plaza's inner corner.
- 中路 is 10% shorter (2959 against 3296), as is usual in the genre. Its waves meet about 3 s
  earlier.
- Gaps between bands: 上路's north street and 中路's H3 are 128 px apart, and so are 中路's H1 and
  下路's south street. Those blocks hold the inner buildings.

---

## 4. Buildings

Seven per team, 14 in all. Positions are static map data. Only HP, flags and the shot cooldown
travel in the state (section 11).

### Table
Notes for reading the table:
- "d" is the distance along the lane from the team's own 總公司 centre.
- Reach and range are measured from the box edge to the unit's ground point, as in the draft.
- HP is for 3v3; for 1v1 and 2v2 see section 9.

| Team | Lane | Tier | Name | Box (x0,y0,x1,y1) | Centre | Size | HP | Damage | Range | d |
|---|---|---|---|---|---|---|---|---|---|---|
| Blue | 上路 | 營業所 | 慣老闆 責任制路營業所 | 256,256,320,352 | 288,304 | 64x96 | 1800 | 70 / 1.0 s | 200 | 960 |
| Blue | 上路 | 分公司 | 慣老闆 北區分公司 | 256,608,328,720 | 292,664 | 72x112 | 2400 | 80 / 1.0 s | 200 | 600 |
| Blue | 中路 | 營業所 | 慣老闆 爆肝大道營業所 | 864,800,928,896 | 896,848 | 64x96 | 1800 | 70 / 1.0 s | 200 | 1079 |
| Blue | 中路 | 分公司 | 慣老闆 中區分公司 | 672,784,744,896 | 708,840 | 72x112 | 2400 | 80 / 1.0 s | 200 | 651 |
| Blue | 下路 | 營業所 | 慣老闆 共體時艱路營業所 | 1144,1088,1208,1184 | 1176,1136 | 64x96 | 1800 | 70 / 1.0 s | 200 | 1000 |
| Blue | 下路 | 分公司 | 慣老闆 南區分公司 | 740,1072,812,1184 | 776,1128 | 72x112 | 2400 | 80 / 1.0 s | 200 | 600 |
| Blue | — | 總公司 | 慣老闆科技總部 | 124,1192,228,1336 | 176,1264 | 104x144 | 3600 | 110 / 1.0 s | 210 | 0 |
| Red | 下路 | 營業所 | 大餅 共體時艱路營業所 | 2240,1088,2304,1184 | 2272,1136 | 64x96 | 1800 | 70 / 1.0 s | 200 | 960 |
| Red | 下路 | 分公司 | 大餅 南區分公司 | 2232,720,2304,832 | 2268,776 | 72x112 | 2400 | 80 / 1.0 s | 200 | 600 |
| Red | 中路 | 營業所 | 大餅 爆肝大道營業所 | 1632,544,1696,640 | 1664,592 | 64x96 | 1800 | 70 / 1.0 s | 200 | 1079 |
| Red | 中路 | 分公司 | 大餅 中區分公司 | 1816,544,1888,656 | 1852,600 | 72x112 | 2400 | 80 / 1.0 s | 200 | 651 |
| Red | 上路 | 營業所 | 大餅 責任制路營業所 | 1352,256,1416,352 | 1384,304 | 64x96 | 1800 | 70 / 1.0 s | 200 | 1000 |
| Red | 上路 | 分公司 | 大餅 北區分公司 | 1748,256,1820,368 | 1784,312 | 72x112 | 2400 | 80 / 1.0 s | 200 | 600 |
| Red | — | 總公司 | 大餅文化傳媒總部 | 2332,104,2436,248 | 2384,176 | 104x144 | 3600 | 110 / 1.0 s | 210 | 0 |

Looks:
- 營業所: blue is a glass kiosk with a blue LED logo; red is a shopfront studio with a red
  「錄影中」 lamp.
- 分公司: blue is a glass mid-rise; red is a brick mid-rise with a billboard.

Placement:
- Each lane building stands beside its band on the inner side, touching the band edge, with its
  box on block ground. Melee reaches it from the street, and minions never need to walk around it.
- Every range (200 / 210) is above the longest buffed 社畜 reach (190), so nobody hits a building
  for free. A 160 px band is always fully inside the range.
- From 營業所 to the wave meeting point:
  - along the lane: 688 (blue 上路 / red 下路, the "corner" lane), 400 (中路), 648 (the "long" lane);
  - straight line from the box edge: 424 / 361 / 621.
  - All are beyond range, so waves clash outside tower fire.
  - Each team has one corner lane and one long lane, mirrored, so it is fair.
- The inner ring overlaps on purpose:
  - 南區分公司's box is 16 px from 中路's band, so it also guards 中路 near the base.
  - 共體時艱路營業所 reaches the east edge of 中路's lower bend.
  - The 總公司 covers the start of all three lanes.
  - The twin red buildings do the same. 上路 (blue) and 下路 (red) have no such help: each team's
    corner lane is its softest. This is mirrored and fair, but watch it in playtests.
  - Because buildings of one lane sit within reach of another, the aim rule below keeps locked
    buildings out of every search, and section 10 draws each enemy building's range outline.

### When a building can be damaged (unlock order)
1. A 營業所 can always be damaged.
2. A 分公司 only after the 營業所 of the same lane has fallen.
3. A 總公司 only after any one of its team's three 分公司 has fallen, or from 15:00 (末班捷運)
   whatever still stands.

The old rule, "Cannot be damaged until its own 分公司 has fallen", becomes rule 3. "Its own 分公司"
was a single building; now any one of three opens the 總公司.

A building that cannot be damaged yet shows a padlock plate 「施工中」 and is drawn hollow on the
minimap. Damage that reaches it anyway (an area, a minion) shows 0 and does nothing.

### Aim: dead and locked buildings are not targets (new)
**Normal attacks and every aimed 社畜 ability skip fallen buildings and buildings that cannot be
damaged yet.** Holding Space next to a padlocked 分公司 therefore hits the next valid enemy in reach
(the 營業所 that guards it, a minion, a 社畜) or nothing. Example: a red marksman at (800,1000) on
中路 H1 is 118 px from the blue 中區分公司 box and 122 px from the blue 中路 營業所 box; while the
營業所 stands, the 分公司 is locked, so she shoots the 營業所.
- Areas still touch every building in them (locked ones take 0).
- 全棟停電's building disable is not a damage aim: it takes the nearest standing enemy building
  within 160 px, locked or not (a locked building still shoots).
- Minions keep their own lane order (section 5) and never meet a locked building on it.

### Unchanged rules
- Every 社畜 hit deals 50% to buildings. Minion hits deal 100% (kept: waves stay the siege tool).
  The only exception: from 15:00 社畜 hits deal 100% to a 總公司 (section 8).
- A building with no enemy minion within 200 px takes 70% less damage, until 15:00.
- Targeting is unchanged: the current target, then the nearest minion, then the nearest 社畜, with
  the switch-to-aggressor rule. Buildings ignore neutral creatures and rank the decoy after minions.
- 全棟停電 silences an enemy building within 160 px for 4 s.
- The 總公司 heals allies within 90 px by 8% max HP per second.

### XP from buildings
When a 營業所 falls, every living 社畜 of the other team gets 100 XP. A 分公司 gives 150, as in the
draft.

---

## 5. Minions

**Waves.**
- Each 總公司 sends a wave down each of its three lanes at the same tick: 2 派遣人員 and 1 工讀生.
- Their stats are the draft's: 派遣人員 300 HP, 18 damage / 1.0 s, reach 30; 工讀生 200 HP,
  24 damage / 1.2 s, reach 110. Both walk at 60 px/s and grow +6% HP and damage per minute.
- XP for killing them is in section 7 (派遣人員 12, 工讀生 18).
- Each tick of waves is 9 minions per team and 18 on the map.

**Timing.**
- The first wave leaves at 0:10 on the match clock, after the 3-2-1, so players can walk out with
  it.
- Then one wave every 20 s, or every 14 s with 節奏 加班.

**Door spots** (owner's decision of 2026-12-16: "minion walk out of 總公司"). Each wave appears at its
own 總公司's door and walks out down its lane, at d = 100 along each lane for the 工讀生 and d = 128
for the two 派遣人員 (the same d on all three lanes):
- Blue 工讀生: 上路 (176,1164), 中路 (247,1193), 下路 (276,1264); the 派遣人員 28 px further on at
  ±20 px across: 上路 (156,1136) and (196,1136), 中路 (252,1159) and (281,1188), 下路 (304,1244) and
  (304,1284).
- Red: the half-turn twins: 工讀生 上路 (2284,176), 中路 (2313,247), 下路 (2384,276).
- Every spot is free minion ground and no foot touches the box. 中路 leaves the box on a diagonal and
  is the tightest: the smallest common door is d = 91, where its 工讀生's foot touches the box's east
  edge; at d = 100 that foot is 6.75 px clear (上路 16 px, 下路 36 px). `world.Check` covers the door
  spots, the clear spots and the walk out (`TestDoorSpots`, `TestMinionCorridorIsFree`).

**On its way out.** A minion is "on its way out" from the door until it has walked 193 px along its
lane (`world.WaveShift`), to its clear line at d = 293 (工讀生) or d = 321 (派遣人員): exactly where
waves appeared from M4 until 2026-12-16. An undisturbed wave takes 3.2-3.3 s (192-198 ticks). Until
then:
- Nothing can aim at it, hit, damage, heal, control or move it: attacks, aimed abilities, circles,
  lines, 爆紅's chain, charges, knockbacks and pulls, buildings and creatures all skip it, and a hit
  or effect meant for it does not land (`TestLeavingIsUntouchable`).
- It does not attack and has no target; it walks its lane at its own offset.
- It does not count as an enemy minion near a building for the 70% protection.
- Minions do not push it and it does not push them (the minions of one leaving wave still keep apart
  among themselves). 社畜 never push minions in any case.
- It gives nothing: it cannot be killed, so no XP, and it counts in nothing at the end of a match.
- Guests see it in the picture: its record carries the out-of-play bit a fading creature uses (no
  extra byte). It is drawn as a steady ghost at 45% with no team ring (rings need 50%) for as long
  as the bit is set, and goes whole over 0.2 s on the picture the bit clears, so what a player sees
  changes on the tick it can be hit (`view/leaving.go`, `TestLeaveAlpha`).
- Once its distance along the lane reaches its clear line it is an ordinary minion for good, the same
  tick for twins.
- Why: because an attack aims at the nearest enemy, a wave standing at the door soaked every attack on
  the 總公司 and before 15:00 a 總公司 was nearly impossible to take. The clear line is the smallest
  whole distance (193 px) that puts every minion becoming ordinary more than the longest 社畜 reach
  (190 px, 工程師 under 通宵加班) from anyone standing at the box, measured both at the clear spots
  (190.2 px, `TestWavesClearOutOfReach`) and where each minion of three real waves actually stands
  the tick it clears (190.6 px, `TestWavesBecomeOrdinaryOutOfReach`). The lanes, the meeting points
  and the mirror are unchanged; the 總公司 (range 210) covers the whole walk out.
- Formation: the two 派遣人員 walk side by side at ±20 px across the lane, and the 工讀生 walks 28 px
  behind.

**Cap.**
- At most 9 alive per lane per team: 27 per team, 54 on the map. This replaces "at most 12 per team".
- Minions on their way out count toward the cap: it bounds how many there are.
- A wave that would go over the cap spawns only the minions that fit, 派遣人員 first.

**Path (no path-finding).**
- Each minion keeps its lane and steers to the point 40 px ahead of its projection on the lane
  polyline.
- Its position is clamped to within 80 px of the polyline, which covers the band including the
  corners. The band is clear of walls and lane buildings; the only solid thing in it is the 總公司
  box at each end. Minions are pushed out of that box (to its nearest edge) and stop at reach of it.
  So minions never touch the walk grid.
- Soft separation keeps them from stacking.

**Displacement on minions** (退件, 送水來了, 臨時開會, 幫您轉接 and any other knockback, pull or swap):
the move is swept in 8 px substeps against building boxes only (it stops at the first box), then
the result is clamped into the minion's own band and pushed out of the 總公司 box. Example: 主管 in
外送弄 at (544,880) pulls a 中路 minion 70 px toward him; it ends at the band's north curb, not in the
alley. A swap puts the minion at the clamped point too. A knockback never pushes a minion into a
building; the next tick it walks back onto its line.

**Target.**
- First, the nearest enemy minion or 社畜 (or the decoy) within 150 px whose ground point is within
  140 px of this lane's centreline. The minion itself stays in the band, so a 工讀生 can shoot
  someone standing just inside an alley mouth, but nobody is chased into the jungle.
- Otherwise, the next enemy building *of this lane*: 營業所, then 分公司, then 總公司. By this order a
  minion only reaches the 總公司 after its lane's 分公司 fell, which has already opened it.
- A target that leaves the corridor is dropped, and the minion walks back onto its line.
- Minions ignore other lanes' buildings and neutral creatures, and creatures ignore minions.
- Tie-breaks must not depend on team or seat. Use distance, then HP %, then a mirror-invariant
  spawn index. A test: a match in which nobody moves must hold all three lanes at 宵夜街 for 20
  minutes.

**First contact** (from the 工讀生's door at d = 100 at 60 px/s, 193 px and 3.2 s further than
before 2026-12-16; they start trading about 0.3 s earlier at 工讀生 reach):
- 中路: 1380 px = 23.0 s, so contact at about 0:33 at 宵夜圓環 (as built: first throw 0:31.3, first
  swing 0:31.6, the 派遣人員 leading by 28 px and cutting the bends; was 0:28.0 and 0:28.3).
- 上路 and 下路: 1548 px = 25.8 s, so contact at about 0:36 at the two arches (as built: first throw
  0:34.4, first swing 0:34.8; was 0:31.6).
- The first minions die at 0:36.4 (中路) and 0:39.5 (the side lanes) with nobody moving (was 0:33.0
  and 0:36.2).
- All three meeting points lie on 宵夜街, and both teams' waves get there on the same tick.

**Steady state.**
- Two equal waves (800 HP and 56 dps per side at 0:00) wipe each other in about 14 s (800 / 56 =
  14.3), before the next waves arrive.
- So a lane holds at 宵夜街 on its own, with about 1-2 waves per team per lane alive (about 36 on the
  map).
- Only a lane that is being pushed reaches the cap.
- A pushed lane drifts back toward 宵夜街 within 2-3 waves, because the defender's building helps kill
  each attacking wave.

**From 15:00 (末班捷運)** minions do not change. Their growth is already +90% by then.

---

## 6. Neutral camps

There are 8 camps and 16 creatures. Each team's half holds three camps (copier, mugs, meeting), mirror
twins of each other, and the two punch clocks sit on 宵夜街, one in each half's plaza. No gold, no
buffs, no runes: camps give XP only.

| Camp | Creatures | Blue-half home | Red-half home | Stats (at 0:00) | Behaviour | XP (3v3) | Respawn | Leash |
|---|---|---|---|---|---|---|---|---|
| 卡紙影印機 (copier) in 通宵影印室 / 打樣室 | 1 copier, 64x56, does not move | (672,400) | (1888,1040) | 1000 HP; shoots a paper sheet, 32 damage / 1.4 s, range 200 | 「卡紙」: after every third shot it jams for 2 s (red light, bubble 「卡紙 請洽總務」) and cannot attack. That is the window to hit it for free. | 42 | 75 s | 220 |
| 八卦馬克杯 (gossiping mugs) in 慣老闆茶水間 / 大餅茶水間 | 3 mugs, 24x24 | (1248,976) | (1312,464) | 280 HP each; melee 16 / 1.0 s, reach 30, 80 px/s | Idle, they huddle with bubbles (「欸你知道嗎…」). 「傳開了」: when one is hit, all three aggro on the hitter. Each time one breaks, the survivors gain +25% attack speed (stacking) and shout 「我就說吧」. | 13 each, 39 | 75 s | 220 |
| 開不完的會 (the meeting that never ends) in 大會議室 / 提案室 | 1 白板怪 (whiteboard), 56x64; 2 便利貼 (sticky notes), 16x16 | (544,712) | (2016,728) | Whiteboard: 1600 HP, slam 45 / 1.6 s, reach 50, does not move (a solid box, like the copier and the clock; the owner's M5 rule). Notes: 160 HP, ranged 12 / 1.0 s, reach 100, 90 px/s | 「會議延長」: every 10 s the slam also roots its target 0.75 s (counts for the chain limit). 「待辦事項未結」: while any note lives, the whiteboard takes 50% less damage. | 72 + 2 x 12 = 96 | 75 s | 220 |
| 打卡鐘 (punch clock), shared | 1 clock, 48x64, does not move | 南夜市廣場 (1552,992), on the line | 北夜市廣場 (1008,448), on the line | 1400 HP, no attack | 「整點打卡」: while awake (hit in the last 6 s) it rings every 4 s. The ring is drawn 0.6 s ahead, then every 社畜 of *both* teams within 200 px takes 60 damage (「嗶！」). With no damage for 6 s it falls asleep and returns to full HP. | 90 (shared within 300 px) | 90 s | — (does not move) |

### Camp areas (new; used by aim and respawn)
Each camp has an **area**: its clearing plus the alleys that open onto it. By construction no area
touches a lane band.

| Camp | Area (blue side; red is the twin) |
|---|---|
| Copier | 通宵影印室 + 抽菸弄 + 打卡弄 + 影印巷 |
| Meeting | 大會議室 + 便當弄 + 外送弄 + 影印巷 |
| Mugs | 慣老闆茶水間 + 零食弄 + 插座巷 + 請假弄 |
| Clock | its 夜市廣場 circle (r 120) |

(影印巷 belongs to both the copier and the meeting.)

### Common rules
- **First spawn at 1:00**, after the first wave clash. Respawn as a whole camp, counted from the last
  creature's death. **The respawn waits only while a 社畜 stands in that camp's area** (no longer
  "within 200 px of home", which let a laner at 北口 block the copier).
- **Growth:** +6% HP and damage per minute, the same number as minions. XP does not grow.
- **Idle and awake.** A camp is *idle* until a 社畜 damages one of its creatures (area and chain
  effects included); it is then *awake* until it resets or dies. An awake camp targets the most
  recent attacker. The clock's own awake/asleep rule is in the table.
- **Opening on an idle camp (new):** an auto-aim search (normal attack or aimed ability) may pick a
  creature of an idle camp only if the 社畜's ground point is inside that camp's area. From a lane,
  holding Space or casting 觸及率 never wakes a camp. Area effects and 爆紅 jumps that happen to touch
  an idle creature still hit it and wake it. Once a camp is awake, it is a normal target from
  anywhere.
- **Aggro switch:** if the current target leaves the leash circle (220 px around home), the camp
  switches to the nearest 社畜 inside the circle that damaged the camp in the last 4 s.
- **Reset**, whichever comes first:
  - no 社畜 is left for the aggro switch;
  - no 社畜 damage to the camp for 4 s;
  - **(new) the camp has taken damage while none of its creatures dealt damage for 4 s.** This stops
    farming a camp over a wall (a mug stuck against a clearing wall, or the whiteboard, which never
    moves, hit from beyond its 50 px reach): stand and take it, or it resets. The copier and the clock
    are exempt: the copier's 200 px range ignores walls and its jam lasts only 2 s, and the clock's
    ring is wider than every reach.
  On reset the camp fades for 0.5 s (untargetable) and reappears at home at full HP. Its warp
  counter goes up, so screens snap. There is no walking home and no path.
- **Kill credit** goes to the team of the 社畜 that dealt the killing blow, per creature. The XP is
  split between that team's living 社畜 within 220 px of the dying creature (300 px for the clock),
  times the team-size factor in section 9.
- **Auto-aim** treats creatures as enemies of both teams, ranked last:
  - a normal attack picks one only when no enemy 社畜, decoy, minion or valid building is in reach;
  - an enemy-aimed ability falls back from enemy 社畜 to minion to creature;
  - abilities whose text says "enemy 社畜" never pick one;
  - area effects and 爆紅 jumps hit them;
  - the idle-camp rule above applies to all of these searches.
- **Control and displacement:**
  - Mugs and notes: every control works; knockback, pull and swap are swept or placed against the
    walk grid like a 社畜's.
  - Copier, whiteboard and clock: they never move and are solid while they stand (nothing walks
    through them; reach to them is to their box's edge). Knockback and pull do nothing to them, and
    幫您轉接 skips them when it looks for a target. Every control but displacement works on the
    whiteboard. Stun, silence and taunt work on the copier (a stunned copier does
    not shoot; a taunted one shoots the taunter). Control does nothing to the clock.
  - Creatures ignore the decoy.
- **No refunds or checks:** creatures give no 轉正機會 refund and no assist, and count for no
  "teammates within" check.
- **Distance from lanes:** camp homes are 144-192 px from the nearest lane band edge (copier 144,
  mugs 160, meeting 184, clocks 192). That is inside normal ranged reach, which is why the idle-camp
  rule is needed; with it, laning never wakes a camp. An awake copier still fires 200 px, so someone
  who opens on it and steps back into 上路 gets shot there.
- **Fairness:** blue's camps are on blue's half and red's are their exact twins. Both clocks stand on
  the 宵夜街 line itself. Blue walks 14.3 s to the 北 clock and 15.6 s to the 南 one; for red it is
  the reverse, so it evens out.

Difficulty, checked against the kits:
- A level-1 marksman (about 55 dps) needs about 18 s for the copier and takes about 300 damage.
- The meeting camp wants level 3-4 or two 社畜.
- The clock is free XP only for a team that holds the plaza. Its 200 px ring is wider than every
  reach, so a contested clock hurts both sides.

---

## 7. Experience and levels on this map

The curve (cumulative 100, 220, 360, 520, 700, 900, 1120), the per-level stats, ability 3 at level 3,
and kill XP (100 + 20 x victim level, split with assists) are all unchanged.

What changes:
1. **Minion XP is flat:** a 派遣人員 is worth 12 and a 工讀生 18 (a wave is 42), split between allied
   社畜 within 220 px. This replaces "20 x team size". With three lanes, a player levels by where they
   stand, and there are always at least as many lanes as players, so the old team-size scaling
   (which assumed everyone shared one lane) no longer fits.
2. **Buildings:** a 營業所 gives 100 to every ally, a 分公司 150.
3. **Camps** (3v3 values, times the team-size factor in section 9): copier 42, mugs 13 each,
   whiteboard 72 + two notes at 12, clock 90.

Why these numbers: the lane is the game. In v1 a wave paid 28 and the camps paid 3-4 times more per
minute than standing in a lane, so with lanes holding on their own the best 3v3 play was to roam the
jungle. Now waves pay 50% more and camps 40% less.

Supply per minute, before kills and buildings:
- One lane: 42 XP per wave x 3 waves/min = 126 XP/min per team.
- Three lanes: 378 per team.
- Own camps (3v3): 42 + 39 + 96 = 177 XP per cycle of about 90 s (75 s respawn plus about 15 s to
  clear) = 118 per team.
- Clocks: 2 x 90 per cycle of about 110 s = 98 for the whole map, contested.
- Team total about 545/min if it took everything (lanes 69% of it). A 3v3 player at perfect farming
  would make about 182/min and reach level 8 at about 7 min. Nobody does that.
- Lane against jungle for one player: standing in a lane pays 126/min, every minute. Clearing pays
  more while it lasts (copier 42 in about 18 s at level 1, clock 90 in about 25 s), but a team's
  three camps hold only 118/min in all, so a full-time jungler earns about what a full-time laner
  does and also leaves the lane's siege and kills to the enemy.

Realistic estimate. Assumptions:
- Each player is within 220 px of dying enemy minions 50% of the time (deaths, walking, jungle).
- A team clears 45% of its own camp XP and takes 30% of the clock XP.
- Kills per team per minute: 0.5 in 3v3, 0.4 in 2v2, 0.25 in 1v1, worth about 180 XP each (victim
  level 4).

| Per player per minute | 3v3 | 2v2 | 1v1 |
|---|---|---|---|
| Lane (126 x 50%) | 63 | 63 | 63 |
| Own camps (118 x factor x 45% / players) | 118 x 1 x 0.45 / 3 = 17.7 | 118 x 2/3 x 0.45 / 2 = 17.7 | 118 x 1/3 x 0.45 / 1 = 17.7 |
| Clocks (98 x factor x 30% / players) | 9.8 | 9.8 | 9.8 |
| Kills (kills/min x 180 / players) | 0.5 x 180 / 3 = 30 | 0.4 x 180 / 2 = 36 | 0.25 x 180 = 45 |
| **Total (steady)** | **120** | **126** | **135** |

The first two minutes are slower: the first minions die at about 0:36-0:40 (waves walk out of the
總公司 since 2026-12-16, section 5), camps open at 1:00, and
kills are rare before about 1:30. Players stand in lanes about 80% of the time then, so lane XP runs
at about 100/min from 0:43. That gives about 170-180 XP at 2:00 in every format, then the steady
rates above. The level times, as estimates (playtest will set them):

| Level | 3v3 | 2v2 | 1v1 |
|---|---|---|---|
| 3 (ability 3, 220 XP) | about 2:30 (2:20-2:50) | about 2:20 | about 2:15 |
| 5 (520) | about 4:50 | about 4:40 | about 4:30 |
| 8 (1120), before building XP | about 9:50 | about 9:25 | about 8:55 |

- Building XP (100 / 150 to every ally from about minute 6) pulls level 8 about 30-60 s earlier.
- The cap is the real comeback: a team that is behind still reaches level 8 by about 12 minutes.
- The camp factor is what keeps 1v1 in line. Without it, a lone 1v1 player would make about 190/min
  (63 + 53 + 29 + 45) and cap at about 6:30-7:00.
- Compared with the old map: there a player standing in the one lane made about 180/min and capped
  at about 6 min of a 6-10 min match. Here the cap comes at about 10 of 12-18 minutes, much as
  before.

---

## 8. Pacing

The walking speed used is 85 px/s (the average of 72-100). Travel distances are shortest walkable
paths on the walk grid from the blue respawn point (296,1144). Red's are identical by symmetry.

**「趕打卡」 (new, one rule).** A 社畜 on its own half (blue: y > x - 560) that has taken no damage in
the last 3 s moves 50% faster (127.5 px/s at 85). It does not stack with other move-speed buffs: the
larger one wins. Dash speeds are unaffected. It shortens the walk back after death and helps
defenders, the only comeback the map has besides the level cap.

| From the blue respawn to | Path | Walk | With 趕打卡 (own half) |
|---|---|---|---|
| 大會議室 (own meeting camp) | 538 px | 6.3 s | 4.2 s |
| Own 營業所: 中路 / 上路 / 下路 | 839 / 878 / 933 px | 9.9 / 10.3 / 11.0 s | 6.6 / 6.9 / 7.3 s |
| 通宵影印室 (own copier) | 895 px | 10.5 s | 7.0 s |
| 慣老闆茶水間 (own mugs) | 1026 px | 12.1 s | 8.0 s |
| 上路 meeting point (via own jungle and 抽菸弄) | 1145 px | 13.5 s | 9.0 s |
| 中路 meeting point, 宵夜圓環 | 1164 px | 13.7 s | 9.1 s |
| 北 clock / 南 clock | 1219 / 1324 px | 14.3 / 15.6 s | about 10-11 s |
| 下路 meeting point | 1589 px | 18.7 s | 12.5 s |
| Enemy 總公司 | 2371 px | 27.9 s | about 23 s (faster only on the own half) |

- Lane to lane through the jungle: 上路 west leg → 便當弄 → 大會議室 → 外送弄 → 中路 is 538 px (6.3 s).
  中路's lower bend → 零食弄 → 茶水間 → 插座巷 → 下路 is 513 px (6.0 s).
- Along 宵夜街: 北口 to 宵夜圓環 is 769 px (9 s); 北口 to 南口 is 1538 px (18 s).

**First contact.**
- Players reach the near meeting points at 0:09-0:14, and the far side lane at about 0:19.
- Minions meet at about 0:33 in 中路 and 0:36 on the side lanes (section 5; as built 0:31.6 and
  0:34.8). Players at the near meeting points wait about 20 s for them.
- Camps appear at 1:00.

**Respawn** is at the fixed points (296,1144) blue and (2264,296) red, 83 px from the 總公司 box, so
inside the 90 px heal zone.
- The time is 6 s + 2 s per level: 8 s at level 1, 16 s at level 5, 22 s at level 8.
- From 15:00 it is x1.5: 33 s at level 8.
- With the walk back, a death in mid-game costs about 25-40 s.

**Time to take a lane.** Three attackers at level 5, about minute 5:
- A 社畜 deals about 65 dps from attacks, which is 32 to buildings at 50%. With abilities, about 43.
  Three of them: about 130.
- The wave at +30% deals 73 dps for the time it lives under the tower (about 15 s against 70 dps),
  about 36 dps on average.
- Total about 166 dps: 營業所 1800 in 11 s, 分公司 2400 in 14.5 s, 總公司 3600 in 22 s.
- Without a wave the 70% reduction leaves 39 dps: 46 s for one 營業所. Waves matter.
- An undefended lane falls from 營業所 to 總公司 in about 50 s of hitting plus about 15 s of walking.
- Defenders respawn at the 總公司 and walk 7-11 s to their own buildings. So one won team fight is
  worth about 1-2 buildings.
- A lone 社畜 cannot back-door: before 15:00 it does 15% damage (50% x 30%) under 70-110 dps of tower
  fire, and after 15:00 it still dies before a 營業所 falls.

**Expected length (playtest targets, not derived).** The phase table is a target for the first
playtests. The numbers above say how fast a lane can fall once a fight is won; how often fights are
won is what playtests will show. The two clocks below are what guarantee the end.

| Phase | 3v3 |
|---|---|
| Laning, first camps | 0-4 min |
| First 營業所 falls (three lanes split the defenders) | 5-8 min |
| 分公司 fall | 8-13 min |
| 總公司 siege | 12-18 min |

- Targets: 3v3 12-18 min, 2v2 11-16 min, 1v1 9-14 min. Never past 20:00.

**What ends a match by 20:00:**
1. Minions grow +6% per minute (x1.9 at 15:00) and buildings do not, so waves bite harder late.
2. **15:00 「末班捷運」.** An announcement plays, and a train of lit carriages crosses the top of the
   screen. From the HUD clock turning orange at 14:00, a countdown is shown. Then, for both teams:
   - (a) both 總公司 can be damaged whatever still stands;
   - (b) the 70% no-minion protection is off for every building;
   - (c) respawn takes 1.5x as long;
   - (d) **社畜 hits deal 100% to a 總公司** (not 50%). Other buildings stay at 50%.

   Why (d): a team fight is usually won away from the base. From 宵夜圓環 the walk to firing range of
   the enemy 總公司 is about 1280 px, 15 s. Three level-8 社畜 deal about 110 dps each at full
   damage, 330 together: 3600 HP in about 11 s. 15 + 11 = 26 s, less than the defenders' 33 s
   respawn. In 2v2: 2880 HP at 220 dps is 13 s, 28 s in all. In 1v1 a lone 社畜 needs its wave to
   hold the 總公司's fire (the wave at x1.9 adds about 106 dps: 2160 HP in about 10 s). So from
   15:00 a won team fight ends the match. Without (d) it was 15 + 22 = 37 s, more than the respawn,
   and many even matches would have run to 20:00. A lone 社畜 still cannot back-door a 3v3 總公司:
   110 dps against 3600 HP is 33 s under 110 dps of fire.
3. **20:00 「大樓熄燈」.** The lights go out and the match ends at once.
   - The winner is the team with the higher share of its total building HP left (current over
     maximum, across its 7 buildings; the team-size factor cancels).
   - If that ties, the team with more 社畜 kills wins.
   - Otherwise it is a draw.

This replaces "Target length 6-10 minutes. Hard cap 15:00".

---

## 9. 1v1 and 2v2 on the same map

The map, the three lanes, the 14 buildings, the 8 camps, the waves and their timing, and the 15:00
and 20:00 rules are identical in every format. Nothing is closed, removed or shrunk.

Only two numbers depend on team size:

| Format | Building HP factor | 營業所 / 分公司 / 總公司 | Camp XP factor | Copier / mug / whiteboard / note / clock XP |
|---|---|---|---|---|
| 1v1 | x0.6 | 1080 / 1440 / 2160 | x1/3 | 14 / 4 / 24 / 4 / 30 |
| 2v2 | x0.8 | 1440 / 1920 / 2880 | x2/3 | 28 / 9 / 48 / 8 / 60 |
| 3v3 | x1.0 | 1800 / 2400 / 3600 | x1 | 42 / 13 / 72 / 12 / 90 |

- Camp XP is rounded to a whole number per creature.
- Building damage and range never change: a lone 社畜 must still respect a tower.
- Why camps scale and minions do not: a body can stand in only one lane, so lane XP per player is
  limited by presence, whatever the team size. Camps can be farmed between waves, so their supply per
  player would triple in 1v1. This is the same idea as the old "20 x team size", applied where it
  still fits.

Unchanged from the draft:
- In 1v1, random pick never gives 主管, 人資, 專案經理 or 秘書.
- In 2v2, random pick never gives a team a second support.
- ~~The short-handed bonus for a disconnected player stays (proposal: +15% per missing teammate).~~
  Owner's decision, 2026-12-16: a computer player takes over a dropped person's seat until they come
  back, so in a match nobody is short-handed for a drop (spec section 11); the rules keep the bonus
  only for the Gather.

**Unattended lanes.**
- Identical waves leave at the same tick from mirrored points, so a lane nobody stands in meets at
  宵夜街 and holds there indefinitely (the deterministic test in section 5). A pushed lane swings
  back to 宵夜街 by itself, so no match is decided by minions nobody watches.
- It is a stored threat: whoever walks over and helps their wave breaks the lane.
- A lone 社畜 with its wave (about 43 + 36 = 79 dps) takes a 1080 HP 1v1 營業所 in about 14 s.

**How the small formats play.**
- **1v1:** each player usually holds one lane while the other two hold themselves. The jungle (about
  6 s between neighbouring lanes) is the rotation route. A kill buys the respawn plus the walk (about
  15-30 s), enough for one building. It is a split-push race of 9-14 minutes.
- **2v2:** one player holds a lane; the other rotates between the second lane, the camps and ganks.
  The punch clocks become the natural place where 2v2 fights start.
- **3v3:** one player per lane early, then the jungle and clocks are contested between waves.

---

## 10. Camera, minimap and the two bars

All of this is local to each screen. Nothing camera-related is in the state, except the end reason
(section 11) that tells every screen the same final shot.

### Colour rule (applies to everything below)
**Blue and red always mean the two teams**, never "friend" or "foe". Friend or foe is shown by
shape. Neutral things (camps, alley plates, alerts) use colours that are not blue or red: green,
white, grey, yellow.

### Screen layout (768x432 at 1x)
- Top bar: y 0-28.
- World view: y 28-364 (768x336), through the camera. The old skyline band (28-64) is gone.
- Bottom bar: y 364-432. The ability bar is at x 0-630 and the minimap at its right end.

### Camera
- **Follow.** The camera's centre is your own 社畜's drawn ground point (section 11: predicted, not
  smoothed), plus a look-ahead:
  - Toward the nearest enemy 社畜 within 400 px: 35% of the offset, capped at ±160 px horizontally
    and ±96 px vertically.
  - With none, in the facing direction: 48 px while you move mostly left or right, **96 px while you
    move mostly up or down** (the view is only 168 px tall on each side of you, while building range
    is 200-210 px and abilities reach 240).
  - The look-ahead eases at about 6/s.
- **Smoothing:** an exponential follow with a time constant of 0.12 s.
- **Snap or ease when you move suddenly.** When your 社畜's warp counter changes (blink, warp, swap):
  within 400 px the camera eases over 0.15 s; farther (respawn, 去開會) it cuts.
- **Clamp and rounding:** the top-left is clamped to x 0-1792, y 0-1104. At an edge your 社畜
  drifts off centre rather than the view showing void, and the 96 px rooftop border means edges
  always show roofs. The position is rounded to whole pixels every Draw, so pixel art never shimmers.
- **Dead:**
  - The camera holds on the spot where you died for 1.5 s, so you see who did it.
  - Then arrows/WASD pan it freely at 480 px/s (view only, clamped), and Attack re-centres it on
    your respawn point.
  - The host ignores movement and presses from a dead 社畜. Presses made while dead are discarded,
    so nothing fires on respawn.
  - At respawn the camera cuts back to you.
- **去開會:** the camera holds on your 總公司.
- **3-2-1 countdown:** the camera starts on your respawn point, under the big map.
- **End phase (4 s):** every camera glides over 0.8 s to the same place, chosen from the end reason
  in the state:
  - a 總公司 fell: that 總公司, collapsing with its 「吉屋出租」 or 「店面頂讓」 sign;
  - 大樓熄燈 (20:00) with a winner, or a forfeit: the losing team's 總公司, whose lights go out;
  - a draw: 宵夜圓環, where the 雞排 sign switches off.
- **Facing:** 社畜 are side-view only. On vertical streets they keep their last left/right facing
  while walking up or down. The rules keep an 8-way facing (the last move direction) for "forward";
  at the start it points at the map centre.

### Staying oriented
- **Building range outlines (new).** Within range + 80 px of a standing enemy building, its range is
  drawn on the ground as a thin dashed line in its team colour: the box grown by 200 px (210 for a
  總公司), with rounded corners. It shows at once that 南區分公司 covers part of 中路 from behind a
  block, and it warns of a tower that is still mostly off screen above or below you. Your own
  buildings' outlines are not drawn.
- **Edge arrows** for units off view, always in the unit's **team colour**:
  - enemies within 400 px: a large arrow with the portrait and the distance;
  - allies, wherever they are: a small chevron with the portrait;
  - a 稽核 flag target within 600 px: its enemy arrow also carries the red 「查」 stamp and blinks.
- **Area plates:** about 30 named areas (each lane 段, each 巷/弄, each clearing, the plazas, the
  arches and the roundabout; rectangles in the map data, the first match wins).
  - A plate shows for 1.5 s at the **top left** of the world view (x 4, y 32), only when you enter an
    area you have not been in for 20 s, and never while you have dealt or taken damage in the last
    3 s. So stepping back and forth across 宵夜街 in a lane fight shows nothing.
  - Lanes get a green road-sign plate with both directions, like the signs in the world:
    「← 慣老闆科技總部｜大餅文化傳媒總部 →」 above 「爆肝大道 二段」 (arrows as on screen).
  - Alleys and clearings get a white-on-dark-grey plate (「抽菸弄」).
  - 宵夜街 gets a yellow lantern plate.
- **Alert line:** centred under the top bar for 2 s (「下路 營業所 遭攻擊」, 「中路 分公司 倒了」,
  kill feed lines). Plates are at the left, the alert line in the centre: they never overlap.

### Minimap
- 128x72 px at 1:20, drawn at screen x 638-766, y 359-431, with a 1 px frame. The frame's top
  reaches 5 px into the world view, which is fine.
- **Static layer, pre-rendered once:** walkable ground dark grey, blocks black, **lane streets in one
  neutral mid-grey** (no lamp colours, no half tint), alleys a darker grey, and 宵夜街 as a pale-yellow
  dotted diagonal (it also shows the dividing line).
- **Drawn every frame:**
  - buildings as 3x3 team-colour squares (總公司 5x5) with a 1 px black outline: filled when they can
    be damaged, hollow while locked, a grey X when fallen;
  - camps as 2x2 **green** dots while up, absent while respawning (the clocks stay visible on the
    yellow 宵夜街 dots);
  - minions as single team-colour pixels, which now stand out on the grey lanes;
  - 社畜 as 3x3 team-colour dots with a 1 px black outline, and you as a blinking 4x4 dot with a white
    outline;
  - your view as a 38x17 white rectangle;
  - a yellow pulsing ring on any of your buildings hit in the last 2 s.
- There is no fog, so it shows everyone at all times. Dead players use it to watch.
- **Big map:** holding X (the existing kit-card key) shows the kit card next to a 3x minimap
  (384x216) with lane, area and camp names and a legend of the lamp colours. The same big map with
  「你在這裡」 is shown during the 3-2-1 countdown. No new key.

### Top bar (y 0-28)
- Left: blue's 7 building icons (dimmed when fallen, padlock while locked) and the blue kill count.
- Centre: the match clock. It turns orange from 14:00 with 「末班捷運 倒數 0:59」, then red from 15:00
  with 「末班捷運」. From 19:00 it shows 「熄燈倒數」.
- Right: red's kill count and 7 building icons.

### Bottom bar (y 364-432)
- x 0-630, the ability bar:
  - a 56x56 portrait with the level number;
  - the HP bar with numbers, and the XP bar to the next level;
  - three 48x48 ability slots with key labels (J/Q, K/E, L/R), cooldown sweep and seconds (slot 3
    locked until level 3);
  - the attack icon (Space/Enter);
  - a row of status icons (control, buffs, the 稽核 flag, 趕打卡 shoe).
- When dead, the slots are replaced by the respawn countdown.
- x 638-766: the minimap.

---

## 11. Network

### Tick rate: 30 per second (was 60) — recommended, the owner decides (question 1)
- Three lanes do not force 30: 60 ticks also works on a 5 GHz or wired LAN (3.6 Mbit/s worst, below).
  30 is chosen for headroom on shared Wi-Fi, where packet rate hurts more than bytes.
- Movement is 2.4-3.3 px per tick; the fastest charge (送水來了, 360 px/s) is 12 px per tick; shots
  are 10-13 px per tick.
- Attack shots home on a target id and hits are resolved by id, so nothing tunnels past a 16 px
  sticky note.
- Every duration stays in seconds in data and is converted with one constant, rounding to the
  nearest tick (0.15 s → 5 ticks, 0.25 → 8, 0.75 → 23).
- Ebitengine Update runs at 30 on host and guests (SetTPS), and Draw at the display rate.
- A key tap shorter than one tick (33 ms) can be missed. Real taps are 80 ms or more.

### Worst moment (3v3, every cap reached, a teamfight)

| What | Count | Encoding | Bytes |
|---|---|---|---|
| Header (tick, phase, clock, counters, end reason, gob wrapper) | — | — | 80 |
| 社畜 | 6 | structured, int16 fields, as in the draft (now also the current move speed) | 6 x 85 = 510 |
| Minions | 54 | packed 8 B record in one []byte | 432 |
| Creatures | 16 | packed 8 B record | 128 |
| Buildings | 14 | packed 4 B record, in fixed map order | 56 |
| Zones, decoy, markers | about 13 | structured, about 11 B | 144 |
| **State** | | | **about 1350** |
| Events (all shots, chain hits, rings, deaths), burst | | | about 300 |
| **Worst frame** | | | **about 1.65 KB (budget 1.7)** |

- **Minion/creature record, 8 B:**
  - id uint16 (2 B);
  - x and y as 12 + 12 bits of whole pixels (3 B);
  - HP as a fraction 0-255 (1 B; the maximum is known from kind and minute);
  - flags (1 B): team 2 bits (blue, red, neutral), kind 3 bits (派遣人員, 工讀生, copier, mug,
    whiteboard, note, clock, one spare), warp counter 2 bits, fading 1 bit;
  - status/action (1 B): action 3 bits (idle, walk, attack, wind-up, copier jammed, clock ringing,
    dying, spare) and 5 status bits (stunned, rooted, slowed, taunted, awake).
- **Building record, 4 B** (the index in the slice is the building; positions are map data):
  - HP uint16;
  - flags (1 B): locked, fallen, blacked out (全棟停電), protected (no enemy minion within 200 px),
    hit in the last 2 s (the minimap ring), 3 spare;
  - shot cooldown in ticks (1 B, for the windows' charge glow).
  - No target field: building shots are events carrying the target id.
- Gob sends a []byte as a length plus raw bytes.
- 社畜 attack shots move from the state to events, like minion and building shots. The event
  carries the shooter id, target id, kind and flight ticks. The view animates it homing on the
  target's drawn position, and the host applies the hit when the flight ends. If the target dies,
  its death event removes the shot.
- The end reason (none, 總公司 fell, lights out, forfeit, draw) and the losing team travel in the
  header, so every screen picks the same final shot.
- A typical frame (about 36 minions, events about 60 B) is about 1.2 KB: one packet.
- Budget: **1.7 KB**, enforced by a test that fills every cap and checks the gob size of a frame.
  Add a round-trip test of the packed records and a version byte in the header.
- Static map data (the grid, shapes, building positions, camp homes and areas, named areas) is code
  and never sent.

### Host upload (bytes x ticks x 5 guests)

| Encoding | 20 ticks/s | 30 ticks/s | 60 ticks/s |
|---|---|---|---|
| Packed, worst | about 1.8 KB a frame (events pile up): 180 KB/s = 1.4 Mbit/s | 1.7 KB: 255 KB/s = 2.0 Mbit/s | about 1.5 KB a frame (events halve per frame): 450 KB/s = 3.6 Mbit/s |
| Packed, typical | 1.25 KB: 125 KB/s = 1.0 Mbit/s | 1.2 KB: 180 KB/s = 1.4 Mbit/s | 1.15 KB: 345 KB/s = 2.8 Mbit/s |
| Structured (about 2.3 KB, no packing) | 230 KB/s = 1.8 Mbit/s | 345 KB/s = 2.8 Mbit/s | 690 KB/s = 5.5 Mbit/s |

- Add about 10-20 KB/s of TCP/IP headers.
- 1v1 and 2v2 send to only 1 or 3 guests: at 30 ticks at most about 0.4 and 1.2 Mbit/s.
- The old one-lane budget was 2.9 Mbit/s at 60, so the new map at 30 ticks costs less than the old
  one did.

### Smoothing (the framework has none; same code on host and guests)
The framework hands the view one state per Update, but on a guest it consumes 0, 1 or 2 frames per
Update under Wi-Fi jitter. So the smoothing is keyed on the **state's tick number**, not on Updates:
- Keep the last 3 states with distinct tick numbers, keyed by entity id (units carry stable uint16
  ids). A state whose tick was already seen is ignored.
- Keep a local render clock R, in ticks, advanced by real time (30 ticks per second) on every Draw.
  Its target is 1.25 ticks behind the newest tick. If R is more than 0.5 tick off the target, run it
  10% faster or slower until it is back; if it is more than 3 ticks off (a stall or a burst), jump
  to the target.
- Draw each unit by lerping between the two buffered states either side of R. If R passes the newest
  state, hold there (no extrapolation for other units).
- Snap instead of lerping when:
  - the warp counter changed (blink, warp, swap, spawn, respawn, camp reset);
  - a jump is over 64 px (legal motion is at most about 15 px a tick);
  - the two states are more than 3 ticks apart.
- New ids fade in (minions at the 總公司 door). Vanished ids play their death from the death event.
- Events are played when they arrive.

### Your own 社畜 (prediction, standard)
Your own 社畜 is not smoothed. Each Draw puts it at the newest state's position plus held direction
x its current speed x min(time since that state arrived + 1 tick, 2 ticks), swept against the static
walk grid locally (not against units). No nudge while the state says stunned, rooted, taunted or
dashing. When the next state arrives and differs by more than 4 px, the drawn point eases to the new
value over 0.1 s; a warp counter change snaps. Movement therefore answers your keys in the same
Draw, on host and guests. Only the host's rules decide what really happens.

### Delay
For everything the host decides (your attacks and abilities landing, everyone else's movement), at
30 ticks on calm Wi-Fi:
- sampling your keys: about 17 ms (0-33);
- waiting for the host's next frame: about 17 (0-33);
- the host's input queue: 0-67 (0-2 frames);
- network: about 10;
- the guest's 1-frame playout buffer: 33;
- the smoothing's render clock: 33-50.

That is **about 130-190 ms** (about 110 at best), against about 60-110 ms at 60 ticks and about
185-285 ms at 20. Your own movement does not pay it (prediction above). With auto-aim, no skill
shots and 72-100 px/s movement, this is acceptable for a party game. The host has no queue or
network: its own results show in about 40-85 ms.

### Fallback if a LAN test stutters (in this order)
1. Put the host on 5 GHz or a cable. On shared 2.4 GHz Wi-Fi, packet rate and retransmits hurt more
   than bytes. The framework already sends a slow guest only the newest frame, and the tick-keyed
   smoothing and snap rules keep units from juddering or sliding across the map.
2. Lower the minion cap from 9 to 6 per lane per team: 36 at most, saving about 145 B.
3. Drop to 20 ticks a second (one constant): about 1.4 Mbit/s worst. Movement becomes 3.6-5 px per
   tick, which smoothing hides, but what the host decides arrives later: about 185-285 ms instead of
   130-190. Your own movement stays immediate.

---

## 12. Changes to the rest of the design

Each item quotes the current draft and gives its replacement.

1. **Header:** "Real-time, 60 TPS, host-authoritative on the existing real-time framework" →
   "Real-time, 30 ticks a second (rules in seconds, converted by one constant), host-authoritative
   on the existing real-time framework".
2. **Keys:** "Move: arrows or WASD (8 directions, free movement inside the lane band)." → "Move:
   arrows or WASD (8 directions, free movement on every walkable tile; walls slide)."
3. **Keys:** "X held: show own kit card (view only)." → "X held: show own kit card and the big map
   (view only)."
4. **Aim rules:** "Normal attack: nearest enemy of any kind in reach (社畜, minion, building)." →
   "Normal attack: nearest enemy 社畜, decoy, minion or building in reach; only if none, the nearest
   neutral creature." Add: "Normal attacks and every aimed ability skip fallen buildings and
   buildings that cannot be damaged yet (全棟停電's building disable excepted)." Add: "A creature of
   an idle camp can be picked only by a 社畜 standing in that camp's area."
5. **Aim rules:** "Enemy-aimed ability: nearest enemy 社畜 in range; if none, the nearest minion." →
   "...; if none, the nearest minion; if none, the nearest neutral creature." Add: "An ability that
   moves its caster to its target (陌生開發, 送水來了, 跑腿, 轉正機會) picks the nearest valid target
   with a clear straight line on the walk grid. Shots, areas and every other aim ignore walls."
6. **Aim rules:** "Buildings: every 社畜 hit (attack or ability, area and line included) deals 50% to
   buildings." → add "...; from 15:00, 100% to a 總公司."
7. **Map section:** the whole "Map (one screen, 768x432, no camera)" section is replaced by sections
   1-4 and 10 of this chapter, including "HUD strip y 0-28, skyline 28-64, lane band y 64-364,
   ability bar 364-432" → "Top bar y 0-28, world view y 28-364 through the camera, bottom bar
   y 364-432 with the minimap at x 638-766".
8. **Map, buildings:** "Each team: 總公司 ... and 分公司 ... about one third in" → seven buildings
   per team: the table in section 4, with the new 營業所 tier (64x96, 1800 HP, 70 / 1.0 s, range
   200).
9. **Map, 總公司:** "Cannot be damaged until its own 分公司 has fallen." → "Cannot be damaged until
   any one of its three 分公司 has fallen, or from 15:00." Add: "A 分公司 cannot be damaged until the
   營業所 of its lane has fallen."
10. **Map, buildings:** "Buildings take 70% less damage when no enemy minion is within 200 px." → add
    "until 15:00".
11. **Map, buildings:** "Building target: ..." stays. Add: "Buildings ignore neutral creatures."
12. **Map, win:** "Win: destroy the enemy 總公司. Target length 6-10 minutes. Hard cap 15:00: the team
    with the higher share of building health left wins; exact tie is a draw." → "Win: destroy the
    enemy 總公司. Target length 12-18 minutes (3v3, a playtest target). 15:00 末班捷運: both 總公司
    open, 社畜 deal 100% to them, no 70% protection, respawn x1.5. 20:00 大樓熄燈: the higher share of
    building health left wins, then more 社畜 kills, else a draw."
13. **Minions section:** replaced by section 5. In particular:
    - "At most 12 alive per team." → "At most 9 alive per lane per team (27)."
    - "Both teams' waves leave at the same moment and walk at 60 px/s, so they meet in the middle." →
      "...waves walk out of each 總公司 from 0:10 and meet on 宵夜街 (中路 about 0:33, sides about 0:36)."
    - "Target: nearest enemy minion or 社畜 within 150 px, else the next enemy building." → "...within
      150 px and within 140 px of its lane's centreline, else the next enemy building of its lane;
      minions stay in their band and ignore creatures."
14. **Levels:** "XP: enemy minion dying within 220 px: 20 x team size, split between allied 社畜 in
    range (so the pace is the same in 1v1, 2v2 and 3v3)." → "XP: enemy minion dying within 220 px:
    派遣人員 12, 工讀生 18, split between allied 社畜 in range. Neutral creatures: section 6, times the
    team-size factor."
15. **Levels:** "Enemy 分公司 falls: 150 to every ally." → "Enemy 營業所 falls: 100 to every ally; enemy
    分公司: 150."
16. **Levels:** "Death: respawn at a fixed point in front of own 總公司 after 6 s + 2 s per level." →
    "Death: respawn at (296,1144) blue / (2264,296) red after 6 s + 2 s per level, x1.5 from 15:00.
    Presses made while dead are discarded." Add the 趕打卡 rule (section 8).
17. **Flow:** "-> line-up -> 3-2-1 -> fight -> 4 s end phase inside the match" → "-> line-up -> 3-2-1
    (big map with 「你在這裡」) -> fight -> 4 s end phase (every camera glides to the fallen 總公司;
    on 大樓熄燈 or a forfeit to the loser's 總公司; on a draw to 宵夜圓環)". The 節奏 加班 option (waves
    every 14 s) stays, with the same caps.
18. **Control rules:** "Every dash, blink, knockback, pull and swap is clamped to the lane band and
    stops at the first building edge." → "Every dash, charge, knockback and pull on a 社畜 or moving
    creature is swept in 8 px steps and stops at the first solid cell or building box; blinks and
    swaps are placed like warps. Displacement on a minion is swept against building boxes, then
    clamped into its band; minions are pushed out of the 總公司 box. The copier and the clock are
    immune to displacement."
19. **Control rules:** "Warps (突擊檢查, the 限時動態 return, the decoy's placement) are placed, not
    swept: the point is moved into the lane band and pushed out of any building box; there is no path
    check." → "...placed, not swept: at the target point if free; else the nearest free point within
    48 px; else the last free point on the straight line from the caster. No path check."
20. **Effect vocabulary / control:** add "Control works on neutral creatures (displacement not on the
    copier or clock); area effects and chain jumps hit them."
21. **業務 陌生開發:** "No target: dashes 90 px forward, no damage." → "No target: dashes 90 px in his
    facing direction (the last move direction), no damage."
22. **實習生 準時下班:** "(forward if none)" → "(in the facing direction if none)".
23. **工程師 緊急上線:** "No target: fires forward." → "No target: fires in the facing direction."
24. **客服 很高興為您服務:** "enemy minions within 90 px target her for 3 s" → "enemy minions and
    neutral creatures within 90 px target her for 3 s".
25. **客服 幫您轉接:** "Not on buildings." → "Not on buildings, the copier or the clock."
26. **行銷 限時動態:** "a marker where she stood; while the marker lives" → "a marker where she stood,
    lasting 6 s; while the marker lives". It needs a life now that the map is large: the return is
    at most about 650 px.
27. **行銷 爆紅:** "Jumps go to 社畜, minions and the decoy; buildings are skipped." → "Jumps go to
    社畜, minions, the decoy and neutral creatures; buildings are skipped."
28. **秘書 董事長立牌:** "set 60 px from her toward the nearest enemy" stays. Add: "placed like a warp
    (rule 19)".
29. **稽核 突擊檢查:** "if the flagged 社畜 is within 360 px (about half the lane)" → "if the flagged
    社畜 is within 360 px (about half a screen width); it may land across a wall (rule 19)". The
    flagged target also gets a stamped off-screen arrow.
30. **專案經理 死線提前:** "every allied 社畜 anywhere" stays as written. It is now map-wide across
    three lanes: watch it in playtests.
31. **Code shape:**
    - "The state sent each frame is a compact projection (int16 positions/health, capped slices).
      Minion and building shots are events, not state" → "...compact projection: 社畜 and zones as
      int16 structs, minions and creatures as packed 8 B records and buildings as packed 4 B
      records in []byte. All shots (社畜, minion, building) are events. The header carries the end
      reason."
    - "Budget: 1.2 KB worst case, checked by a test => at most about 2.9 Mbit/s host upload for 5
      guests." → "Budget: 1.7 KB worst frame at 30 ticks, checked by a test that fills every cap =>
      at most about 2.0 Mbit/s host upload for 5 guests."
    - Add: a static map package (walk grid, shapes, lanes, buildings, camps and camp areas, named
      areas, landmarks) shared by rules and view; a camera, minimap, tick-keyed smoothing and
      own-movement prediction in the screen layer; the neutral creature as a new unit kind with
      home, area, leash, reset and aggro; stable uint16 ids on all units.
32. **Code shape:** "Each unit's record carries a one-byte warp counter (raised on every blink, warp,
    swap, spawn and respawn) and a status bitmask" → "...(raised on every blink, warp, swap, spawn,
    respawn and camp reset; 2 bits in packed records) and a status bitmask (5 bits in packed
    records)".
33. **Art:** add the map art. The ground atlas has two half palettes with team-painted curbs, lamp
    posts with team banners and lane-coloured lamp heads, the 45-degree night-market band, alleys and
    plazas. Then rooftop blocks, about 12 landmark sprites, green two-way road signs, 3 building
    tiers x 2 teams plus fallen versions, and 5 creature kinds. All are generated in code, as the
    project does, and committed as PNG with the freshness test.

---

## 13. Open questions for the owner

1. **30 or 60 ticks a second?** 30 nearly halves host upload (2.0 against 3.6 Mbit/s worst, packed)
   and packet rate. It costs about 50-80 ms more before you see what the host decides (130-190
   against 60-110 ms); your own movement is predicted and feels the same either way. *Recommendation:
   30, with 20 as the stutter fallback. 60 is fine if the party always has 5 GHz or cables.*
2. **A second team-size number: camp XP x1/3 / x2/3 / x1.** Without it, a lone 1v1 player levels
   about 1.6 times as fast as a 3v3 player (about 190 against 120 XP/min). *Recommendation: keep it.
   It is the old "x team size" idea applied only where supply per player really changes.*
3. **「趕打卡」 (+50% speed on your own half when not hurt for 3 s).** It shortens the dead time and
   helps defence, but it is one more rule and can drag sieges. *Recommendation: keep it for the first
   playtest; it is one flag to turn off.*
4. **Shots over the roofs.** Towers and auto-aim ignore walls, so a tower can hit someone in an
   alley behind a block, and the inner ring guards two lanes. *Recommendation: keep it (simple,
   readable, symmetric), with shots drawn as arcs and the range outlines of section 10. Revisit only
   if playtests say it feels unfair.*
5. **Vertical view.** Only 168 px of the world shows above and below you. The 96 px vertical
   look-ahead and the range outlines cover building range. *Recommendation: keep the bars as they
   are. If playtests still complain, shrink the bottom bar from 68 to 52 px (view 768x352).*
6. **End rules: 15:00 末班捷運 (now with full damage to a 總公司) and 20:00 大樓熄燈.** From 15:00 one
   won team fight ends the match. *Recommendation: yes for a party game. Move 末班捷運 to 14:00 if
   playtests run long, or drop the full-damage part if matches end too abruptly.*

