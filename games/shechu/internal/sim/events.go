package sim

// EvKind is what an event says happened (architecture 5.3). package rules
// re-exports it and its constants, since events travel as they are.
type EvKind uint8

const (
	EvShot EvKind = iota
	EvHit
	EvHeal
	EvCast
	EvNoTarget
	EvChain
	EvRing
	EvDeath
	EvBldgDown
	EvUnlock
	EvLevel
	EvRespawn
	EvMeeting
	EvBack
	EvWave
	EvAlert
	EvCountdown
	EvGo
	EvPickMove
	EvPickLock
	EvEnd
	EvCancel // a wind-up cancelled by a stun or silence, or an ability whose target was gone at release
	EvRecast // the 限時動態 return: A the caster, X/Y the marker it warps to, N the ability
	EvLand   // an area that lands later (法院傳票, Logo 再大一點) lands: A the caster, X/Y where, N the ability
	EvCamp   // a neutral camp appeared, woke, reset, slept or was cleared: N the camp, T what (CampUp …), A the 社畜 if any (M5)
)

// Event is one passing thing to show or play: one concrete struct, so it
// needs no gob.Register. A shot is shooter A, target B, kind T and flight
// ticks N.
type Event struct {
	K    EvKind
	A, B UnitID
	X, Y int16
	N    int16
	T    uint8
}

// Alert is what an EvAlert announces (Event.N).
type Alert int16

const (
	AlertTrainSoon  Alert = iota + 1 // 14:00: 「末班捷運 倒數」
	AlertLastTrain                   // 15:00: 「末班捷運」, both 總公司 open
	AlertLightsSoon                  // 19:00: 「熄燈倒數」
)

// What the events of the fight carry (architecture 5.3):
//   - EvShot: A shooter, B target, X/Y where from, N flight ticks, T ShotKind;
//   - EvHit: A dealer, B target, X/Y the target, N damage (0 on a locked
//     building), T HitKind;
//   - EvDeath: A who died, B who did it, X/Y where, T its UnitKind;
//   - EvRespawn: A, X/Y where; EvLevel: A, N the new level;
//   - EvBldgDown: A the building, B who did it, T its team;
//   - EvUnlock: A the building, T its team;
//   - EvAlert: N an Alert;
//   - EvEnd: N the EndReason, T the losing team;
//   - EvCast: a press that locked an ability: A the caster, B the target
//     (0 for none), X/Y where the caster stood (the start of any dash or
//     blink, the centre of a circle round it), N the ability
//     (char*3+slot), T the wind-up's ticks (0: it goes off this tick);
//   - EvNoTarget: a press refused for want of a target: A, N as EvCast;
//   - EvCancel: A, N as EvCast; the cooldown stays spent;
//   - EvHeal: A the healer, B the healed, X/Y where, N the health restored;
//   - EvShot with T ShotAbility (稽核's stamp, 觸及率's post) or ShotPan
//     (甩鍋, N 1);
//   - EvChain: one jump of 爆紅: A the unit it leaves, B the one it
//     reaches, X/Y where B stands, N the jump (1..4), all in one tick;
//   - EvRecast: the 限時動態 return pressed: A, X/Y the marker, N as EvCast;
//   - EvLand: a delayed or growing area landing: A, X/Y, N as EvCast;
//   - EvRing: a punch clock: A the clock, X/Y where; T 0 the telegraph
//     (N its ticks to the ring), T 1 the ring itself (its hits follow as
//     EvHit with T HitCreature);
//   - EvCamp: N the camp (world.Camps order), T CampUp, CampWake (A the
//     社畜 that woke it), CampReset, CampSleep (the clock) or CampCleared
//     (A the 社畜 that felled its last creature).
