package game

import (
	"strings"
	"testing"
)

func TestInfoValidate(t *testing.T) {
	ok := Info{ID: "cards", Name: "卡牌", Version: "1", MinPlayers: 2, MaxPlayers: 6, Mode: Turn}
	if err := ok.Validate(); err != nil {
		t.Fatal("valid info refused:", err)
	}
	for name, change := range map[string]func(*Info){
		"no id":           func(i *Info) { i.ID = "" },
		"id with a slash": func(i *Info) { i.ID = "a/b" },
		"no name":         func(i *Info) { i.Name = "" },
		"no version":      func(i *Info) { i.Version = "" },
		"min below one":   func(i *Info) { i.MinPlayers = 0 },
		"max below min":   func(i *Info) { i.MaxPlayers = 1 },
		"max above limit": func(i *Info) { i.MaxPlayers = MaxSeats + 1 },
		"no mode":         func(i *Info) { i.Mode = 0 },
		"unknown mode":    func(i *Info) { i.Mode = 9 },
	} {
		i := ok
		change(&i)
		if i.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestMatchSetupSeats(t *testing.T) {
	s := MatchSetup{Game: "dodgeball", Seats: []Seat{
		{ID: 0, Peer: "mia", Name: "Mia"},
		{ID: 1, Bot: true},
		{ID: 2, Peer: "ziv", Name: "Ziv"},
	}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := s.Humans(); len(got) != 2 || got[0].Peer != "mia" || got[1].Peer != "ziv" {
		t.Fatal("humans:", got)
	}
	if seat, ok := s.SeatOf("ziv"); !ok || seat != 2 {
		t.Fatal("ziv sits at", seat, ok)
	}
	if _, ok := s.SeatOf("nobody"); ok {
		t.Fatal("a stranger has a seat")
	}
	for name, bad := range map[string]MatchSetup{
		"no game":            {Seats: s.Seats},
		"no seats":           {Game: "x"},
		"ids out of order":   {Game: "x", Seats: []Seat{{ID: 1, Peer: "a"}}},
		"human without peer": {Game: "x", Seats: []Seat{{ID: 0}}},
		"bot with a peer":    {Game: "x", Seats: []Seat{{ID: 0, Peer: "a", Bot: true}}},
		"same peer twice":    {Game: "x", Seats: []Seat{{ID: 0, Peer: "a"}, {ID: 1, Peer: "a"}}},
		"first seat a bot":   {Game: "x", Seats: []Seat{{ID: 0, Bot: true}}},
	} {
		if err := bad.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		} else if !strings.HasPrefix(err.Error(), "game:") {
			t.Errorf("%s: error %q lacks the package prefix", name, err)
		}
	}
}
