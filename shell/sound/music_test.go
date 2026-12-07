package sound

import (
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/music"
)

// waitFor waits for cond: songs render in the background, slowly under -race.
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

func id(song string) int { return slices.Index(music.Names(), song) }

func TestTheSongChangesAndStops(t *testing.T) {
	p := newPlayer(nil)
	p.set("") // nothing playing already
	if p.mixer.Current() != -1 || p.song() != "" {
		t.Fatal("nothing should play")
	}
	p.set(music.Village)
	waitFor(t, "village", func() bool { return p.mixer.Current() == id(music.Village) })
	p.mixer.Read(make([]byte, 4096))
	p.set(music.Village) // the song playing: left alone
	p.set(music.Forest)
	waitFor(t, "forest", func() bool { return p.mixer.Current() == id(music.Forest) })
	if p.song() != music.Forest {
		t.Errorf("song %q, want %q", p.song(), music.Forest)
	}
	p.set("")
	if p.mixer.Current() != -1 {
		t.Fatal(`"" must stop the music`)
	}
}

func TestANameWithNoSongPlaysNothing(t *testing.T) {
	p := newPlayer(nil)
	p.set(music.Village)
	p.set("no such song")
	if p.song() != "" || p.mixer.Current() != -1 {
		t.Errorf("song %q, mixer %d: want silence", p.song(), p.mixer.Current())
	}
}

func TestASongChangedWhileRenderingIsNotPlayed(t *testing.T) {
	p := newPlayer(nil)
	p.set(music.Forest)
	p.set("") // before it is rendered
	waitFor(t, "forest rendered", func() bool {
		pcm, _ := p.loops[music.Forest].get()
		return len(pcm) > 0
	})
	time.Sleep(50 * time.Millisecond)
	if p.mixer.Current() != -1 {
		t.Fatal("a song no longer wanted started")
	}
}

func TestTheMusicFollowsTheVolume(t *testing.T) {
	defer SetVolumes(1, 1)
	p := newPlayer(nil)
	SetVolumes(0.5, 1)
	p.follow()
	if want := musicGain * 0.5; p.applied != want {
		t.Errorf("gain %v, want %v", p.applied, want)
	}
	SetVolumes(0, 1)
	p.follow()
	if p.applied != 0 {
		t.Errorf("gain %v with the music off, want 0", p.applied)
	}
}

// TestSetVolumesReachesTheMusicPlaying: the settings screen changes the
// volume of the song already playing, at once.
func TestSetVolumesReachesTheMusicPlaying(t *testing.T) {
	defer SetVolumes(1, 1)
	p := musicEngine()
	SetVolumes(0.25, 1)
	p.mu.Lock()
	got := p.applied
	p.mu.Unlock()
	if want := musicGain * 0.25; got != want {
		t.Errorf("gain %v, want %v", got, want)
	}
}

func TestEverySongRenders(t *testing.T) {
	for _, name := range music.Names() {
		if pcm, err := (&loop{name: name}).get(); err != nil || len(pcm) == 0 {
			t.Errorf("%s: %d bytes, %v", name, len(pcm), err)
		}
	}
	if _, err := (&loop{name: "nope"}).get(); err == nil {
		t.Error("a song that does not exist rendered")
	}
}
