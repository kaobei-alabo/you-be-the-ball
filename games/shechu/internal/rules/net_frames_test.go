package rules_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/realtime"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// frameDur is one 60 Hz frame: the clock the guests' Models are given.
const frameDur = time.Second / 60

// hostFrame steps the host one frame with seat 0's driver, checks the
// hard rule on its sim and keeps what the guests must match.
func (r *netRun) hostFrame(t *testing.T, h *realtime.Host[pic, in, ev], k *keeper, ds map[game.SeatID]devdrive.Driver, m *gobMeter) {
	t.Helper()
	p := r.final
	mine := ds[0].Next(&p, 0)
	state, evs, over, result := h.Frame(mine)
	if r.over {
		return
	}
	if s := rules.StateOf(k.m); s != nil && r.solidErr == nil {
		if err := s.CheckSolid(); err != nil {
			r.solidErr = err
			t.Errorf("tick %d: %v", state.Tick, err)
		}
	}
	if state.Phase == rules.PhaseFight && r.fightAt < 0 {
		r.fightAt = r.frames
	}
	if state.Phase == rules.PhaseEnding && r.endAt < 0 {
		r.endAt = r.frames
	}
	if _, seen := r.hostPics[state.Tick]; !seen {
		r.hostPics[state.Tick] = picHash(t, &state)
		r.hostFirst[state.Tick] = len(r.hostEvs)
		r.hostEvs = append(r.hostEvs, evs...)
		for seat, hp := range state.Heroes {
			if hp.Flags&rules.HeroAway != 0 {
				r.awayTicks[seat] = append(r.awayTicks[seat], state.Tick)
			}
		}
		if state.Phase == rules.PhaseFight {
			r.evCounts = append(r.evCounts, len(evs))
			r.picBytes = append(r.picBytes, m.add(t, state, evs))
		}
	}
	r.final, r.over, r.result = state, over, result
}

// guestFrame runs one frame of a guest: its driver's keys from what it
// shows, the picture checked against the host's of the same tick, and its
// Model fed and drawn as the screen would.
func (r *netRun) guestFrame(t *testing.T, l *link, seat int, d devdrive.Driver) {
	t.Helper()
	var keys in
	if l.ok {
		keys = d.Next(&l.last, game.SeatID(seat))
	}
	state, evs, ok, over, result, err := l.g.Frame(keys)
	l.evs = append(l.evs, evs...)
	if err != nil {
		l.err = err
		return
	}
	if !ok {
		return
	}
	l.frames++
	if want, seen := r.hostPics[state.Tick]; seen && !l.over && picHash(t, &state) != want {
		r.mismatch++
		if r.mismatch == 1 {
			t.Errorf("seat %d: the picture of tick %d differs from the host's", seat, state.Tick)
		}
	}
	l.last, l.ok, l.over, l.result = state, true, over, result
	if l.model != nil {
		now := time.Duration(r.frames) * frameDur
		l.model.Push(state, evs, now)
		l.model.Held(view.DirOf(keys.Up, keys.Down, keys.Left, keys.Right), false)
		l.model.Frame(now)
		r.drawnAway += l.drawsAway(l.model.Frame(now+frameDur/2), &state)
	}
}

// drawsAway counts the 社畜 f draws that state has had away longer than
// their fade out (none should be).
func (l *link) drawsAway(f *view.Frame, state *pic) int {
	n := 0
	for seat, h := range state.Heroes {
		if h.Flags&rules.HeroAway == 0 {
			l.awaySince[seat] = 0
			continue
		}
		if l.awaySince[seat] == 0 {
			l.awaySince[seat] = state.Tick
		}
		if state.Tick-l.awaySince[seat] < awayGone {
			continue
		}
		for _, u := range f.Units {
			if u.Kind == world.KindHero && int(u.ID) == seat+1 {
				n++
			}
		}
	}
	return n
}

// awayGone is how many ticks after a 社畜 is first pictured away no guest
// may draw it: its fade, and the render clock's delay, with room.
const awayGone = 30

// picHash is the hash of p's gob: two pictures that show the same thing
// have the same one (gob writes an empty slice as it writes none).
func picHash(t *testing.T, p *pic) [32]byte {
	t.Helper()
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(p); err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(b.Bytes())
}

// wireFrame is a replica of framework/realtime's frame, for the size of
// what the host sends a guest each frame through its link's one encoder.
type wireFrame struct {
	State  pic
	Events []ev
	Over   bool
	Result []byte
	Hold   struct {
		Paused    bool
		Countdown int
	}
}

// gobMeter is one persistent gob encoder: the type descriptions go once,
// as on a link.
type gobMeter struct {
	buf bytes.Buffer
	enc *gob.Encoder
}

// add is the gob bytes of one frame of p and evs.
func (m *gobMeter) add(t *testing.T, p pic, evs []ev) int {
	t.Helper()
	if m.enc == nil {
		m.enc = gob.NewEncoder(&m.buf)
		if err := m.enc.Encode(wireFrame{}); err != nil { // the descriptions, not counted
			t.Fatal(err)
		}
	}
	m.buf.Reset()
	if err := m.enc.Encode(wireFrame{State: p, Events: evs}); err != nil {
		t.Fatal(err)
	}
	return m.buf.Len()
}
