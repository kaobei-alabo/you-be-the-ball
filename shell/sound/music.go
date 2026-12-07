package sound

import (
	"fmt"
	"log"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/music"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/synth"
)

// The program plays one looping song at a time, cross-fading when it
// changes: the app outside matches (music.Village), a game in its own
// [spec Q18]. The songs are rendered in Go when the program starts; see
// music's licence note before using them anywhere but here.

const (
	// musicGain is below the effects' gain, so effects stay on top.
	musicGain = 0.35
	// crossfade is how long a change of song takes.
	crossfade = 500 * time.Millisecond
	// musicSeed makes the drums the same every time.
	musicSeed = 7
)

// PlayMusic changes the song to song (a music name), cross-fading; ""
// fades out. Asking for the song already playing does nothing, so it may
// be called every frame. It never waits for a song to be rendered.
func PlayMusic(song string) { musicEngine().set(song) }

// Song is the song asked for last, "" for none.
func Song() string { return musicEngine().song() }

var (
	engineOnce sync.Once
	engine     *player
)

func musicEngine() *player {
	engineOnce.Do(func() {
		engine = newPlayer(Context())
		mu.Lock()
		started = engine
		mu.Unlock()
	})
	return engine
}

// playing is the engine, if it has started: SetVolumes need not start it.
func playing() *player {
	mu.Lock()
	defer mu.Unlock()
	return started
}

// started is the engine once made, guarded by mu.
var started *player

// player owns the looping, cross-fading song.
type player struct {
	mixer *music.Mixer
	loops map[string]*loop // every song, made at start

	out *audio.Player // nil: no audio output, so silent

	mu      sync.Mutex
	wanted  string
	applied float64 // the gain last set on out
}

// newPlayer starts the (silent) stream on c, if any, and renders every
// song in the background, so asking for one later is quick.
func newPlayer(c *audio.Context) *player {
	p := &player{mixer: music.NewMixer(int(crossfade.Seconds() * SampleRate)), loops: map[string]*loop{}}
	for _, name := range music.Names() {
		p.loops[name] = &loop{name: name}
	}
	if c != nil {
		out, err := c.NewPlayer(p.mixer)
		if err != nil {
			log.Printf("sound: no music: %v", err) // the program runs on in silence
		} else {
			p.out = out
			p.applied = musicVolume()
			out.SetVolume(p.applied)
			out.Play()
		}
	}
	for _, l := range p.loops {
		go l.get() //nolint:errcheck // an error shows when the song is asked for
	}
	return p
}

func (p *player) set(song string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if song == p.wanted {
		return
	}
	l, ok := p.loops[song]
	if song != "" && !ok {
		log.Printf("sound: no song %q", song) // a game's mistake: play nothing
		song = ""
	}
	p.wanted = song
	if song == "" {
		p.mixer.Stop()
		return
	}
	go p.start(song, l)
}

func (p *player) start(song string, l *loop) {
	pcm, err := l.get()
	if err != nil {
		log.Printf("sound: %v", err) // music is not needed to play
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.wanted == song { // not changed while it was rendered
		p.mixer.Switch(slices.Index(music.Names(), song), pcm)
	}
}

func (p *player) song() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.wanted
}

// follow sets the gain again after the music volume changed.
func (p *player) follow() {
	p.mu.Lock()
	g := musicVolume()
	changed := g != p.applied
	p.applied = g
	p.mu.Unlock()
	if changed && p.out != nil {
		p.out.SetVolume(g)
	}
}

// musicVolume is the gain of the music at the player's volume.
func musicVolume() float64 { return musicGain * math.Max(0, math.Min(1, Music())) }

// loop is a song rendered once, when first needed.
type loop struct {
	name string
	once sync.Once
	pcm  []byte
	err  error
}

func (l *loop) get() ([]byte, error) {
	l.once.Do(func() {
		song, ok := music.Lookup(l.name)
		if !ok {
			l.err = fmt.Errorf("no song %q", l.name)
			return
		}
		samples, err := music.RenderSong(song, musicSeed)
		if err != nil {
			l.err = fmt.Errorf("render %s: %w", l.name, err)
			return
		}
		l.pcm = synth.PCM(samples)
	})
	return l.pcm, l.err
}
