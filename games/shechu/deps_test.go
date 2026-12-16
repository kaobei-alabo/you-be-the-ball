package shechu

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
)

// The dependency rules of architecture section 1, checked with
// `go list -deps -test -json` over the whole module:
//
//	(a) each package's direct imports are a subset of its row below;
//	(b) the rules side reaches neither Ebitengine nor Tetra3D at all, world
//	    and kit reach nothing of this module, and the drivers and proof
//	    harnesses never reach the app.
//
// Two different fields are read because a transitive "must not import" rule
// means nothing here: view reaches sim through rules, screen reaches tetra3d
// through scene3d and framework/consensus through shell.

const module = "github.com/kaobei-alabo/you-be-the-ball"

const (
	ebiten = "github.com/hajimehoshi/ebiten/v2"
	tetra  = "github.com/solarlune/tetra3d"
)

// allowed is one package's row: what it may import directly besides the
// standard library. mod entries are module paths relative to the module
// (a bare name is a shechu internal package); ext entries are third-party
// path prefixes.
type allowed struct{ mod, ext []string }

// rows is the direct-import table, by path relative to games/shechu.
var rows = map[string]allowed{
	"internal/world":    {},
	"internal/kit":      {},
	"internal/phys":     {mod: []string{"world"}},
	"internal/sim":      {mod: []string{"world", "phys", "kit"}},
	"internal/rules":    {mod: []string{"framework/game", "sim", "phys", "kit", "world"}},
	"internal/view":     {mod: []string{"framework/game", "rules", "phys", "world", "kit", "worldgen"}},
	"internal/worldgen": {mod: []string{"world"}, ext: []string{"golang.org/x/image"}},
	"internal/models":   {mod: []string{"world", "kit"}, ext: []string{"github.com/qmuntal/gltf"}},
	"internal/devdrive": {mod: []string{"framework/game", "rules", "world", "kit"}},
	"internal/bot":      {mod: []string{"framework/game", "rules", "world", "kit"}},
	"internal/proof": {mod: []string{"framework/game", "framework/gametest", "framework/realtime",
		"rules", "sim", "phys", "world", "kit", "devdrive"}},
	"internal/scene3d": {mod: []string{"worldgen", "models", "view", "world", "kit", "shell/ui"},
		ext: []string{tetra, ebiten}},
	"internal/hud":   {mod: []string{"view", "rules", "kit", "world", "shell/ui"}, ext: []string{ebiten}},
	"internal/audio": {mod: []string{"view", "shell/sound", "shell/sound/synth"}, ext: []string{ebiten + "/audio"}},
	"internal/screen": {mod: []string{"shell", "shell/ui", "shell/sound", "shell/sound/music", "framework/game",
		"rules", "view", "scene3d", "hud", "audio", "bot"}, ext: []string{ebiten}},
	"":             {mod: []string{"shell", "screen"}},
	"cmd/mapcheck": {mod: []string{"world"}},
	"cmd/shechu3d": {mod: []string{"scene3d", "worldgen", "models", "view", "hud", "world", "kit", "shell/ui"},
		ext: []string{ebiten}},
	"cmd/devplay": {mod: []string{"shell", "shell/ui", "framework/game", "framework/realtime", "rules",
		"devdrive", "screen", "view", "kit", "world", "bot"}, ext: []string{ebiten}},
}

// pure are the rules-side packages: no Ebitengine, no Tetra3D anywhere in
// their dependencies. Each must exist (CI's SHECHU_PURE list names them).
var pure = []string{"world", "kit", "phys", "sim", "rules", "view", "worldgen", "models", "devdrive", "proof", "bot"}

// listed is the part of `go list -json` the test reads.
type listed struct {
	ImportPath string
	ForTest    string
	Standard   bool
	Imports    []string
	Deps       []string
}

func (p listed) isTest() bool { return p.ForTest != "" || strings.HasSuffix(p.ImportPath, ".test") }

const shechu = module + "/games/shechu"

