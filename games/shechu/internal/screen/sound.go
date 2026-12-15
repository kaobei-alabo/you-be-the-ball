package screen

import (
	"math"
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/audio"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/music"
)

// The game's sound (architecture 6.8). Which cue plays is chosen here from
// the host's events and pictures only, never from this screen's smoothing
// or prediction, so the host and every guest hear the same match; only how
// loud a positional cue is depends on where your own 社畜 stands. The
// screen's Update calls v.playSounds(&p, evs) after model.Push, and Close
// calls v.stopSounds().

// cuePlayer is audio.Player, or a test's recorder.
type cuePlayer interface {
	Play(c view.Cue, gain float64)
	Stop()
}

// newCuePlayer makes the one player of the program run (the sounds are
// rendered once, in the background); tests replace it.
var newCuePlayer = func() cuePlayer { return audio.New(sound.Context()) }

var (
	outOnce sync.Once
	sharedP cuePlayer

	soundsMu sync.Mutex
	soundsOf = map[*View]*soundState{} // each open view's sound state
)

// sharedOut is the program's cue player, made on first use.
func sharedOut() cuePlayer {
	outOnce.Do(func() { sharedP = newCuePlayer() })
	return sharedP
}

// The unit id ranges of sim (architecture 2.6; rules does not export them).
const (
	idHero, idBldg, idCreature, idDecoy, idMinion = 1, 16, 32, 48, 64
)

// soundState is what one view remembers to pick its cues: the newest
// picture's tick and phase, where the 社畜 stand, and which buildings and
// creatures were already flagged, so a rising flag sounds once.
type soundState struct {
	out      cuePlayer
	me       int
	ownBldg  []bool // building i is this player's team's
	tick     uint32
	havePic  bool
	phase    rules.Phase
	team     uint8 // this player's team (world.Team's value), for the win or loss sting
	heroes   [8][2]float64
	nHeroes  int
	hitShown []bool   // a building's HitRecent last picture
	jam      [16]bool // a creature's jam last picture, by id − idCreature
	cues     []view.Cue
}

// sounds is v's sound state, made on its first picture.
func (v *View) sounds() *soundState {
	soundsMu.Lock()
	defer soundsMu.Unlock()
	s := soundsOf[v]
	if s == nil {
		s = newSoundState(sharedOut(), int(v.m.Me), ownBuildings(v))
		soundsOf[v] = s
	}
	return s
}

// ownBuildings says, by building, whether it is v's player's team's.
func ownBuildings(v *View) []bool {
	teams, me := rules.TeamsOf(v.m.Setup), int(v.m.Me)
	bs := &scene3d.World().Buildings
	own := make([]bool, len(bs))
	for i := range bs {
		own[i] = me >= 0 && me < len(teams) && bs[i].Team == teams[me]
	}
	return own
}

// newSoundState is the state of seat me's view; own is ownBuildings'.
func newSoundState(o cuePlayer, me int, own []bool) *soundState {
	team := teamNone // a seat with no team hears no win or loss
	for i, b := range scene3d.World().Buildings {
		if i < len(own) && own[i] && b.Lane < 0 { // its own 總公司
			team = uint8(b.Team)
		}
	}
	return &soundState{out: o, me: me, team: team, ownBldg: own, hitShown: make([]bool, len(own))}
}

// playSounds plays the cues of this update's events and picture and sets
// the music for the phase.
func (v *View) playSounds(p *rules.Picture, evs []rules.Event) {
	s := v.sounds()
	s.update(p, evs)
	sound.PlayMusic(songOf(p.Phase))
}

// stopSounds stops every effect and the music: the view is closing.
func (v *View) stopSounds() {
	soundsMu.Lock()
	s := soundsOf[v]
	delete(soundsOf, v)
	soundsMu.Unlock()
	if s != nil {
		s.out.Stop()
	}
	sound.PlayMusic("")
}

// songOf is the music of a phase: 「森林」 in the fight, silence in the
// pick and while the ending's sounds play (version 1, architecture 6.8).
func songOf(ph rules.Phase) string {
	if ph == rules.PhaseFight {
		return music.Forest
	}
	return ""
}

