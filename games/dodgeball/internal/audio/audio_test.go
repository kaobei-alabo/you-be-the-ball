package audio

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	l := newLimiter(40 * time.Millisecond)
	t0 := time.Unix(100, 0)
	if !l.allow(SoundHit, t0) {
		t.Fatal("first must pass")
	}
	if l.allow(SoundHit, t0.Add(10*time.Millisecond)) {
		t.Error("too soon must be blocked")
	}
	if !l.allow(SoundLand, t0.Add(10*time.Millisecond)) {
		t.Error("other sound independent")
	}
	if !l.allow(SoundHit, t0.Add(40*time.Millisecond)) {
		t.Error("after gap must pass")
	}
	if l.allow(Sound(-1), t0) || l.allow(soundCount, t0) {
		t.Error("unknown sound rejected")
	}
}

func TestPlayUnknownAndNilSafe(t *testing.T) {
	var p *Player
	p.Play(SoundHit) // nil receiver must not panic
	q := &Player{}
	q.Play(Sound(99))
	q.Play(SoundHit) // no context: ignored
}

func TestRecipesCoverAllSounds(t *testing.T) {
	for s := Sound(0); s < soundCount; s++ {
		if _, ok := recipes[s]; !ok {
			t.Errorf("no recipe for sound %d", s)
		}
	}
}

func TestRenderAllBuffers(t *testing.T) {
	bufs := renderAll()
	for s := Sound(0); s < soundCount; s++ {
		if len(bufs[s]) == 0 || len(bufs[s])%4 != 0 {
			t.Errorf("sound %d: bad buffer len %d", s, len(bufs[s]))
		}
	}
}

func TestNewAndPlay(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Skipf("no audio device: %v", err)
	}
	for s := Sound(0); s < soundCount; s++ {
		p.Play(s)
	}
}

func TestCinematicRecipeRendered(t *testing.T) {
	bufs := renderAll()
	if len(bufs[SoundCinematic]) == 0 {
		t.Fatal("cinematic sting empty")
	}
}
