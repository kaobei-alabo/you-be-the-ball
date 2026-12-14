package main

import (
	"errors"
	"net"
	"testing"
	"time"
)

// deadConn is a link whose far end has gone: every write fails.
type deadConn struct{ net.Conn }

func (deadConn) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }
func (deadConn) Close() error              { return nil }

// TestLagConnNeverHangs: once the far end is gone, the realtime link may
// keep writing at 60 a second for as long as it likes; neither Write nor
// Close may then block (a blocked Write holding the lock hung devplay at
// exit).
func TestLagConnNeverHangs(t *testing.T) {
	c := newLagConn(deadConn{}, &links{lag: time.Millisecond, seed: 1})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 3 * cap(c.q) {
			_, _ = c.Write([]byte("picture"))
		}
		_ = c.Close()
		if _, err := c.Write([]byte("late")); !errors.Is(err, net.ErrClosed) {
			t.Errorf("a write after Close: %v, want net.ErrClosed", err)
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Write or Close blocked after the far end went away")
	}
}

// TestRunEndsWithoutShots: -run ends the run by itself whether or not
// -shots asks for screenshots (without -shots no shot is ever taken, so
// the shot list must not hold it open).
func TestRunEndsWithoutShots(t *testing.T) {
	for _, c := range []struct {
		name   string
		shots  string
		at     string
		nextSh int
		sim    time.Duration
		want   bool
	}{
		{"no -shots, at the end", "", "", 0, 5 * time.Second, true},
		{"no -shots, -shot-at given", "", "2s", 0, 5 * time.Second, true},
		{"no -shots, before the end", "", "", 0, 4 * time.Second, false},
		{"-shots, last shot not taken", "/tmp/x", "", 0, 5 * time.Second, false},
		{"-shots, all shots taken", "/tmp/x", "", 1, 5 * time.Second, true},
	} {
		o := opts{run: 5 * time.Second, shots: c.shots, shotAt: c.at}
		at, err := parseTimes(o)
		if err != nil {
			t.Fatal(err)
		}
		if got := runDone(o, c.sim, c.nextSh, at); got != c.want {
			t.Errorf("%s: done %v, want %v (shots %v)", c.name, got, c.want, at)
		}
	}
}