// update picks and plays the cues of one update. Entering the Ending cuts
// whatever the fight was still sounding, and from then only global cues
// (the fall, the lights) play.
func (s *soundState) update(p *rules.Picture, evs []rules.Event) {
	s.cues = s.cues[:0]
	newer := !s.havePic || p.Tick > s.tick
	if newer {
		s.notePicture(p)
	}
	for _, e := range evs {
		s.cues = s.eventCues(e, s.cues)
	}
	ending := p.Phase == rules.PhaseEnding
	if newer && ending && s.phase != rules.PhaseEnding {
		s.out.Stop()
	}
	if newer {
		s.phase = p.Phase
	}
	fx, fy := s.focus()
	for _, c := range s.cues {
		if ending && !c.Global {
			continue
		}
		s.out.Play(c, audio.Gain(c, fx, fy))
	}
}

// notePicture keeps where the 社畜 stand and adds the cues the picture
// alone says: your building's hit flag rising, a copier jamming.
func (s *soundState) notePicture(p *rules.Picture) {
	s.tick, s.havePic = p.Tick, true
	s.nHeroes = min(len(p.Heroes), len(s.heroes))
	for i := range s.nHeroes {
		s.heroes[i] = [2]float64{float64(p.Heroes[i].X), float64(p.Heroes[i].Y)}
	}
	fight := p.Phase == rules.PhaseFight
	for i := range s.hitShown {
		hit := p.Building(i).HitRecent
		if fight && hit && !s.hitShown[i] && s.ownBldg[i] {
			s.cues = append(s.cues, view.Cue{Name: audio.BldgAlert, Global: true})
		}
		s.hitShown[i] = hit
	}
	var jam [16]bool
	for i := range p.NCreatures() {
		r := p.Creature(i)
		k := int(r.ID) - idCreature
		if k < 0 || k >= len(jam) || r.Act != rules.AnimJam {
			continue
		}
		jam[k] = true
		if fight && !s.jam[k] {
			s.cues = append(s.cues, view.Cue{Name: audio.CopierJam, X: float64(r.X), Y: float64(r.Y)})
		}
	}
	s.jam = jam
}

// focus is where loudness is measured from: your 社畜, where it fell.
func (s *soundState) focus() (float64, float64) {
	if s.me >= 0 && s.me < s.nHeroes {
		return s.heroes[s.me][0], s.heroes[s.me][1]
	}
	return math.Inf(1), math.Inf(1) // no 社畜 yet: only global cues are heard
}

// mine reports whether id is this player's 社畜.
func (s *soundState) mine(id uint16) bool { return int(id) == idHero+s.me }

// heroAt is where 社畜 id stood in the newest picture.
func (s *soundState) heroAt(id uint16) (float64, float64) {
	if i := int(id) - idHero; i >= 0 && i < s.nHeroes {
		return s.heroes[i][0], s.heroes[i][1]
	}
	return 0, 0
}

// cueAt is a positional cue at an event's point; own is whether it is this
// player's own, which always plays full.
func cueAt(name string, e rules.Event, own bool) view.Cue {
	return view.Cue{Name: name, X: float64(e.X), Y: float64(e.Y), Global: own}
}

// cueGlobal is a cue every player hears at full level.
func cueGlobal(name string) view.Cue { return view.Cue{Name: name, Global: true} }

// families is each ability's sound, by ability (char*3+slot, kit.CharID
// order): a family each rather than 42 sounds.
var families = [42]string{
	audio.CastShield, audio.CastShield, audio.CastControl, // 主管: 畫大餅, 甩鍋, 臨時開會
	audio.CastControl, audio.CastControl, audio.CastZone, // 客服: 很高興為您服務, 幫您轉接, 本通電話將會錄音
	audio.CastDash, audio.CastBuff, audio.CastBuff, // 業務: 陌生開發, 應酬, 年底衝業績
	audio.CastDash, audio.CastZone, audio.CastBlast, // 總務: 送水來了, 小心地滑, 全棟停電
	audio.CastDash, audio.CastDash, audio.CastDash, // 實習生: 跑腿, 準時下班, 轉正機會
	audio.CastBlast, audio.CastControl, audio.CastBuff, // 工程師: 緊急上線, 已讀不回, 通宵加班
	audio.CastBlast, audio.CastZone, audio.CastControl, // 會計: 退件, 對帳中勿擾, 查帳
	audio.CastBlast, audio.CastZone, audio.CastBlast, // 設計師: 可以再跳一點嗎, 改稿第 27 版, Logo 再大一點
	audio.CastHeal, audio.CastControl, audio.CastHeal, // 人資: 員工關懷, 來我辦公室一下, 尾牙紅包
	audio.CastControl, audio.CastBuff, audio.CastBuff, // 專案經理: 改需求, 站立會議, 死線提前
	audio.CastBlast, audio.CastControl, audio.CastZone, // 法務: 法院傳票, 假扣押, 競業禁止
	audio.CastBlast, audio.CastDash, audio.CastBlast, // 行銷: 觸及率, 限時動態, 爆紅
	audio.CastHeal, audio.CastBuff, audio.CastSummon, // 秘書: 老闆的咖啡, 幫您排開行程, 董事長立牌
	audio.CastControl, audio.CastDash, audio.CastBlast, // 稽核: 列管, 突擊檢查, 帳目不符
}

