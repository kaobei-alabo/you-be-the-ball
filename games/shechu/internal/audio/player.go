package audio

import (
	"math"
	"sync"
	"time"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/synth"
)

// voice is one playing sound: an Ebitengine player, or a test's fake.
type voice interface {
	Play()
	Pause()
	IsPlaying() bool
	SetVolume(v float64)
	Close() error
}

// playing is a voice and the level it was started at, which decides who
// gives way when every voice is taken.
type playing struct {
	v      voice
	level  float64
	global bool
	out    float64 // its loudest sample at the volume it plays at (volume × peak), for the bus
}

// Player plays the cues. The sounds are rendered once per program run in
// the background (renderAll), so New returns at once; cues asked for
// before they are ready are dropped.
type Player struct {
	newVoice func(pcm []byte) voice // nil: no audio output, so silent
	now      func() time.Time

	mu     sync.Mutex
	last   map[string]time.Time
	voices []playing
}

var (
	renderOnce sync.Once
	rendered   map[string][]byte  // PCM by cue name, once renderAll is done
	peaks      map[string]float64 // each sound's loudest sample, 0..1
	renderDone = make(chan struct{})
)

// startRender renders every sound on one goroutine, once per program run.
func startRender() {
	renderOnce.Do(func() {
		go func() {
			rendered = renderAll()
			peaks = make(map[string]float64, len(rendered))
			for n, b := range rendered {
				peaks[n] = peakOf(b)
			}
			close(renderDone)
		}()
	})
}

// pcm is a cue's rendered sound, nil while the rendering is running.
func pcm(name string) []byte {
	select {
	case <-renderDone:
		return rendered[name]
	default:
		return nil
	}
}

// peakOf is the loudest sample of 16-bit little-endian PCM, 0..1.
func peakOf(b []byte) float64 {
	m := 0
	for i := 0; i+1 < len(b); i += 2 {
		v := int(int16(uint16(b[i]) | uint16(b[i+1])<<8))
		m = max(m, v, -v)
	}
	return float64(m) / 32768
}

// Ready reports whether the sounds are rendered and cues will play.
func Ready() bool { return pcm(HitMelee) != nil }

// renderAll renders every sound to 16-bit stereo PCM.
func renderAll() map[string][]byte {
	out := make(map[string][]byte, len(sounds))
	for n, s := range sounds {
		out[n] = synth.PCM(synth.Render(s.r, noiseSeed))
	}
	return out
}

// New makes the player over ctx (sound.Context() in the app) and starts the
// rendering. A nil ctx, or one at another sample rate, gives a silent
// player that still keeps its limits.
func New(ctx *ebaudio.Context) *Player {
	p := newPlayer(nil)
	if ctx != nil && ctx.SampleRate() == synth.SampleRate {
		p.newVoice = func(b []byte) voice { return ctx.NewPlayerFromBytes(b) }
	}
	startRender()
	return p
}

func newPlayer(nv func([]byte) voice) *Player {
	return &Player{newVoice: nv, now: time.Now, last: map[string]time.Time{}}
}

// Play starts cue c at gain (Gain's answer, 0..1) without blocking. It is
// dropped if it is unknown, silent, a repeat within RepeatGap, or quieter
// than every voice already playing when all MaxVoices are taken.
func (p *Player) Play(c view.Cue, gain float64) {
	if p == nil || gain <= 0 {
		return
	}
	s, ok := sounds[c.Name]
	if !ok {
		return
	}
	b := pcm(c.Name)
	if b == nil || p.newVoice == nil {
		return
	}
	level := gain * s.vol
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if t, seen := p.last[c.Name]; seen && now.Sub(t) < RepeatGap {
		return
	}
	if !p.room(level, c.Global) {
		return
	}
	vol, ok := p.bus(math.Min(1, level*masterVolume*sound.SFX()), peaks[c.Name], c.Global)
	if !ok {
		return
	}
	p.last[c.Name] = now
	v := p.newVoice(b)
	v.SetVolume(vol)
	v.Play()
	p.voices = append(p.voices, playing{v: v, level: level, global: c.Global, out: vol * peaks[c.Name]})
}

// bus is the volume a new voice wanting want (its sound's peak pk) plays
// at, so the voices together never pass full scale: in a teamfight a dozen
// full hits at once would add up to several times it and clip harshly.
// Each new voice shares the room (want over the root of the voices
// playing, as sounds that are not alike add by their power), and is cut
// to the room left under BusMax. A positional cue with less than BusFloor
// of its wish left is dropped; a global one stops the quietest positional
// voices to make room.
func (p *Player) bus(want, pk float64, global bool) (float64, bool) {
	vol := want / math.Sqrt(float64(1+len(p.voices)))
	if pk <= 0 {
		return vol, true
	}
	for {
		sum := 0.0
		for _, pl := range p.voices {
			sum += pl.out
		}
		room := min(vol, (BusMax-sum)/pk)
		if room >= vol*BusFloor {
			return max(room, 0), true
		}
		if !global || !p.stopQuietest() {
			return 0, false
		}
	}
}

// stopQuietest stops the quietest positional voice, reporting whether
// there was one.
func (p *Player) stopQuietest() bool {
	q := -1
	for i, pl := range p.voices {
		if !pl.global && (q < 0 || pl.out < p.voices[q].out) {
			q = i
		}
	}
	if q < 0 {
		return false
	}
	p.voices[q].v.Pause()
	_ = p.voices[q].v.Close()
	p.voices = append(p.voices[:q], p.voices[q+1:]...)
	return true
}

// room drops finished voices and, if every voice is still taken, stops the
// least important one when the new cue matters more (a global cue over a
// positional one, then the louder). It reports whether the cue may play.
func (p *Player) room(level float64, global bool) bool {
	live := p.voices[:0]
	for _, pl := range p.voices {
		if pl.v.IsPlaying() {
			live = append(live, pl)
		} else {
			_ = pl.v.Close()
		}
	}
	clear(p.voices[len(live):])
	p.voices = live
	if len(p.voices) < MaxVoices {
		return true
	}
	weak := 0
	for i, pl := range p.voices {
		if less(pl, p.voices[weak]) {
			weak = i
		}
	}
	if !less(p.voices[weak], playing{level: level, global: global}) {
		return false
	}
	p.voices[weak].v.Pause()
	_ = p.voices[weak].v.Close()
	p.voices = append(p.voices[:weak], p.voices[weak+1:]...)
	return true
}

// less says whether a matters less than b.
func less(a, b playing) bool {
	if a.global != b.global {
		return b.global
	}
	return a.level < b.level
}

// Stop silences every voice now: the match ended or the view closed. The
// player stays usable for the next match.
func (p *Player) Stop() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, pl := range p.voices {
		pl.v.Pause()
		_ = pl.v.Close()
	}
	clear(p.voices)
	p.voices = p.voices[:0]
	clear(p.last)
}

// Voices is how many voices are playing, for tests.
func (p *Player) Voices() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, pl := range p.voices {
		if pl.v.IsPlaying() {
			n++
		}
	}
	return n
}

// Gain is how loud cue c is for a player whose focus (their 社畜, or the
// camera) is at fx, fy map px: own and global cues full, others full
// within NearUnits, falling to FarGain at FarUnits, then nothing.
func Gain(c view.Cue, fx, fy float64) float64 {
	if c.Global {
		return 1
	}
	d := math.Hypot(c.X-fx, c.Y-fy) / PxPerUnit
	switch {
	case d <= NearUnits:
		return 1
	case d > FarUnits:
		return 0
	}
	return 1 - (1-FarGain)*(d-NearUnits)/(FarUnits-NearUnits)
}
