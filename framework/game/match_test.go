package game

import (
	"errors"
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
		"negative step":   func(i *Info) { i.PlayerStep = -2 },
		"min off step":    func(i *Info) { i.MinPlayers, i.PlayerStep = 3, 2 },
		"max off step":    func(i *Info) { i.MaxPlayers, i.PlayerStep = 5, 2 },
		"no mode":         func(i *Info) { i.Mode = 0 },
		"unknown mode":    func(i *Info) { i.Mode = 9 },
		"option key":      func(i *Info) { i.Options = []Option{{Key: "a b", Label: "A", Choices: []string{"x"}}} },
		"option label":    func(i *Info) { i.Options = []Option{{Key: "a", Choices: []string{"x"}}} },
		"no choices":      func(i *Info) { i.Options = []Option{{Key: "a", Label: "A"}} },
		"bad default":     func(i *Info) { i.Options = []Option{{Key: "a", Label: "A", Choices: []string{"x"}, Default: 1}} },
		"two same keys": func(i *Info) {
			i.Options = []Option{{Key: "a", Label: "A", Choices: []string{"x"}}, {Key: "a", Label: "B", Choices: []string{"y"}}}
		},
	} {
		i := ok
		change(&i)
		if i.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestFitsIsTheOldCheckWithoutAStep(t *testing.T) {
	for _, step := range []int{0, 1} {
		i := Info{MinPlayers: 2, MaxPlayers: 6, PlayerStep: step}
		for n := 0; n <= MaxSeats+1; n++ {
			if got, want := i.Fits(n), n >= i.MinPlayers && n <= i.MaxPlayers; got != want {
				t.Errorf("step %d, %d seats: fits %v, want %v", step, n, got, want)
			}
		}
	}
}

func TestFitsWantsEven(t *testing.T) {
	i := Info{ID: "brawl", Name: "亂打", Version: "1", MinPlayers: 2, MaxPlayers: 6, PlayerStep: 2, Mode: Realtime}
	if err := i.Validate(); err != nil {
		t.Fatal("2 to 6 in steps of 2 refused:", err)
	}
	for n, want := range map[int]bool{0: false, 1: false, 2: true, 3: false, 4: true, 5: false, 6: true, 7: false, 8: false} {
		if got := i.Fits(n); got != want {
			t.Errorf("%d seats: fits %v, want %v", n, got, want)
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

// cards has a hand size and a deck chosen by it: a big hand needs two decks.
var cards = Info{ID: "cards", Name: "卡牌", Version: "1", MinPlayers: 2, MaxPlayers: 6, Mode: Turn, Options: []Option{
	{Key: "hand", Label: "手牌", Choices: []string{"5", "7", "10"}, Default: 1},
	{Key: "decks", Label: "牌組", Choices: []string{"一副", "兩副"}},
}}

type twoDecksForBigHands struct{}

func (twoDecksForBigHands) Adjust(o Options, changed string) Options {
	if changed == "hand" && o["hand"] == 2 {
		o["decks"] = 1
	}
	return o
}

func TestResolveFillsDefaultsAndDropsTheRest(t *testing.T) {
	if err := cards.Validate(); err != nil {
		t.Fatal(err)
	}
	got := cards.Resolve(Options{"hand": 9, "colour": 1})
	if len(got) != 2 || got["hand"] != 1 || got["decks"] != 0 {
		t.Errorf("resolved %v: every option, the defaults where unset or off its choices", got)
	}
	if got := cards.Resolve(nil); got["hand"] != 1 || got["decks"] != 0 {
		t.Errorf("no options resolve to %v, want the defaults", got)
	}
	if got := cards.Choice(Options{"hand": 2}, "hand"); got != "10" {
		t.Errorf("shown %q, want 10", got)
	}
}

func TestSetAdjustsTheOthers(t *testing.T) {
	o, err := cards.Set(nil, "hand", 2, twoDecksForBigHands{})
	if err != nil {
		t.Fatal(err)
	}
	if o["hand"] != 2 || o["decks"] != 1 {
		t.Errorf("a hand of 10: %v, want two decks", o)
	}
	if o, err = cards.Set(o, "hand", 0, nil); err != nil || o["decks"] != 1 {
		t.Errorf("no adjuster: %v %v, want the decks kept", o, err)
	}
	if _, err := cards.Set(o, "hand", 3, nil); err == nil {
		t.Error("a choice it does not have was set")
	}
	if _, err := cards.Set(o, "colour", 0, nil); !errors.Is(err, ErrUnknownOption) {
		t.Errorf("an option it does not have: %v", err)
	}
}
