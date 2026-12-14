package shechu

import (
	"runtime"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/scene3d"
)

// TestGameStartsNothing: registering the game starts no goroutine and no
// generation, so an app run that never plays it pays nothing (6.1, 7.5).
func TestGameStartsNothing(t *testing.T) {
	before := runtime.NumGoroutine()
	g := Game()
	time.Sleep(20 * time.Millisecond) // a goroutine Game started would be running by now
	if after := runtime.NumGoroutine(); after != before {
		t.Errorf("Game() changed the goroutines from %d to %d", before, after)
	}
	if scene3d.Started() {
		t.Error("Game() started the asset generation (scene3d.Prepare)")
	}
	if g.Info.ID != "shechu" || g.Info.Name != "社畜亂打" {
		t.Errorf("Info %+v", g.Info)
	}
}

// TestGameRegisters: the app's shell accepts the game (cmd/party registers
// it; Register panics on an invalid Info).
func TestGameRegisters(t *testing.T) {
	if err := Game().Info.Validate(); err != nil {
		t.Fatal(err)
	}
}
