package kit

// rangedPins is the 24 rows of the eight 社畜 written with M4, by hand
// from design.md ("The 14 社畜" and "Control rules"; the numbers design.md
// does not give are config.go's: LineRange, PostSpeed, MarkerLife,
// DecoyLook).
var rangedPins = map[string]rowPin{
	// 工程師
	"緊急上線": {aim: AimEnemy, miss: MissFacing, ops: []Op{OpDamage}, who: []Who{WhoEnemies}, move: -1, area: AreaLine,
		nums: "cd7 r200 line200x20 | hit damage 60+13 @enemies"},
	"已讀不回": {aim: AimEnemyHero, ops: []Op{OpSilence, OpDamage}, who: []Who{WhoTarget}, move: -1,
		nums: "cd11 r170 | hit silence 1.6s @target control | hit damage 40+6 @target"},
	"通宵加班": {aim: AimSelf, ops: []Op{OpAtkInterval, OpReach, OpSlow}, who: []Who{WhoSelf}, move: -1,
		nums: "cd40 | self atkinterval 0.55 7s @self buff | self reach 30 7s @self buff | self slow 0.3 2s after7s @self slow"},
	// 會計
	"退件": {aim: AimEnemy, ops: []Op{OpDamage, OpKnockback}, who: []Who{WhoTarget}, move: -1,
		nums: "cd8 r170 | hit damage 80+12 @target | hit knockback 70 @target displace"},
	"對帳中勿擾": {aim: AimSelf, ops: []Op{OpExtraTarget}, who: []Who{WhoSelf}, move: -1, zone: true,
		nums: "cd13 | z70 5s owneron | tick extratarget r60 @self buff"},
	"查帳": {aim: AimSelf, ops: []Op{OpMark, OpDoT}, who: []Who{WhoEnemyHeroes}, move: -1, area: AreaCircleAtSelf,
		nums: "cd40 a180 | hit mark 0.25 5s @enemy社畜 debuff | hit dot 100+20 5s @enemy社畜 debuff"},
	// 設計師
	"可以再跳一點嗎": {aim: AimEnemy, ops: []Op{OpDamage}, who: []Who{WhoTarget, WhoOthers}, move: -1, area: AreaCircleAtTarget,
		nums: "cd7 r180 a40 | hit damage 85+13 @target | hit damage 85+13 0.5 @others"},
	"改稿第 27 版": {aim: AimEnemy, ops: []Op{OpDamage}, who: []Who{WhoEnemies}, move: -1, zone: true,
		nums: "cd11 r170 | z70 4s every1s ramp[15 25 35 45] | tick damage+3 @enemies"},
	"Logo 再大一點": {aim: AimEnemyHero, ops: []Op{OpDamage}, who: []Who{WhoEnemies}, move: -1, area: AreaCircleAtTarget, deliv: DeliverGrow,
		nums: "cd42 r190 a120 after1s from40 | hit damage 220+35 @enemies"},
	// 人資
	"員工關懷": {aim: AimAllyHeal, miss: MissSelf, ops: []Op{OpHeal}, who: []Who{WhoTarget}, move: -1,
		nums: "cd9 r150 | hit heal 120+16 @target"},
	"來我辦公室一下": {aim: AimEnemyHero, ops: []Op{OpRoot, OpDamage}, who: []Who{WhoTarget}, move: -1,
		nums: "cd12 r140 w0.25 | hit root 1.5s @target control | hit damage 40+6 @target"},
	"尾牙紅包": {aim: AimSelf, ops: []Op{OpHeal, OpHaste, OpHealFull}, who: []Who{WhoAllyHeroes, WhoAllyMinions}, move: -1, area: AreaCircleAtSelf,
		nums: "cd40 a160 | hit heal 160+22 @ally社畜 | hit haste 0.3 3s @ally社畜 buff | hit healfull @allyminions"},
	// 專案經理
	"改需求": {aim: AimEnemyHero, ops: []Op{OpDamage, OpCDAdd, OpCDSet}, who: []Who{WhoTarget}, move: -1,
		nums: "cd9 r160 | hit damage 55+9 @target | hit cdadd 2.5s once/4s @target | hit cdset 1.5s @target"},
	"站立會議": {aim: AimAllyBuff, miss: MissSelf, ops: []Op{OpHaste, OpAtkInterval}, who: []Who{WhoTarget}, move: -1,
		nums: "cd12 r160 | hit haste 0.3 4s @target buff | hit atkinterval 0.8 4s @target buff"},
	"死線提前": {aim: AimSelf, ops: []Op{OpCDCutPct, OpHaste}, who: []Who{WhoAllyHeroes}, move: -1, area: AreaAllAllies,
		nums: "cd45 | hit cdcut slot0 0.6 @ally社畜 | hit cdcut slot1 0.6 @ally社畜 | hit cdcut slot2 0.25 @ally社畜 | hit haste 0.2 5s @ally社畜 buff"},
	// 法務
	"法院傳票": {aim: AimEnemy, ops: []Op{OpDamage, OpRoot}, who: []Who{WhoEnemies}, move: -1, area: AreaCircleAtTarget, deliv: DeliverDelay,
		nums: "cd11 r160 a55 after0.8s | hit damage 90+14 @enemies | hit root 1.25s @enemies control"},
	"假扣押": {aim: AimEnemyHero, ops: []Op{OpStrip, OpSeize, OpDamage}, who: []Who{WhoTarget}, move: -1,
		nums: "cd13 r150 | hit strip @target | hit seize 2s @target control | hit damage 30+5 @target"},
	"競業禁止": {aim: AimEnemyHero, move: -1, zone: true, nums: "cd42 r170 | z90 4s nocast"},
	// 行銷
	"觸及率": {aim: AimEnemy, ops: []Op{OpDamage}, who: []Who{WhoTarget}, move: -1, deliv: DeliverMissile,
		nums: "cd7 r210 shot380 | hit damage 50+12 by distance to 110 @target"},
	"限時動態": {aim: AimSelf, ops: []Op{OpHaste}, who: []Who{WhoSelf}, move: -1,
		nums: "cd12 recast6s | self haste 0.35 3s @self buff"},
	"爆紅": {aim: AimEnemy, ops: []Op{OpDamage}, who: []Who{WhoEnemies}, move: -1, area: AreaChain,
		nums: "cd40 r170 a90 jumps4 -0.15 | hit damage 110+18 @enemies"},
	// 秘書
	"老闆的咖啡": {aim: AimAllyCleanse, miss: MissSelf, ops: []Op{OpCleanse, OpImmune}, who: []Who{WhoTarget}, move: -1,
		nums: "cd11 r150 | hit cleanse @target | hit immune 1.5s @target buff"},
	"幫您排開行程": {aim: AimAllyBuff, miss: MissSelf, ops: []Op{OpFreeCast}, who: []Who{WhoTarget}, move: -1,
		nums: "cd14 r150 | hit freecast 5s @target buff"},
	"董事長立牌": {aim: AimEnemy, miss: MissFacing, move: -1, nums: "cd40 r300 summon3 350+40 6s at60"},
}
