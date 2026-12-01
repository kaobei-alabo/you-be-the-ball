package sim

import (
	"bytes"
	"encoding/gob"
	"reflect"
	"testing"
)

func TestRNGGobRoundTrip(t *testing.T) {
	r := NewRNG(42)
	r.Uint64() // advance so the state is not the seed state
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(&r); err != nil {
		t.Fatalf("encode: %v", err)
	}
	var got RNG
	if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for i := 0; i < 8; i++ {
		if a, b := r.Uint64(), got.Uint64(); a != b {
			t.Fatalf("draw %d: %d != %d", i, a, b)
		}
	}
}

func TestRNGGobDecodeRejectsGarbage(t *testing.T) {
	var r RNG
	if err := r.GobDecode([]byte("bad")); err == nil {
		t.Fatal("GobDecode accepted garbage")
	}
}

func TestStateGobRoundTrip(t *testing.T) {
	roles := []Role{RoleBoss}
	for i := 0; i < 13; i++ {
		roles = append(roles, RoleEmployee)
	}
	s, err := New(Setup{Seed: 7, Roles: roles, P1: 1})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(s); err != nil {
		t.Fatalf("encode: %v", err)
	}
	var got State
	if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !reflect.DeepEqual(s, got) {
		t.Fatalf("round trip differs:\n%+v\n%+v", s, got)
	}
}
