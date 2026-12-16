package scene3d

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/models"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
	"github.com/kaobei-alabo/you-be-the-ball/shell/ui"
)

// Assets are the generated world and models, CPU side, before upload.
type Assets struct {
	World  *worldgen.Scene
	Models map[models.Spec]models.Model
	// Specs is Models' keys in models.Needed order, so uploads run in a
	// fixed order.
	Specs []models.Spec
	// Fits is how much each standing creature's model is stretched along
	// X and Z to cover its solid box (creatures.go, fitFixed); worked out
	// here, off the game goroutine, because it poses every clip.
	Fits map[models.Spec][2]float32
	// How long the two parts took, for devplay -bench.
	ModelsTook, WorldTook time.Duration
}

// Pending is generation in progress. Its methods never block.
type Pending struct {
	mu     sync.Mutex
	cast   bool // the models are done
	done   bool // everything is done
	assets *Assets
	err    error
}

var (
	prepareOnce sync.Once
	pending     *Pending
	started     atomic.Bool
)

// Prepare starts generating the assets the first time it is called in the
// app run, and returns at once. One goroutine builds every 社畜's models
// first (the pick screen's portraits need them), then the world through
// worldgen.Build with MaxWorkers, which adds at most one more goroutine:
// at most MaxWorkers in all, never the game's (architecture 6.1).
func Prepare() *Pending {
	prepareOnce.Do(func() {
		started.Store(true)
		pending = &Pending{}
		go pending.generate()
	})
	return pending
}

// Started is whether Prepare has been called in this run: TestGameStartsNothing
// checks that registering the game starts no work.
func Started() bool { return started.Load() }

// generate is the background work behind Prepare.
func (p *Pending) generate() {
	a := &Assets{Models: map[models.Spec]models.Model{}, Fits: map[models.Spec][2]float32{}}
	t0 := time.Now()
	w := world.Get()
	all := make([]kit.CharID, kit.NChars)
	for i := range all {
		all[i] = kit.CharID(i)
	}
	for _, s := range models.Needed(all) {
		m, err := models.Build(s)
		if err != nil {
			p.finish(nil, fmt.Errorf("scene3d: model %s: %w", s.Name(), err))
			return
		}
		a.Models[s] = m
		a.Specs = append(a.Specs, s)
		if world.FixedKind(s.Kind) {
			if a.Fits[s], err = fitFixed(m, s.Kind); err != nil {
				p.finish(nil, fmt.Errorf("scene3d: model %s: %w", s.Name(), err))
				return
			}
		}
	}
	a.ModelsTook = time.Since(t0)
	p.mu.Lock()
	p.cast = true
	p.mu.Unlock()

	t1 := time.Now()
	font, _ := ui.Fonts.ReadFile(ui.FontFile) // sign text; without it the signs are plain boards
	sc, err := worldgen.Build(w, worldgen.Options{Font12: font, Level: 1, Workers: MaxWorkers})
	if err != nil {
		p.finish(nil, fmt.Errorf("scene3d: world: %w", err))
		return
	}
	a.World = sc
	a.WorldTook = time.Since(t1)
	p.finish(a, nil)
}

func (p *Pending) finish(a *Assets, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cast = p.cast || err != nil
	p.done, p.assets, p.err = true, a, err
}

// Ready is whether everything is generated (or generation failed: Get
// then returns the error).
func (p *Pending) Ready() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.done
}

// Models is whether the cast is generated (the pick screen can show
// portraits).
func (p *Pending) Models() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cast
}

// Get is the assets; call it only once Ready is true.
func (p *Pending) Get() (*Assets, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.done {
		return nil, errors.New("scene3d: assets asked for before they are ready")
	}
	return p.assets, p.err
}

// Wait blocks until the assets are ready, for tools and tests only (never
// the game: its Draw polls Ready).
func (p *Pending) Wait(limit time.Duration) (*Assets, error) {
	for end := time.Now().Add(limit); !p.Ready(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			return nil, errors.New("scene3d: assets not ready in time")
		}
	}
	return p.Get()
}
