package models

import (
	"bytes"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/qmuntal/gltf"
)

func TestEncodeGLBWritesBinaryGLTF(t *testing.T) {
	b, err := encodeGLB(gltf.NewDocument())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("glTF")) {
		t.Errorf("not a .glb: starts %q", b[:min(4, len(b))])
	}
}

// TestCheckerCatchesBrokenFiles proves the structural check is not
// vacuous: each broken variant of a good model must be reported.
func TestCheckerCatchesBrokenFiles(t *testing.T) {
	good, err := Build(Spec{Kind: world.KindHero})
	if err != nil {
		t.Fatal(err)
	}
	loops := map[string]bool{ClipIdle: true, ClipWalk: true}
	if errs := checkGLB(good.GLB, good.Clips, loops); len(errs) > 0 {
		t.Fatalf("the good model fails: %v", errs)
	}
	tests := []struct {
		name   string
		mutate func(d *gltf.Document)
		want   string
	}{
		{"parent before child", func(d *gltf.Document) {
			d.Nodes = append(d.Nodes, &gltf.Node{Name: "late"})
			d.Nodes[0].Children = append(d.Nodes[0].Children, len(d.Nodes)-1)
		}, "comes after it"},
		{"no colour names", func(d *gltf.Document) { d.Meshes[0].Extras = nil }, "colour channel"},
		{"loop flag", func(d *gltf.Document) {
			d.Animations[1].Extras = map[string]any{extraLoopMode: loopModeOneShot}
		}, "loop flag"},
		{"wrong bind", func(d *gltf.Document) {
			d.Nodes[d.Skins[0].Joints[2]].Translation = [3]float64{0, 9, 0}
		}, "not identity"},
		{"missing joint channel", func(d *gltf.Document) {
			d.Animations[0].Channels = d.Animations[0].Channels[1:]
		}, "no rotation channel"},
		{"clip renamed", func(d *gltf.Document) { d.Animations[0].Name = "run" }, "clips"},
		{"two primitives", func(d *gltf.Document) {
			d.Meshes[0].Primitives = append(d.Meshes[0].Primitives, d.Meshes[0].Primitives[0])
		}, "one primitive"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc := new(gltf.Document)
			if err := gltf.NewDecoder(bytes.NewReader(good.GLB)).Decode(doc); err != nil {
				t.Fatal(err)
			}
			tc.mutate(doc)
			b, err := encodeGLB(doc)
			if err != nil {
				t.Fatal(err)
			}
			errs := checkGLB(b, good.Clips, loops)
			if !strings.Contains(strings.Join(errs, "\n"), tc.want) {
				t.Errorf("want a problem with %q, got %v", tc.want, errs)
			}
		})
	}
}

// TestBadWeightsAreCaught writes a one-triangle model whose weights do
// not sum to one, through the real writer.
func TestBadWeightsAreCaught(t *testing.T) {
	sk := skeleton{{"root", -1, v3{}}, {"b", 0, v3{0, 1, 0}}}
	m := &mesh{}
	w := weights{j: [2]uint8{0, 1}, w: [2]float32{0.5, 0.4}}
	for _, p := range []v3{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}} {
		m.add(vert{p: p, n: v3{0, 0, 1}, w: w})
	}
	m.i = []uint16{0, 1, 2}
	b, err := writeGLB("bad", m, sk, nil)
	if err != nil {
		t.Fatal(err)
	}
	if errs := checkGLB(b, nil, nil); !strings.Contains(strings.Join(errs, "\n"), "weights sum") {
		t.Errorf("bad weights not caught: %v", errs)
	}
}

// TestTooWideIsRefused: the reach guard in Build sees a pose leaving the
// foot (here, both arms raised sideways).
func TestTooWideIsRefused(t *testing.T) {
	z := sizeOf(world.KindHero)
	sk, m := figureSkeleton(z), figureMesh(z, detailPlay, paletteOf(world.KindHero, world.TeamBlue))
	rot := make([]v3, figJoints)
	rot[jArmL], rot[jArmR] = v3{0, 0, 1.4}, v3{0, 0, -1.4}
	if e := sk.extentOf(m, pose{rot: rot}); e.reach <= z.r {
		t.Errorf("arms out reach %.3f, inside the foot's %.3f: the guard would miss it", e.reach, z.r)
	}
	if e := sk.extentOf(m, pose{rot: make([]v3, figJoints)}); e.reach > z.r {
		t.Errorf("the rest pose reaches %.3f, outside the foot's %.3f", e.reach, z.r)
	}
}
