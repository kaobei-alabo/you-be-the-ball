package turn

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/consensus/room"
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
)

// PlayID numbers a Player's moves.
type PlayID int

// PlayResult is how a move ended: played at step Seq, or refused with the
// game's error Err.
type PlayResult struct {
	ID  PlayID
	Seq int
	Err error
}

// retryEvery is how long a Player waits before sending a move again when no
// host was reachable.
const retryEvery = 200 * time.Millisecond

// Player plays moves through a game.Sync without blocking a screen: Play
// returns at once and the outcome comes later from Results. Moves are sent
// one at a time, in order. A move that cannot reach the host is sent again
// with the same ID until it is played or refused, so it is never played
// twice; IDs start with a random prefix so they never repeat another
// Player's, say one from before the program restarted.
type Player struct {
	sync   game.Sync
	prefix string
	ctx    context.Context
	stop   context.CancelFunc
	queue  chan move
	wg     sync.WaitGroup

	mu      sync.Mutex
	next    PlayID
	results []PlayResult
}

type move struct {
	id  PlayID
	cmd []byte
}

// NewPlayer starts a Player on s. Close stops it.
func NewPlayer(s game.Sync) *Player {
	ctx, stop := context.WithCancel(context.Background())
	p := &Player{sync: s, prefix: room.Token()[:12], ctx: ctx, stop: stop, queue: make(chan move, 64)}
	p.wg.Add(1)
	go p.run()
	return p
}

// Play queues a move and returns its ID at once.
func (p *Player) Play(cmd []byte) PlayID {
	p.mu.Lock()
	p.next++
	id := p.next
	p.mu.Unlock()
	select {
	case p.queue <- move{id, cmd}:
	case <-p.ctx.Done():
	}
	return id
}

// Results returns the outcomes since the last call, in the order played.
func (p *Player) Results() []PlayResult {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := p.results
	p.results = nil
	return out
}

func (p *Player) run() {
	defer p.wg.Done()
	for {
		select {
		case m := <-p.queue:
			p.send(m)
		case <-p.ctx.Done():
			return
		}
	}
}

// send submits m until it is played or refused, or the Player is closed.
func (p *Player) send(m move) {
	id := p.prefix + "-" + strconv.Itoa(int(m.id))
	for {
		seq, err := p.sync.Submit(p.ctx, id, m.cmd)
		if !errors.Is(err, ErrNoHost) {
			p.mu.Lock()
			p.results = append(p.results, PlayResult{ID: m.id, Seq: seq, Err: err})
			p.mu.Unlock()
			return
		}
		select {
		case <-time.After(retryEvery):
		case <-p.ctx.Done():
			return
		}
	}
}

// Close stops sending; moves not yet played are dropped.
func (p *Player) Close() {
	p.stop()
	p.wg.Wait()
}