// resolve turns a row entry into an import path.
func resolve(entry string) string {
	if strings.Contains(entry, "/") || entry == "shell" {
		return module + "/" + entry
	}
	return shechu + "/internal/" + entry
}

var (
	listOnce sync.Once
	listPkgs map[string]listed
	listErr  error
)

// listModule is every package of the module and its dependencies, test
// variants included, listed once per test binary.
func listModule(t *testing.T) map[string]listed {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command:", err)
	}
	listOnce.Do(func() { listPkgs, listErr = goList(goBin) })
	if listErr != nil {
		t.Fatal(listErr)
	}
	return listPkgs
}

func goList(goBin string) (map[string]listed, error) {
	cmd := exec.Command(goBin, "list", "-deps", "-test", "-json", module+"/...")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %v\n%s", err, stderr.String())
	}
	pkgs := map[string]listed{}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listed
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return pkgs, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list output: %w", err)
		}
		pkgs[p.ImportPath] = p
	}
}

func TestDirectImports(t *testing.T) {
	pkgs := listModule(t)
	for path, p := range pkgs {
		if p.isTest() || (path != shechu && !strings.HasPrefix(path, shechu+"/")) {
			continue
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(path, shechu), "/")
		row, ok := rowOf(rel)
		if !ok {
			t.Errorf("%s has no row in the dependency table (architecture section 1)", path)
			continue
		}
		for _, imp := range p.Imports {
			if pkgs[imp].Standard || row.permits(imp) {
				continue
			}
			t.Errorf("%s imports %s, which its row does not allow", rel, imp)
		}
	}
}

// rowOf finds the row of a package; a package below an internal package
// (such as worldgen/atlas) shares its parent's row.
func rowOf(rel string) (allowed, bool) {
	for r := rel; ; {
		if row, ok := rows[r]; ok {
			return row, true
		}
		i := strings.LastIndex(r, "/")
		if i < 0 || !strings.HasPrefix(r, "internal/") || r[:i] == "internal" {
			return allowed{}, false
		}
		r = r[:i]
	}
}

func (a allowed) permits(imp string) bool {
	if slices.ContainsFunc(a.mod, func(e string) bool { return resolve(e) == imp }) {
		return true
	}
	return slices.ContainsFunc(a.ext, func(e string) bool { return imp == e || strings.HasPrefix(imp, e+"/") })
}

func TestTheRulesSideIsPure(t *testing.T) {
	pkgs := listModule(t)
	for _, name := range pure {
		path := resolve(name)
		p, ok := pkgs[path]
		if !ok {
			t.Errorf("%s does not exist (the CI list needs every pure package)", path)
			continue
		}
		for _, root := range []string{"github.com/hajimehoshi/ebiten", tetra} { // one line per root, not per subpackage
			if slices.ContainsFunc(p.Deps, func(d string) bool { return strings.HasPrefix(d, root) }) {
				t.Errorf("%s depends on %s: the rules side must not reach Ebitengine or Tetra3D", name, root)
			}
		}
		if name != "world" && name != "kit" {
			continue
		}
		for _, d := range p.Deps {
			if strings.HasPrefix(d, module+"/") {
				t.Errorf("%s depends on %s: it may use the standard library only", name, d)
			}
		}
	}
}

func TestDriversAndProofNeverReachTheApp(t *testing.T) {
	pkgs := listModule(t)
	devdrive, proof := resolve("devdrive"), resolve("proof")
	if _, ok := pkgs[module+"/cmd/party"]; !ok {
		t.Fatal("cmd/party is not in the module listing")
	}
	for path, p := range pkgs {
		if p.isTest() || !strings.HasPrefix(path, module+"/") {
			continue
		}
		if slices.Contains(p.Deps, devdrive) && path != proof && path != shechu+"/cmd/devplay" {
			t.Errorf("%s depends on devdrive: only cmd/devplay, proof and tests may", path)
		}
		if slices.Contains(p.Deps, proof) {
			t.Errorf("%s depends on proof: only _test files may", path)
		}
	}
}
