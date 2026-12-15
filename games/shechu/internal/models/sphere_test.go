package models

import (
	"math"
	"testing"
)

// TestSphereGivesSignedAzimuths: a sphere's radius function sees every
// azimuth in (-π, π], whatever list of azimuths it is built on, so a
// haircut's |az| is the same on both sides of the face. (With mirrored's
// 2π-h the 社畜's right half took the side hair's volume everywhere and
// its face bulged over its own hair and glasses: the portraits' blotches.)
func TestSphereGivesSignedAzimuths(t *testing.T) {
	cases := []struct {
		name   string
		around []float64
	}{
		{"mirrored", mirrored(deg(12, 45, 100, 135)...)},
		{"even", even(8)},
		{"the close-up head", detailHeroClose.headAround},
	}
	for _, c := range cases {
		var m mesh
		var got []float64
		m.sphere(v3{}, v3{1, 1, 1}, c.around, polarRows(4), one(hHead), func(az, pol float64) float64 {
			got = append(got, az)
			return 1 + 0.2*math.Abs(az) // a volume by |az|, as a haircut's
		}, solid(0))
		for _, az := range got {
			if az <= -math.Pi || az > math.Pi {
				t.Errorf("%s: the radius function was given azimuth %.3f", c.name, az)
				break
			}
		}
		for _, v := range m.v { // the shape is then mirror-symmetric in x
			if !hasVert(m.v, v3{-v.p[0], v.p[1], v.p[2]}) {
				t.Errorf("%s: no mirror image of %v", c.name, v.p)
				break
			}
		}
	}
}

func hasVert(vs []vert, p v3) bool {
	for _, v := range vs {
		if v.p.sub(p).length() < 1e-9 {
			return true
		}
	}
	return false
}