// familyOf is ability n's sound, "" for an id out of range.
func familyOf(n int16) string {
	if n < 0 || int(n) >= len(families) {
		return ""
	}
	return families[n]
}

// The sim's values the cues read that rules does not name: Event.N of an
// EvAlert, Event.T of an EvRing, of an EvHit (sim.HitKind) and of an
// EvShot (sim.ShotKind). TestSimValues pins them.
const (
	alertTrainSoon, alertLastTrain, alertLightsSoon = 1, 2, 3
	ringNow                                         = 1

	hitMelee, hitShot, hitDoT, hitBldg, hitMinion uint8 = 0, 1, 2, 3, 4
	shotPan                                       uint8 = 4
)

// eventCues appends the cues event e says. Deliberately silent: a shot
// leaving (its landing sounds), a heal (its cast sounded), a minion
// falling (dozens a minute), others' pick cursors, the camps' quiet
// changes, and the end by a 總公司 (its fall sounded).
func (s *soundState) eventCues(e rules.Event, out []view.Cue) []view.Cue {
	own := s.mine(uint16(e.A))
	switch e.K {
	case rules.EvShot:
		if e.T == shotPan {
			out = append(out, cueAt(audio.Pan, e, own))
		}
	case rules.EvHit:
		out = s.hitCues(e, out)
	case rules.EvCast:
		if n := familyOf(e.N); n != "" {
			out = append(out, cueAt(n, e, own))
		}
	case rules.EvNoTarget:
		if own {
			out = append(out, cueGlobal(audio.NoTarget))
		}
	case rules.EvCancel:
		x, y := s.heroAt(uint16(e.A))
		out = append(out, view.Cue{Name: audio.Cancel, X: x, Y: y, Global: own})
	case rules.EvChain:
		out = append(out, cueAt(audio.Chain, e, false))
	case rules.EvRecast:
		out = append(out, cueAt(audio.Recast, e, own))
	case rules.EvLand:
		out = append(out, cueAt(audio.Land, e, own))
	case rules.EvRing:
		name := audio.ClockTick
		if e.T == ringNow {
			name = audio.ClockRing
		}
		out = append(out, cueAt(name, e, false))
	case rules.EvDeath:
		out = s.deathCues(e, out)
	default:
		out = s.matchCues(e, own, out)
	}
	return out
}

// hitCues is a blow landing: on a building its thud (a clink while it is
// padlocked), on anything else the attack's kind, and on a 社畜 its hurt
// too (full if it is yours).
func (s *soundState) hitCues(e rules.Event, out []view.Cue) []view.Cue {
	b := int(e.B)
	if b >= idBldg && b < idCreature {
		if e.N == 0 {
			return append(out, cueAt(audio.BldgLocked, e, false))
		}
		return append(out, cueAt(audio.BldgHit, e, false))
	}
	switch e.T {
	case hitMelee:
		out = append(out, cueAt(audio.HitMelee, e, false))
	case hitShot, hitBldg:
		out = append(out, cueAt(audio.HitRanged, e, false))
	case hitMinion, rules.HitCreature:
		out = append(out, cueAt(audio.HitMinion, e, false))
	}
	if b >= idHero && b < idBldg && e.T != hitDoT && e.N > 0 {
		out = append(out, cueAt(audio.Hurt, e, s.mine(uint16(b))))
	}
	return out
}

