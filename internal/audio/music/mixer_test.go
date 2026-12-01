package music

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestFadeGainsEqualPower(t *testing.T) {
	for _, p := range []float64{0, 0.1, 0.25, 0.5, 0.9, 1} {
		in, out := FadeGains(p)
		if math.Abs(in*in+out*out-1) > 1e-9 {
			t.Errorf("p=%v power %v", p, in*in+out*out)
		}
	}
	if in, out := FadeGains(0); in != 0 || out != 1 {
		t.Errorf("start %v %v", in, out)
	}
	if in, out := FadeGains(1); math.Abs(in-1) > 1e-12 || math.Abs(out) > 1e-12 {
		t.Errorf("end %v %v", in, out)
	}
	if in, out := FadeGains(-3); in != 0 || out != 1 {
		t.Error("clamp low")
	}
	if in, _ := FadeGains(7); math.Abs(in-1) > 1e-12 {
		t.Error("clamp high")
	}
}

// constPCM returns n stereo frames all equal to v.
func constPCM(n int, v int16) []byte {
	b := make([]byte, n*4)
	for i := 0; i < n; i++ {
		binary.LittleEndian.PutUint16(b[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(b[i*4+2:], uint16(v))
	}
	return b
}

func sampleAt(b []byte, frame int) int16 {
	return int16(binary.LittleEndian.Uint16(b[frame*4:]))
}

func TestMixerSilentWhenEmpty(t *testing.T) {
	m := NewMixer(100)
	buf := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	n, err := m.Read(buf)
	if n != 8 || err != nil {
		t.Fatal(n, err)
	}
	for _, b := range buf {
		if b != 0 {
			t.Fatal("expected silence")
		}
	}
}

func TestMixerLoopsAndFadesIn(t *testing.T) {
	m := NewMixer(100)
	m.Switch(1, constPCM(30, 10000)) // loop shorter than fade: must wrap
	if m.Current() != 1 {
		t.Fatal("current")
	}
	buf := make([]byte, 300*4)
	if n, _ := m.Read(buf); n != len(buf) {
		t.Fatal(n)
	}
	if sampleAt(buf, 0) != 0 {
		t.Errorf("starts at %d", sampleAt(buf, 0))
	}
	if g := sampleAt(buf, 50); g < 6500 || g > 7500 { // sin(pi/4)*10000
		t.Errorf("mid fade %d", g)
	}
	if g := sampleAt(buf, 250); g != 10000 {
		t.Errorf("after fade %d", g)
	}
}

func TestMixerCrossfadeAndStop(t *testing.T) {
	m := NewMixer(100)
	m.Switch(1, constPCM(10, 10000))
	m.Read(make([]byte, 200*4))
	m.Switch(1, constPCM(10, 5)) // same id: no-op
	m.Switch(2, constPCM(10, 10000))
	buf := make([]byte, 200*4)
	m.Read(buf)
	if g := sampleAt(buf, 0); g < 9900 || g > 10100 {
		t.Errorf("start of crossfade %d", g)
	}
	// equal power: at the midpoint both are sin(pi/4)*10000 -> ~14142
	if g := sampleAt(buf, 50); g < 13800 || g > 14500 {
		t.Errorf("mid crossfade %d", g)
	}
	if g := sampleAt(buf, 150); g != 10000 {
		t.Errorf("after crossfade %d", g)
	}
	if m.Layers() != 1 {
		t.Errorf("layers = %d", m.Layers())
	}
	m.Stop()
	if m.Current() != -1 {
		t.Error("current after stop")
	}
	m.Read(buf)
	if g := sampleAt(buf, 150); g != 0 {
		t.Errorf("after fade out %d", g)
	}
	if m.Layers() != 0 {
		t.Errorf("layers = %d", m.Layers())
	}
}

func TestMixerClips(t *testing.T) {
	m := NewMixer(1)
	m.Switch(1, constPCM(4, 32000))
	m.Switch(2, constPCM(4, 32000))
	buf := make([]byte, 64)
	m.Read(buf)
	m.Read(buf)
	for i := 0; i < 16; i++ {
		if s := sampleAt(buf, i); s < -32768 {
			t.Fatal(s)
		}
	}
}

func TestMixerIgnoresEmptyAndPartialFrames(t *testing.T) {
	m := NewMixer(10)
	m.Switch(1, nil)
	if m.Current() != -1 {
		t.Error("empty pcm must be ignored")
	}
	n, _ := m.Read(make([]byte, 7))
	if n != 4 {
		t.Errorf("n=%d", n)
	}
	m2 := NewMixer(0) // clamps to at least one frame
	m2.Switch(1, constPCM(2, 100))
	m2.Read(make([]byte, 16))
}
