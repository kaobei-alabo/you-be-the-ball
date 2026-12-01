package audio

import (
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio/music"
)

func newTestEngine() *musicEngine {
	return &musicEngine{mixer: music.NewMixer(100)}
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestThemesHaveSongs(t *testing.T) {
	for th := ThemeNone + 1; th < themeCount; th++ {
		name, ok := themeSong[th]
		if !ok {
			t.Fatalf("theme %d has no song", th)
		}
		if _, ok := music.Lookup(name); !ok {
			t.Fatalf("song %q missing", name)
		}
	}
}

func TestMusicSwitching(t *testing.T) {
	e := newTestEngine()
	e.set(ThemeNone) // already none: no-op
	e.set(Theme(99))
	e.set(Theme(-1))
	if e.mixer.Current() != -1 {
		t.Fatal("nothing should play")
	}
	e.set(ThemeMenu)
	waitFor(t, "menu theme", func() bool { return e.mixer.Current() == int(ThemeMenu) })
	buf := make([]byte, 4096)
	e.mixer.Read(buf)
	e.set(ThemeMenu) // same theme: no-op
	e.set(ThemeMatch)
	waitFor(t, "match theme", func() bool { return e.mixer.Current() == int(ThemeMatch) })
	e.set(ThemeNone)
	if e.mixer.Current() != -1 {
		t.Fatal("ThemeNone must stop")
	}
}

func TestMusicSupersededWhileRendering(t *testing.T) {
	e := newTestEngine()
	e.set(ThemeMatch)
	e.set(ThemeNone) // before the render finishes
	time.Sleep(50 * time.Millisecond)
	waitFor(t, "render done", func() bool {
		e.loops[ThemeMatch].once.Do(func() {})
		return len(e.loops[ThemeMatch].pcm) > 0
	})
	time.Sleep(50 * time.Millisecond)
	if e.mixer.Current() != -1 {
		t.Fatal("a superseded render must not start playing")
	}
}

func TestLoopErrors(t *testing.T) {
	var l loop
	if _, err := l.get("nope"); err == nil {
		t.Fatal("expected error for unknown song")
	}
}

func TestPlayMusicNilSafe(t *testing.T) {
	var p *Player
	p.PlayMusic(ThemeMenu)
	(&Player{}).PlayMusic(ThemeMenu)
}

func TestCinematicRecipeRendered(t *testing.T) {
	bufs := renderAll()
	if len(bufs[SoundCinematic]) == 0 {
		t.Fatal("cinematic sting empty")
	}
}