// deathCues: your 社畜 down is yours alone at full level; another 社畜,
// a creature or the decoy where it fell; minions say nothing.
func (s *soundState) deathCues(e rules.Event, out []view.Cue) []view.Cue {
	a := int(e.A)
	switch {
	case s.mine(uint16(a)):
		return append(out, cueGlobal(audio.DeathMe))
	case a >= idHero && a < idBldg:
		out = append(out, cueAt(audio.Down, e, false))
		if s.mine(uint16(e.B)) {
			out = append(out, cueGlobal(audio.Kill)) // your kill: a small reward of your own
		}
		return out
	case a >= idCreature && a < idMinion:
		return append(out, cueAt(audio.CreatureDie, e, false))
	}
	return out
}

// matchCues are the match's own moments, all heard at full level: the
// pick, the 3-2-1, waves, buildings falling and opening, the clock's
// alerts, players leaving and coming back, your level and respawn, camps,
// and the end.
func (s *soundState) matchCues(e rules.Event, own bool, out []view.Cue) []view.Cue {
	name := ""
	switch e.K {
	case rules.EvBldgDown:
		name = audio.BldgFall
		if i := int(e.A) - idBldg; i >= 0 && i < len(scene3d.World().Buildings) && scene3d.World().Buildings[i].Lane < 0 {
			name = audio.HQFall
		}
	case rules.EvUnlock:
		name = audio.Unlock
	case rules.EvLevel:
		name = ownOnly(own, audio.LevelUp)
	case rules.EvRespawn:
		name = ownOnly(own, audio.Respawn)
	case rules.EvMeeting:
		name = audio.Meeting
	case rules.EvBack:
		name = audio.Back
	case rules.EvWave:
		name = audio.Wave
	case rules.EvAlert:
		name = alertCue(e.N)
	case rules.EvCountdown:
		name = audio.Count
	case rules.EvGo:
		name = audio.Go
	case rules.EvPickMove:
		name = ownOnly(own, audio.PickMove)
	case rules.EvPickLock:
		name = audio.PickLock
	case rules.EvEnd:
		if n := endCue(uint8(e.N)); n != "" {
			out = append(out, cueGlobal(n))
		}
		return s.resultCue(e.T, out)
	case rules.EvCamp:
		name = campCue(e.T)
	}
	if name == "" {
		return out
	}
	return append(out, cueGlobal(name))
}

// The teams' values (world.Team's: screen does not import world, and
// TestTheEndAndYourKillsSoundYours holds them to the buildings' teams).
const (
	teamBlue uint8 = iota
	teamRed
	teamNone
)

// resultCue is your own sting at the end, after the end's own sound:
// a win or a loss for your team (loser is the losing team, TeamNeutral on
// a draw, which has none: its end sound says it).
func (s *soundState) resultCue(loser uint8, out []view.Cue) []view.Cue {
	switch {
	case loser > teamRed || s.team > teamRed:
		return out
	case loser == s.team:
		return append(out, cueGlobal(audio.Lose))
	}
	return append(out, cueGlobal(audio.Win))
}

// alertCue is the sound of the clock's alert n.
func alertCue(n int16) string {
	switch n {
	case alertTrainSoon:
		return audio.TrainSoon
	case alertLastTrain:
		return audio.Train
	case alertLightsSoon:
		return audio.LightsSoon
	}
	return ""
}

// ownOnly is name when the event is this player's own, else silence.
func ownOnly(own bool, name string) string {
	if own {
		return name
	}
	return ""
}

// endCue is the sound of the end by reason r: the 20:00 lights going out,
// nothing more for a 總公司 (its fall just sounded), else the end sting.
func endCue(r uint8) string {
	switch r {
	case rules.EndLights:
		return audio.LightsOut
	case rules.EndHQ, rules.EndNone:
		return ""
	}
	return audio.End
}

// campCue: a camp waking and a camp cleared; appearing, resetting and
// the clock's sleep pass quietly.
func campCue(t uint8) string {
	switch t {
	case rules.CampWake:
		return audio.CampWake
	case rules.CampCleared:
		return audio.CampCleared
	}
	return ""
}
