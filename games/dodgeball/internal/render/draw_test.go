package render

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/art"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/roster"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/scene"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// pngDirEnv, when set, makes TestDrawEveryScene write each frame there.
const pngDirEnv = "RENDER_PNG_DIR"

const testSeed = 7

type fixture struct {
	r     *Renderer
	state sim.State
	room  lobby.State // the host, one ready guest (P2) and NPCs
	guest lobby.PlayerNo
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	chars, err := roster.Load()
	if err != nil {
		t.Fatal(err)
	}
	a, err := art.Load(chars)
	if err != nil {
		t.Fatal(err)
	}
	st, err := sim.New(roster.SetupFor(chars, testSeed, roster.Employees(chars)[0], sim.DefaultRules()))
	if err != nil {
		t.Fatal(err)
	}
	var cfg lobby.Config
	for _, c := range chars {
		if c.Boss {
			cfg.Boss = c.ID
		} else {
			cfg.Chars = append(cfg.Chars, c.ID)
		}
	}
	room, err := lobby.New(cfg, 6, testSeed)
	if err != nil {
		t.Fatal(err)
	}
	room, p2, err := lobby.Join(room)
	if err != nil {
		t.Fatal(err)
	}
	if room, err = lobby.SetReady(room, p2, true); err != nil {
		t.Fatal(err)
	}
	return fixture{r: &Renderer{Art: a, Chars: chars}, state: st, room: room, guest: p2}
}

// views lists one View per scene and role worth looking at.
func (fx fixture) views() map[string]View {
	base := View{State: fx.state, Lobby: fx.room}
	tags := []Tag{{Actor: fx.state.P1, Label: "P1"}, {Actor: fx.state.P1 + 1, Label: "P2"}}
	rooms := []RoomRow{
		{Title: "小明的房間", Count: "3/8 人", Joinable: true},
		{Title: "阿華的房間", Count: "8/8 人", Joinable: false},
	}
	at := func(f scene.Flow, edit func(*View)) View {
		v := base
		v.Flow = f
		if edit != nil {
			edit(&v)
		}
		return v
	}
	asGuest := func(v *View) { v.Tags, v.Me, v.MyPlayer = tags, fx.state.P1+1, fx.guest }
	out := map[string]View{}
	for _, role := range []scene.Role{scene.RoleSolo, scene.RoleHost, scene.RoleGuest} {
		for _, sc := range allScenes() {
			edit := func(v *View) {}
			if role == scene.RoleGuest {
				edit = asGuest
			}
			out[fmt.Sprintf("role%d-scene%d", role, sc)] = at(scene.Flow{Scene: sc, Role: role}, edit)
		}
	}
	out["lan"] = at(scene.Flow{Scene: scene.SceneLAN, Rooms: 2, Cursor: 2}, func(v *View) { v.Rooms = rooms })
	out["lanempty"] = at(scene.Flow{Scene: scene.SceneLAN, Cursor: 1}, nil)
	long := make([]RoomRow, 0, 12)
	for i := range 12 {
		long = append(long, RoomRow{Title: fmt.Sprintf("房間 %d", i+1), Count: "2/8 人", Joinable: i%3 != 0})
	}
	out["lanlong"] = at(scene.Flow{Scene: scene.SceneLAN, Rooms: 12, Cursor: 11}, func(v *View) { v.Rooms = long })
	out["lanshort"] = at(scene.Flow{Scene: scene.SceneLAN, Rooms: 2, Cursor: 1}, func(v *View) { v.Rooms = rooms[:1] }) // owner sent fewer rows
	out["ipentry"] = at(scene.Flow{Scene: scene.SceneIPEntry, Text: "192.168.1.23"}, nil)
	out["connecting"] = at(scene.Flow{Scene: scene.SceneConnecting}, nil)
	out["notice"] = at(scene.Flow{Scene: scene.SceneNotice, Notice: "版本不同，請更新遊戲"}, nil)
	out["guestmenu"] = at(scene.Flow{Scene: scene.SceneGuestMenu, Role: scene.RoleGuest, Cursor: 1}, asGuest)
	out["hostpaused"] = at(scene.Flow{Scene: scene.ScenePlay, Role: scene.RoleGuest}, func(v *View) { asGuest(v); v.HostPaused = true })
	out["guestplay"] = at(scene.Flow{Scene: scene.ScenePlay, Role: scene.RoleGuest}, asGuest)
	out["hostlobby"] = at(scene.Flow{Scene: scene.SceneLobby, Role: scene.RoleHost, Cursor: scene.LobbyStart}, func(v *View) { v.HostIP = "192.168.1.23" })
	out["guestlobby"] = at(scene.Flow{Scene: scene.SceneLobby, Role: scene.RoleGuest, Cursor: scene.GuestCard}, asGuest)
	out["guestlobbyready"] = at(scene.Flow{Scene: scene.SceneLobby, Role: scene.RoleGuest, Cursor: scene.GuestReady}, asGuest)
	out["guestresults"] = at(scene.Flow{Scene: scene.SceneResults, Role: scene.RoleGuest}, asGuest)
	out["title"] = at(scene.Flow{Scene: scene.SceneTitle, Cursor: 1}, nil)
	return out
}

func allScenes() []scene.Scene {
	var all []scene.Scene
	for s := scene.SceneTitle; s <= scene.SceneGuestMenu; s++ {
		all = append(all, s)
	}
	return all
}

// TestDrawEveryScene is a smoke test: every scene × role draws without
// panicking. With RENDER_PNG_DIR set it also writes each frame as a PNG.
func TestDrawEveryScene(t *testing.T) {
	fx := newFixture(t)
	dir := os.Getenv(pngDirEnv)
	for name, v := range fx.views() {
		t.Run(name, func(t *testing.T) {
			dst := ebiten.NewImage(sim.ScreenW, sim.ScreenH)
			fx.r.Draw(dst, v)
			if dir != "" {
				writePNG(t, dst, filepath.Join(dir, name+".png"))
			}
		})
	}
}

func writePNG(t *testing.T, img *ebiten.Image, path string) {
	t.Helper()
	rgba := image.NewRGBA(img.Bounds())
	img.ReadPixels(rgba.Pix)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, rgba); err != nil {
		t.Fatal(err)
	}
}
